package main

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"syscall"
	"testing"
	"testing/iotest"
	"time"

	"github.com/coder/websocket"
)

func TestTerminalEnd(t *testing.T) {
	for _, tc := range []struct {
		name   string
		err    error
		closed bool
	}{{"EOF", io.EOF, true}, {"slave closed", syscall.EIO, true}, {"read failed", syscall.EBADF, false}} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				c, err := websocket.Accept(w, r, nil)
				if err != nil {
					t.Error(err)
					return
				}
				defer c.CloseNow()
				forwardOutput(r.Context(), c, io.MultiReader(strings.NewReader("terminal:closed"), iotest.ErrReader(tc.err)))
			}))
			defer server.Close()
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			c, _, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(server.URL, "http"), nil)
			if err != nil {
				t.Fatal(err)
			}
			defer c.CloseNow()
			kind, b, err := c.Read(ctx)
			if err != nil || kind != websocket.MessageBinary || string(b) != "terminal:closed" {
				t.Fatalf("output %v %q %v", kind, b, err)
			}
			kind, b, err = c.Read(ctx)
			if tc.closed {
				if err != nil || kind != websocket.MessageText || string(b) != "terminal:closed" {
					t.Fatalf("end %v %q %v", kind, b, err)
				}
			} else if err == nil || ctx.Err() != nil {
				t.Fatalf("expected transport closure without an end marker, got %q %v", b, err)
			}
		})
	}
}
