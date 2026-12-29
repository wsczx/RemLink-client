package app

import (
	"net/http"
	"sync"
	"testing"

	"remlink-client/base"
	"remlink-client/session"
)

func TestConnectionManagerHandleEvent(t *testing.T) {
	c := newConnectionManager(Services{Config: base.NewConfig()}, &WindowManager{}, session.NewSession())
	c.connecting = true
	tunnel := newSessionRunner(c.sess)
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
	if c.status != base.StatusDisconnected || c.lastError != "boom" || c.tunnel != nil {
		t.Fatalf("disconnected: status=%s lastError=%q tunnel=%v", c.status, c.lastError, c.tunnel)
	}
}

func TestHandleEventOnlyErrorsBecomeNotices(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	c := newConnectionManager(Services{Config: base.NewConfig()}, &WindowManager{}, session.NewSession())
	tunnel := newSessionRunner(c.sess)
	c.tunnel = tunnel

	for _, e := range []base.Event{
		{Kind: "status", Status: base.StatusConnecting},
		{Kind: "status", Status: base.StatusConnected},
		{Kind: "status", Status: base.StatusReconnecting},
	} {
		c.handleEvent(tunnel, e)
	}
	if got := c.svc.Config.Get().Notices; len(got) != 0 {
		t.Fatalf("状态变化不应写入通知中心: %v", got)
	}

	c.handleEvent(tunnel, base.Event{Kind: "error", Message: "认证失败"})
	c.handleEvent(tunnel, base.Event{Kind: "status", Status: base.StatusError})
	got := c.svc.Config.Get().Notices
	if len(got) != 1 || got[0].Level != "error" || got[0].Text != "认证失败" {
		t.Fatalf("最终错误应写入一条通知: %v", got)
	}
}

func TestConnectionManagerIgnoresStaleTunnel(t *testing.T) {
	c := newConnectionManager(Services{Config: base.NewConfig()}, &WindowManager{}, session.NewSession())
	c.connecting = true
	active := newSessionRunner(c.sess)
	c.tunnel = active

	c.handleEvent(newSessionRunner(session.NewSession()), base.Event{Kind: "status", Status: base.StatusConnected})
	if c.status != base.StatusIdle || c.tunnel != active {
		t.Fatalf("stale event leaked: status=%s", c.status)
	}
}

func TestConnectionManagerDisconnectIsConcurrentSafe(t *testing.T) {
	c := newConnectionManager(Services{Config: base.NewConfig()}, &WindowManager{}, session.NewSession())
	c.connecting = true
	c.tunnel = newSessionRunner(c.sess)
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

func TestAddServerAlias(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	s := &ClientService{svc: Services{Config: base.NewConfig()}}
	if err := s.AddServer("vpn.example.com:4343", "公司主网关"); err != nil {
		t.Fatal(err)
	}
	servers := s.svc.Config.Get().Servers
	if len(servers) != 1 || servers[0].Host != "https://vpn.example.com:4343" || servers[0].Name != "公司主网关" {
		t.Fatalf("新增网关别名不正确: %+v", servers)
	}
	if err := s.AddServer("https://vpn.example.com:4343", ""); err != nil {
		t.Fatal(err)
	}
	if err := s.AddServer("https://vpn.example.com:4343", "备用网关"); err != nil {
		t.Fatal(err)
	}
	servers = s.svc.Config.Get().Servers
	if len(servers) != 1 || servers[0].Name != "备用网关" {
		t.Fatalf("重复新增不应产生副本，空别名不应覆盖: %+v", servers)
	}
	if err := s.AddServer("", "x"); err == nil {
		t.Fatal("空地址应被拒绝")
	}
}

func TestGetPolicyDisableDTLS(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	sess := session.NewSession()
	c := newConnectionManager(Services{Config: base.NewConfig()}, &WindowManager{}, sess)
	h := http.Header{}
	h.Set("X-CSTP-Address", "10.0.0.2")
	sess.NewConnSession(&h)
	if !c.getPolicy().Policy.DisableDTLS {
		t.Fatal("服务端未下发 DTLS 端口时应标记禁用 DTLS")
	}
	h.Set("X-DTLS-Port", "443")
	sess.NewConnSession(&h)
	if c.getPolicy().Policy.DisableDTLS {
		t.Fatal("服务端下发 DTLS 端口时不应标记禁用 DTLS")
	}
}

func TestIsConnectedMatchesStatusString(t *testing.T) {
	c := newConnectionManager(Services{Config: base.NewConfig()}, &WindowManager{}, session.NewSession())
	c.status = base.StatusConnected
	if got := c.getStatus()["status"]; got != base.StatusConnected.String() {
		t.Fatalf("status string mismatch: %v", got)
	}
	if !c.isConnected() {
		t.Fatal("isConnected should be true when status is connected")
	}
	c.status = base.StatusIdle
	if c.isConnected() {
		t.Fatal("isConnected should be false when status is idle")
	}
}
