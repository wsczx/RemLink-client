package app

import (
	"sync"
	"testing"

	"remlink-client/base"
)

func TestConnectionManagerHandleEvent(t *testing.T) {
	c := &ConnectionManager{
		svc:        Services{Config: base.NewConfig()},
		win:        &WindowManager{},
		connecting: true,
	}
	tunnel := newSessionRunner()
	c.tunnel = tunnel

	c.handleEvent(tunnel, base.Event{Kind: "status", Status: base.StatusConnecting})
	if c.status != base.StatusConnecting {
		t.Fatalf("connecting: got %s", c.status)
	}

	c.handleEvent(tunnel, base.Event{Kind: "status", Status: base.StatusConnected})
	if c.status != base.StatusConnected || c.connecting || c.connectedAt.IsZero() || c.lastError != "" {
		t.Fatalf("connected: status=%s connecting=%v lastError=%q", c.status, c.connecting, c.lastError)
	}

	c.handleEvent(tunnel, base.Event{Kind: "error", Message: "boom"})
	if c.lastError != "boom" {
		t.Fatalf("error: got %q", c.lastError)
	}

	c.handleEvent(tunnel, base.Event{Kind: "status", Status: base.StatusDisconnected})
	if c.status != base.StatusDisconnected || c.lastError != "" || c.tunnel != nil {
		t.Fatalf("disconnected: status=%s lastError=%q tunnel=%v", c.status, c.lastError, c.tunnel)
	}
}

func TestConnectionManagerIgnoresStaleTunnel(t *testing.T) {
	c := &ConnectionManager{
		svc:        Services{Config: base.NewConfig()},
		win:        &WindowManager{},
		connecting: true,
	}
	active := newSessionRunner()
	c.tunnel = active

	c.handleEvent(newSessionRunner(), base.Event{Kind: "status", Status: base.StatusConnected})
	if c.status != base.StatusIdle || c.tunnel != active {
		t.Fatalf("stale event leaked: status=%s", c.status)
	}
}

func TestConnectionManagerDisconnectIsConcurrentSafe(t *testing.T) {
	c := &ConnectionManager{
		svc:        Services{Config: base.NewConfig()},
		win:        &WindowManager{},
		connecting: true,
		tunnel:     newSessionRunner(),
	}
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = c.disconnect()
			_ = c.getStatus()
			_ = c.getStats()
		}()
	}
	wg.Wait()
	if c.status != base.StatusDisconnected || c.tunnel != nil || c.connecting {
		t.Fatalf("unexpected state after concurrent disconnect")
	}
}
