// Package app 实现客户端与前端交互的 Wails 服务
package app

import (
	"encoding/base64"
	"errors"
	"runtime"
	"strings"
	"sync"

	"remlink-client/base"
	"remlink-client/session"
	"remlink-client/tunnel"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"
)

// 持有全部实例并转发前端请求
type ClientService struct {
	svc    Services
	conn   *ConnectionManager
	win    *WindowManager
	cbOnce sync.Once
}

func New() *ClientService {
	svc := Services{
		Config:   base.NewConfig(),
		Portal:   NewPortalManager(),
		Notifier: notifications.New(),
	}
	win := newWindowManager()
	sess := session.NewSession()
	session.SetSess(sess)
	s := &ClientService{
		svc:  svc,
		win:  win,
		conn: newConnectionManager(svc, win, sess),
	}
	svc.Portal.connected = func() bool {
		return s.conn.isConnected()
	}
	svc.Portal.lastServer = func() string {
		return svc.Config.Get().LastServer
	}
	win.onWebAuthClose = func() {
		switch s.conn.getStatus()["status"] {
		case base.StatusConnecting, base.StatusNeedAuth, base.StatusReconnecting:
			_ = s.Disconnect()
		}
	}
	return s
}

func (s *ClientService) Init() error {
	base.Info("=== RemLink 客户端启动 [build: v" + base.Version() + "] ===")
	level := s.svc.Config.Get().LogLevel
	if level == "" {
		level = "Info"
	}
	base.SetLogLevel(level)
	clearWebViewCacheOnStart()
	base.InitWintunDLL()
	session.InitProfile()
	tunnel.InitHeaders()
	if err := base.InitCertStore(); err != nil {
		return errors.New("初始化证书信任库失败: " + err.Error())
	}
	if err := base.InitClientCert(); err != nil {
		return errors.New("初始化客户端证书失败: " + err.Error())
	}
	base.SetVerifyPeerCert(base.VerifyServerCert)
	base.SetClientCert(base.ClientCertificate)
	base.SetLogOutput(base.LogWriter())
	s.startSSOCallback()
	return nil
}

func (s *ClientService) Start() error {
	return s.win.start(s)
}

func (s *ClientService) autoConnect() {
	if cfg := s.svc.Config.Get(); cfg.AutoConnect && cfg.LastServer != "" {
		base.SafeGo(func() { _, _ = s.conn.connect(cfg.LastServer) })
	}
}

func (s *ClientService) Brand() map[string]any {
	return map[string]any{
		"name":    "RemLink",
		"tagline": "企业级安全远程接入",
		"version": base.Version(),
		"primary": "#409EFF",
	}
}

func (s *ClientService) GetPreferences() map[string]any {
	cfg := s.svc.Config.Get()
	autostart, err := base.GetAutostart()
	if err != nil {
		base.Warn("读取开机自启失败:", err)
	}
	return map[string]any{
		"transport":        cfg.Transport,
		"auto_connect":     cfg.AutoConnect,
		"minimize_to_tray": cfg.Tray(),
		"autostart":        autostart,
		"autostart_mode":   base.AutostartMode(),
		"remember_login":   cfg.RememberLogin,
		"log_level":        cfg.LogLevel,
		"platform":         runtime.GOOS,
	}
}

func (s *ClientService) SetLogLevel(v string) error {
	level := strings.ToLower(v)
	switch level {
	case "debug", "info", "warn", "error":
	default:
		return errors.New("无效的日志级别: " + v)
	}
	if err := s.svc.Config.Update(func(cfg *base.AppConfig) { cfg.LogLevel = level }); err != nil {
		return err
	}
	base.SetLogLevel(level)
	return nil
}

func (s *ClientService) SetRememberLogin(on bool) error {
	if !on {
		if err := base.ClearAllCredentials(); err != nil {
			return err
		}
	}
	return s.svc.Config.Update(func(cfg *base.AppConfig) { cfg.RememberLogin = on })
}

func (s *ClientService) GetSavedCredentials() ([]base.SavedCredential, error) {
	list, err := base.ListCredentials()
	if err != nil {
		base.Warn("读取已保存凭据失败:", err)
		return []base.SavedCredential{}, nil
	}
	return list, nil
}

func (s *ClientService) ClearSavedCredential(server string) error {
	return base.ClearCredentials(server)
}

