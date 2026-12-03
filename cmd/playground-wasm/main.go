//go:build js && wasm

// Command playground-wasm is the audit compiled to WebAssembly for the site's
// playground. It exposes globalThis.openDoor with two functions that return
// promises of a JSON result:
//
//	openDoor.auditPasted(inputJSON) // {"url", "html", "robots"}
//	openDoor.auditURL(url)          // fetched through globalThis.openDoorFetch
//
// openDoorFetch(url) is supplied by the page and resolves to the fetch
// endpoint's JSON answer as a string.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"syscall/js"
	"time"

	"github.com/issamYahiaoui/ai-crawl-readiness/internal/playground"
	"github.com/issamYahiaoui/ai-crawl-readiness/internal/version"
)

// auditTimeout bounds one audit, every request included.
const auditTimeout = 45 * time.Second

func main() {
	js.Global().Set("openDoor", js.ValueOf(map[string]any{
		"version": version.Tool(),
		"auditPasted": promised(func(ctx context.Context, arg js.Value) playground.Result {
			return playground.AuditPasted(ctx, []byte(arg.String()))
		}),
		"auditURL": promised(func(ctx context.Context, arg js.Value) playground.Result {
			return playground.AuditURL(ctx, arg.String(), roundTrip)
		}),
	}))
	select {}
}

// promised wraps a Go function as a JS function returning a promise of JSON.
func promised(run func(context.Context, js.Value) playground.Result) js.Func {
	return js.FuncOf(func(_ js.Value, args []js.Value) any {
		arg := js.Undefined()
		if len(args) > 0 {
			arg = args[0]
		}
		var executor js.Func
		executor = js.FuncOf(func(_ js.Value, p []js.Value) any {
			resolve := p[0]
			go func() {
				defer executor.Release()
				ctx, cancel := context.WithTimeout(context.Background(), auditTimeout)
				defer cancel()
				out, err := json.Marshal(run(ctx, arg))
				if err != nil {
					out = []byte(`{"error":"the result could not be encoded"}`)
				}
				resolve.Invoke(string(out))
			}()
			return nil
		})
		return js.Global().Get("Promise").New(executor)
	})
}

// roundTrip calls the page's openDoorFetch and waits for its promise.
func roundTrip(ctx context.Context, rawURL string) ([]byte, error) {
	fetch := js.Global().Get("openDoorFetch")
	if fetch.Type() != js.TypeFunction {
		return nil, errors.New("live fetching is not available on this page")
	}
	type answer struct {
		body string
		err  error
	}
	done := make(chan answer, 1)
	onOK := js.FuncOf(func(_ js.Value, a []js.Value) any {
		done <- answer{body: a[0].String()}
		return nil
	})
	onErr := js.FuncOf(func(_ js.Value, a []js.Value) any {
		msg := "the fetch endpoint could not be reached"
		if len(a) > 0 && a[0].Truthy() {
			msg = a[0].Call("toString").String()
		}
		done <- answer{err: errors.New(msg)}
		return nil
	})
	release := func() { onOK.Release(); onErr.Release() }
	fetch.Invoke(rawURL).Call("then", onOK, onErr)
	select {
	case a := <-done:
		release()
		return []byte(a.body), a.err
	case <-ctx.Done():
		// The promise may still settle; release the callbacks only after it does.
		go func() { <-done; release() }()
		return nil, ctx.Err()
	}
}
