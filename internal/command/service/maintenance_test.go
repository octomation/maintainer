package service

import (
	"context"
	"net"
	"testing"
	"time"
)

type closedListener struct{ net.Listener }

func (closedListener) Accept() (net.Conn, error) { return nil, net.ErrClosed }
func TestAfterReady(t *testing.T) {
	ls := []net.Listener{closedListener{}, closedListener{}}
	ready := make(chan struct{})
	stop := afterReady(t.Context(), ls, func(ctx context.Context) { close(ready); <-ctx.Done() })
	defer stop()
	for range 2 {
		_, _ = ls[0].Accept()
	}
	select {
	case <-ready:
		t.Fatal("started early")
	case <-time.After(20 * time.Millisecond):
	}
	_, _ = ls[1].Accept()
	select {
	case <-ready:
	case <-time.After(time.Second):
		t.Fatal("did not start")
	}
}