func (s *ClientService) HasSavedCredentials() bool {
	server := s.svc.Config.Get().LastServer
	if server == "" {
		return false
	}
	c, err := base.LoadCredentials(server)
	return err == nil && c.Username != "" && c.Password != ""
}

func (s *ClientService) ConnectWithOtherAccount(raw string) (string, error) {
	return s.conn.connectWithForm(raw, true)
}

func (s *ClientService) SetTransport(v string) error {
	if v != "auto" && v != "tcp" {
		return errors.New("无效的传输协议: " + v)
	}
	return s.svc.Config.Update(func(cfg *base.AppConfig) { cfg.Transport = v })
}

func (s *ClientService) Reconnect() error {
	server := s.svc.Config.Get().LastServer
	if server == "" {
		return errors.New("尚无连接过的服务端")
	}
	_ = s.conn.disconnect()
	_, err := s.conn.connect(server)
	return err
}

func (s *ClientService) SetAutoConnect(on bool) error {
	return s.svc.Config.Update(func(cfg *base.AppConfig) { cfg.AutoConnect = on })
}

func (s *ClientService) SetMinimizeToTray(on bool) error {
	return s.svc.Config.Update(func(cfg *base.AppConfig) { cfg.MinimizeToTray = &on })
}

func (s *ClientService) SetAutostart(on bool) error { return base.SetAutostart(on) }

func (s *ClientService) OpenLog() error { return base.OpenLog() }

func (s *ClientService) GetLogTail(lines int) string { return base.LogTail(lines) }

func (s *ClientService) WebViewCacheSize() int64  { return WebViewCacheSize() }
func (s *ClientService) ClearWebViewCache() error { return MarkWebViewCacheClear() }

func (s *ClientService) Connect(raw string) (string, error) {
	return s.conn.connect(raw)
}

func (s *ClientService) GetServers() ([]base.ServerEntry, error) {
	return s.svc.Config.Get().Servers, nil
}

// 手动新增网关时写入别名，连接流程不会覆盖已有条目
func (s *ClientService) AddServer(raw, name string) error {
	baseURL, err := normalizeServer(raw)
	if err != nil {
		return err
	}
	name = strings.TrimSpace(name)
	return s.svc.Config.Update(func(cfg *base.AppConfig) {
		for i := range cfg.Servers {
			if cfg.Servers[i].Host == baseURL {
				if name != "" {
					cfg.Servers[i].Name = name
				}
				return
			}
		}
		cfg.Servers = append(cfg.Servers, base.ServerEntry{Name: name, Host: baseURL})
	})
}

func (s *ClientService) LastServer() (string, error) {
	return s.svc.Config.Get().LastServer, nil
}

func (s *ClientService) RemoveServer(raw string) error {
	baseURL, err := normalizeServer(raw)
	if err != nil {
		return err
	}
	return s.svc.Config.Update(func(cfg *base.AppConfig) {
		kept := cfg.Servers[:0]
		for _, srv := range cfg.Servers {
			if srv.Host != baseURL {
				kept = append(kept, srv)
			}
		}
		cfg.Servers = kept
		if cfg.LastServer == baseURL {
			cfg.LastServer = ""
		}
	})
}

func (s *ClientService) GetStatus() map[string]any               { return s.conn.getStatus() }
func (s *ClientService) GetStats() *base.TunnelStats             { return s.conn.getStats() }
func (s *ClientService) GetPolicy() *base.PolicyInfo             { return s.conn.getPolicy() }
func (s *ClientService) RunDiagnostics() (map[string]any, error) { return s.conn.runDiagnostics() }
func (s *ClientService) SubmitAuth(answers map[string]string) error {
	return s.conn.submitAuth(answers)
}

func (s *ClientService) Disconnect() error {
	if s.conn.isConnected() {
		if err := s.svc.Portal.Logout(); err != nil {
			base.Warn("门户注销失败:", err)
		}
	}
	if err := s.conn.disconnect(); err != nil {
		return err
	}
	session.ResetPortalClient()
	base.SafeGo(func() {
		s.win.handleEvent(base.Event{Kind: "status", Status: base.StatusDisconnected})
		if app := application.Get(); app != nil {
			app.Event.Emit("event", base.Event{Kind: "status", Status: base.StatusDisconnected})
		}
	})
	return nil
}

func (s *ClientService) Minimize()                { s.win.minimize() }
func (s *ClientService) CloseWindow()             { s.win.closeWindow(s) }
func (s *ClientService) OpenPortal() error        { return s.win.openPortal() }
func (s *ClientService) OpenApp(url string) error { return s.win.openApp(url) }

