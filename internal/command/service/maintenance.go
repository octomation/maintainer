package service

import (
	"context"
	"log"
	"net"
	"sync"

	"go.octolab.org/toolset/maintainer/internal/contribute"
)

type readyListener struct {
	net.Listener
	once  sync.Once
	ready chan<- struct{}
}

func (l *readyListener) Accept() (net.Conn, error) {
	l.once.Do(func() { l.ready <- struct{}{} })
	return l.Listener.Accept()
}

func maintainContributions(ctx context.Context) {
	contribute.Maintain(ctx, func(err error) { log.Printf("contribution cleanup: %v", err) })
}

func afterReady(parent context.Context, listeners []net.Listener, work func(context.Context)) func() {
	ctx, cancel := context.WithCancel(parent)
	ready := make(chan struct{}, len(listeners))
	for i, l := range listeners {
		listeners[i] = &readyListener{Listener: l, ready: ready}
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		for range len(listeners) {
			select {
			case <-ctx.Done():
				return
			case <-ready:
			}
		}
		if ctx.Err() == nil {
			work(ctx)
		}
	}()
	return func() { cancel(); <-done }
}
