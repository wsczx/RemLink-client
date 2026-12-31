package app

import (
	"context"
	"errors"
	"net/url"
	"strings"
	"sync"
	"time"

	"remlink-client/base"
	"remlink-client/platform"
	"remlink-client/runner"
	"remlink-client/session"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// 持有连接状态机与连接运行态
type ConnectionManager struct {
	svc  Services
	win  *WindowManager
	sess *session.Session

	mu          sync.Mutex
	connecting  bool
	tunnel      *runner.SessionRunner
	status      base.ConnStatus
	lastTunnel  *base.TunnelInfo
	connectedAt time.Time
	lastError   string
}

func newConnectionManager(svc Services, win *WindowManager, sess *session.Session) *ConnectionManager {
	return &ConnectionManager{svc: svc, win: win, sess: sess}
}

func normalizeServer(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", errors.New("服务器地址不能为空")
	}
	raw = strings.TrimSuffix(raw, "/")
	if !strings.Contains(raw, "://") {
		raw = "https://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return "", errors.New("无效的服务器地址: " + raw)
	}
	return "https://" + u.Host, nil
}

func (c *ConnectionManager) connect(raw string) (string, error) {
	return c.connectWithForm(raw, false)
}

func (c *ConnectionManager) connectWithForm(raw string, forceForm bool) (string, error) {
	baseURL, err := normalizeServer(raw)
	if err != nil {
		return "", err
	}
	found := false
	if err := c.svc.Config.Update(func(cfg *base.AppConfig) {
		for i := range cfg.Servers {
			if cfg.Servers[i].Host == baseURL {
				found = true
				break
			}
		}
		if !found {
			cfg.Servers = append(cfg.Servers, base.ServerEntry{Host: baseURL})
		}
		cfg.LastServer = baseURL
	}); err != nil {
		return "", errors.New("保存服务器配置失败: " + err.Error())
	}
	c.win.setLastBase(baseURL)

	c.mu.Lock()
	if c.connecting {
		c.mu.Unlock()
		return baseURL, nil
	}
	c.connecting = true
	c.mu.Unlock()

	base.SafeGo(func() {
		defer func() {
			c.mu.Lock()
			c.connecting = false
			c.mu.Unlock()
		}()
		t := runner.New(c.sess)
		cfg := c.svc.Config.Get()
		t.SetDTLS(cfg.Transport != "tcp")
		t.SetRememberLogin(cfg.RememberLogin)
		t.SetForceForm(forceForm)
		t.SetRememberCheck(func() bool { return c.svc.Config.Get().RememberLogin })
		t.SetProfileSync(c.syncProfile)
		c.mu.Lock()
		if !c.connecting {
			c.mu.Unlock()
			_ = t.Disconnect()
			return
		}
		c.tunnel = t
		c.mu.Unlock()
		base.SafeGo(func() {
			for e := range t.Events() {
				if !c.handleEvent(t, e) {
					return
				}
			}
		})
		_ = t.Connect(context.Background(), baseURL)
	})
	return baseURL, nil
}

func (c *ConnectionManager) disconnect() error {
	c.mu.Lock()
	t := c.tunnel
	c.tunnel = nil
	c.connecting = false
	c.status = base.StatusDisconnected
	c.lastTunnel = nil
	c.connectedAt = time.Time{}
	c.lastError = ""
	c.mu.Unlock()
	if t != nil {
		_ = t.Disconnect()
	}
	platform.CloseVPN()
	return nil
}

func (c *ConnectionManager) submitAuth(answers map[string]string) error {
	c.mu.Lock()
	t := c.tunnel
	c.mu.Unlock()
	if t == nil {
		return errors.New("连接未就绪")
	}
	return t.Submit(answers)
}

func (c *ConnectionManager) renewPortalSession() bool {
	c.mu.Lock()
	t := c.tunnel
	c.mu.Unlock()
	return t != nil && t.RenewPortalSession()
}

func (c *ConnectionManager) isConnected() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.status == base.StatusConnected
}

func (c *ConnectionManager) getStatus() map[string]any {
	c.mu.Lock()
	defer c.mu.Unlock()
	m := map[string]any{
		"status": c.status.String(),
		"server": c.svc.Config.Get().LastServer,
	}
	if c.lastTunnel != nil {
		m["tunnel"] = c.lastTunnel
	}
	if c.status == base.StatusConnected {
		group := ""
		if cs := c.sess.CSess(); cs != nil {
			group = cs.GroupName
		}
		m["group"] = group
		if !c.connectedAt.IsZero() {
			m["duration_secs"] = uint64(time.Since(c.connectedAt).Seconds())
		}
	}
	if (c.status == base.StatusError || c.status == base.StatusDisconnected) && c.lastError != "" {
		m["error"] = c.lastError
	}
	return m
}

func (c *ConnectionManager) getStats() *base.TunnelStats {
	c.mu.Lock()
	t := c.tunnel
	c.mu.Unlock()
	if t == nil {
		return nil
	}
	return t.Stats()
}