func (s *ClientService) GetNotices() []base.Notice {
	var out []base.Notice
	for _, n := range s.svc.Config.Get().Notices {
		if n.Level != "info" {
			out = append(out, n)
		}
	}
	return out
}
func (s *ClientService) ClearNotices() error {
	return s.svc.Config.Update(func(cfg *base.AppConfig) { cfg.Notices = nil })
}

func (s *ClientService) GetKillSwitch() bool         { return KillSwitchEnabled() }
func (s *ClientService) SetKillSwitch(on bool) error { return ApplyKillSwitch(on) }

func (s *ClientService) TrustedCertFingerprint() string {
	return base.TrustedFingerprint(s.svc.Config.Get().LastServer)
}

func (s *ClientService) ResetCertTrust() error {
	host := s.svc.Config.Get().LastServer
	if host == "" {
		return errors.New("尚无连接过的服务端")
	}
	return base.ResetTrust(host)
}

// 导入 P12/PEM 客户端证书（base64 内容 + 密码），连接时自动用于证书认证
func (s *ClientService) ImportClientCert(dataB64, password string) (string, error) {
	data, err := base64.StdEncoding.DecodeString(dataB64)
	if err != nil {
		return "", errors.New("证书内容 base64 解码失败: " + err.Error())
	}
	return base.ImportClientCert(data, password)
}

func (s *ClientService) ClearClientCert() error { return base.ClearClientCert() }
func (s *ClientService) ClientCertInfo() string { return base.ClientCertInfo() }

func (s *ClientService) WebVPNMyApps() ([]base.WebApp, error) {
	return s.svc.Portal.MyApps()
}
func (s *ClientService) GetLoginConfig() (map[string]any, error) {
	return s.svc.Portal.LoginConfig()
}
func (s *ClientService) GetMe() (map[string]any, error) {
	return s.svc.Portal.Me()
}
func (s *ClientService) GetMyGroups() ([]map[string]any, error) {
	return s.svc.Portal.MyGroups()
}
func (s *ClientService) GetOTPStatus() (map[string]any, error) {
	return s.svc.Portal.OTPStatus()
}
func (s *ClientService) RegenerateOTP(password string) (map[string]any, error) {
	return s.svc.Portal.RegenerateOTP(password)
}
func (s *ClientService) GetDevices() ([]base.PortalDevice, error) {
	return s.svc.Portal.Devices()
}
func (s *ClientService) OfflineDevice(token string) error {
	return s.svc.Portal.DeviceOffline(token)
}
func (s *ClientService) GetCerts() ([]base.PortalCert, error) {
	return s.svc.Portal.Certs()
}
func (s *ClientService) DownloadCert(groupName, password string) (map[string]any, error) {
	data, name, err := s.svc.Portal.DownloadCert(groupName, password)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"filename": name,
		"data":     base64.StdEncoding.EncodeToString(data),
	}, nil
}
func (s *ClientService) ChangePassword(oldPassword, newPassword string) error {
	return s.svc.Portal.ChangePassword(oldPassword, newPassword)
}
func (s *ClientService) RevealOTP(password string) (map[string]any, error) {
	return s.svc.Portal.RevealOTP(password)
}
func (s *ClientService) ForgotPassword(username, email string) (string, error) {
	return s.svc.Portal.ForgotPassword(username, email)
}
func (s *ClientService) VerifyResetPassword(token string) (map[string]any, error) {
	return s.svc.Portal.VerifyResetPassword(token)
}
func (s *ClientService) ResetPassword(token, newPassword string) error {
	return s.svc.Portal.ResetPassword(token, newPassword)
}
func (s *ClientService) ForceChangePassword(token, newPassword, confirm string) error {
	return s.svc.Portal.ForceChangePassword(token, newPassword, confirm)
}

func (s *ClientService) handleSsoToken(token string) {
	s.conn.mu.Lock()
	t := s.conn.tunnel
	s.conn.mu.Unlock()
	if t == nil {
		base.Warn("SSO 回调时无进行中的连接")
		return
	}
	if err := t.SubmitSSOToken(token); err != nil {
		base.Warn("SSO 回调未受理:", err)
	}
}

func (s *ClientService) handlePortalReturn(ret string) {
	s.win.setPortalURL(ret)
}
