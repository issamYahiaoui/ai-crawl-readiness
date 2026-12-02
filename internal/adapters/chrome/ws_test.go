package chrome

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"strings"
	"testing"
)

// serverFrame builds an unmasked frame as a server sends it.
func serverFrame(fin bool, op byte, payload []byte) []byte {
	b0 := op
	if fin {
		b0 |= 0x80
	}
	out := []byte{b0}
	switch n := len(payload); {
	case n < 126:
		out = append(out, byte(n))
	case n <= 0xFFFF:
		out = append(out, 126)
		out = binary.BigEndian.AppendUint16(out, uint16(n))
	default:
		out = append(out, 127)
		out = binary.BigEndian.AppendUint64(out, uint64(n))
	}
	return append(out, payload...)
}

func TestReadMessageAssemblesFragmentsAndAnswersPings(t *testing.T) {
	client, server := net.Pipe()
	defer func() { _ = client.Close() }()
	ws := &wsConn{conn: client, r: bufio.NewReader(client)}
	long := strings.Repeat("x", 70000) // needs the 64-bit length form
	go func() {
		_, _ = server.Write(serverFrame(false, opText, []byte("hel")))
		_, _ = server.Write(serverFrame(true, opPing, []byte("p")))
		// The pong comes back masked; read it before continuing.
		pong := make([]byte, 2+4+1)
		_, _ = io.ReadFull(server, pong)
		_, _ = server.Write(serverFrame(true, opContinuation, []byte("lo")))
		_, _ = server.Write(serverFrame(true, opText, []byte(long)))
		_, _ = server.Write(serverFrame(true, opText, bytes.Repeat([]byte("y"), 300)))
		_, _ = server.Write(serverFrame(true, opClose, nil))
	}()
	for _, want := range []string{"hello", long, strings.Repeat("y", 300)} {
		got, err := ws.readMessage()
		if err != nil || string(got) != want {
			t.Fatalf("readMessage = %d bytes, %v; want %d bytes", len(got), err, len(want))
		}
	}
	if _, err := ws.readMessage(); !errors.Is(err, io.EOF) {
		t.Errorf("close frame: %v", err)
	}
}

func TestWriteTextMasksPayload(t *testing.T) {
	client, server := net.Pipe()
	defer func() { _ = client.Close() }()
	ws := &wsConn{conn: client}
	msg := strings.Repeat("m", 200) // needs the 16-bit length form
	go func() { _ = ws.writeText([]byte(msg)) }()
	peer := &wsConn{conn: server, r: bufio.NewReader(server)}
	fin, op, payload, err := peer.readFrame()
	if err != nil || !fin || op != opText || string(payload) != msg {
		t.Errorf("frame fin=%v op=%d len=%d err=%v", fin, op, len(payload), err)
	}
}