func (c *ConnectionManager) getPolicy() *base.PolicyInfo {
	cSess := c.sess.CSess()
	if cSess == nil {
		return nil
	}
	p := &base.PolicyInfo{
		Group:                 cSess.GroupName,
		PolicyName:            cSess.PolicyName,
		RoutesInclude:         append(append([]string{}, cSess.SplitInclude...), cSess.SplitInclude6...),
		RoutesExclude:         append(append([]string{}, cSess.SplitExclude...), cSess.SplitExclude6...),
		DNS:                   append(append([]string{}, cSess.DNS...), cSess.DNS6...),
		SplitDNSDomain:        append([]string{}, cSess.SplitDNS...),
		DynamicSplitInclude:   append([]string{}, cSess.DynamicSplitIncludeDomains...),
		DynamicSplitExclude:   append([]string{}, cSess.DynamicSplitExcludeDomains...),
		DynamicSplitTunneling: cSess.DynamicSplitTunneling,
		DefaultDomain:         cSess.DefaultDomain,
		TunnelAllDNS:          cSess.TunnelAllDNS,
		SessionTimeout:        cSess.SessionTimeout,
		IdleTimeout:           cSess.IdleTimeout,
		RekeyTime:             cSess.RekeyTime,
	}
	p.Policy.Compression = cSess.Compression
	p.Policy.AllowLan = cSess.AllowLan
	p.Policy.PreferIPv6 = cSess.VPNAddress6 != ""
	p.Policy.SplitDNS = len(cSess.SplitDNS) > 0
	p.Policy.FakeDNS = cSess.TunnelAllDNS
	p.Policy.DisableDTLS = cSess.DTLSPort == ""
	p.Policy.DynamicSplitTunnel = cSess.DynamicSplitTunneling
	return p
}

func (c *ConnectionManager) runDiagnostics() (map[string]any, error) {
	c.mu.Lock()
	t := c.tunnel
	c.mu.Unlock()
	last := c.svc.Config.Get().LastServer
	if t == nil {
		return runner.New(c.sess).RunDiagnostics(last)
	}
	return t.RunDiagnostics(last)
}

func (c *ConnectionManager) addNotice(level, text string) {
	if level == "info" || strings.TrimSpace(text) == "" {
		return
	}
	n := base.Notice{Level: level, Text: text, Time: time.Now().Unix()}
	_ = c.svc.Config.Update(func(cfg *base.AppConfig) {
		cfg.Notices = append([]base.Notice{n}, cfg.Notices...)
		if len(cfg.Notices) > 50 {
			cfg.Notices = cfg.Notices[:50]
		}
	})
	ne := base.Event{Kind: "notice", Notice: &n}
	c.win.notify(ne)
	if app := application.Get(); app != nil {
		app.Event.Emit("event", ne)
	}
}

func (c *ConnectionManager) handleEvent(t *runner.SessionRunner, e base.Event) bool {
	c.mu.Lock()
	if c.tunnel != t {
		c.mu.Unlock()
		return false
	}
	prev := c.status
	var notices []base.Notice
	switch e.Kind {
	case "status":
		c.status = e.Status
		if e.Status == base.StatusConnected {
			c.connectedAt = time.Now()
			c.lastError = ""
		}
		if e.Status == base.StatusDisconnected || e.Status == base.StatusError {
			c.connectedAt = time.Time{}
		}
		if e.Status == base.StatusConnected || e.Status == base.StatusError || e.Status == base.StatusDisconnected {
			c.connecting = false
		}
		if e.Status != prev && e.Status == base.StatusError && c.lastError != "" {
			notices = append(notices, base.Notice{Level: "error", Text: c.lastError})
		}
	case "tunnel":
		if e.Tunnel != nil {
			c.lastTunnel = e.Tunnel
		}
	case "error":
		c.lastError = e.Message
	case "cert_mismatch":
		c.lastError = ""
	case "notice":
		if e.Notice != nil {
			notices = append(notices, *e.Notice)
		}
	}
	c.mu.Unlock()

	for _, n := range notices {
		c.addNotice(n.Level, n.Text)
	}

	c.win.handleEvent(e)
	switch e.Kind {
	case "error":
		base.Error("event error: ", e.Message)
	case "status":
		base.Info("event status: ", e.Status)
	case "webauth":
		if e.WebAuth != nil {
			base.Debug("event webauth: ", e.WebAuth.Status, " error=", e.WebAuth.Error)
		}
	case "log":
		base.Debug("event log: ", e.Message)
	default:
		base.Debug("event kind=", e.Kind)
	}
	if app := application.Get(); app != nil {
		app.Event.Emit("event", e)
	}
	if e.Kind == "status" && (e.Status == base.StatusDisconnected || e.Status == base.StatusError) {
		c.mu.Lock()
		if c.tunnel == t {
			c.tunnel = nil
		}
		c.mu.Unlock()
		// 终态后主动收尾，避免重连/断开事件残留与 goroutine 悬挂
		_ = t.Disconnect()
		platform.CloseVPN()
	}
	return true
}
