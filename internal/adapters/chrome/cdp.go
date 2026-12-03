package chrome

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
)

// cdpConn is a DevTools protocol connection to the browser target. Commands for a
// page go through a flattened session: the sessionId travels in each message.
type cdpConn struct {
	ws      *wsConn
	onEvent func(cdpMessage)

	mu      sync.Mutex
	nextID  int64
	pending map[int64]chan cdpMessage
	err     error
	done    chan struct{}
}

type cdpMessage struct {
	ID        int64           `json:"id,omitempty"`
	Method    string          `json:"method,omitempty"`
	Params    json.RawMessage `json:"params,omitempty"`
	SessionID string          `json:"sessionId,omitempty"`
	Result    json.RawMessage `json:"result,omitempty"`
	Error     *cdpError       `json:"error,omitempty"`
}

type cdpError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (e *cdpError) Error() string { return fmt.Sprintf("DevTools error %d: %s", e.Code, e.Message) }

// newCDP starts reading from ws. onEvent runs on the reader goroutine and must not block.
func newCDP(ws *wsConn, onEvent func(cdpMessage)) *cdpConn {
	c := &cdpConn{ws: ws, onEvent: onEvent, pending: map[int64]chan cdpMessage{}, done: make(chan struct{})}
	go c.readLoop()
	return c
}

func (c *cdpConn) readLoop() {
	defer close(c.done)
	for {
		raw, err := c.ws.readMessage()
		if err != nil {
			c.mu.Lock()
			c.err = err
			c.mu.Unlock()
			return
		}
		var msg cdpMessage
		if json.Unmarshal(raw, &msg) != nil {
			continue
		}
		if msg.ID == 0 {
			c.onEvent(msg)
			continue
		}
		c.mu.Lock()
		ch := c.pending[msg.ID]
		delete(c.pending, msg.ID)
		c.mu.Unlock()
		if ch != nil {
			ch <- msg
		}
	}
}

// call sends one command and decodes its result into out, which may be nil.
func (c *cdpConn) call(ctx context.Context, session, method string, params, out any) error {
	if params == nil {
		params = struct{}{}
	}
	body, err := json.Marshal(params)
	if err != nil {
		return err
	}
	ch := make(chan cdpMessage, 1)
	c.mu.Lock()
	if c.err != nil {
		err := c.err
		c.mu.Unlock()
		return fmt.Errorf("DevTools connection closed: %w", err)
	}
	c.nextID++
	id := c.nextID
	c.pending[id] = ch
	c.mu.Unlock()

	req, err := json.Marshal(cdpMessage{ID: id, Method: method, Params: body, SessionID: session})
	if err != nil {
		return err
	}
	if err := c.ws.writeText(req); err != nil {
		return err
	}
	select {
	case <-ctx.Done():
		return fmt.Errorf("%s: %w", method, ctx.Err())
	case <-c.done:
		return fmt.Errorf("%s: DevTools connection closed", method)
	case msg := <-ch:
		if msg.Error != nil {
			return fmt.Errorf("%s: %w", method, msg.Error)
		}
		if out != nil {
			return json.Unmarshal(msg.Result, out)
		}
		return nil
	}
}

func (c *cdpConn) close() {
	_ = c.ws.close()
	<-c.done
}
