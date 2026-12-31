package runner

import (
	"context"
	"errors"
	"net"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"remlink-client/base"
	"remlink-client/session"
	"remlink-client/tunnel"
)

// 通过纯 Go CSTP 客户端建隧道
type SessionRunner struct {
	sess           *session.Session
	events         chan base.Event
	mu             sync.Mutex
	cancel         context.CancelFunc
	disconnectOnce sync.Once
	wg             sync.WaitGroup
	server         string
	dtlsEnabled    bool
	rememberLogin  bool
	forceForm      bool
	rememberNow    func() bool
	onProfile      func(session.ProfileManifest)
	stopped        atomic.Bool
	ssoTokenCh     chan string            // SSO v2：app 层本地回调捕获令牌后写入，唤醒 Connect 中的握手
	answersCh      chan map[string]string // 原生认证表单：UI 提交答案后写入，唤醒 WebAuth 状态机
}

func New(sess *session.Session) *SessionRunner {
	return &SessionRunner{
		sess:       sess,
		events:     make(chan base.Event, 64),
		ssoTokenCh: make(chan string, 1),
		answersCh:  make(chan map[string]string, 1),
	}
}

func (r *SessionRunner) Events() <-chan base.Event { return r.events }

func (r *SessionRunner) SetDTLS(on bool) { r.dtlsEnabled = on }

func (r *SessionRunner) SetRememberLogin(on bool) { r.rememberLogin = on }

func (r *SessionRunner) SetForceForm(on bool) { r.forceForm = on }

func (r *SessionRunner) SetRememberCheck(fn func() bool) { r.rememberNow = fn }

func (r *SessionRunner) SetProfileSync(fn func(session.ProfileManifest)) { r.onProfile = fn }

func (r *SessionRunner) shouldSaveCredentials() bool {
	if r.rememberNow != nil {
		return r.rememberNow()
	}
	return r.rememberLogin
}

// hostPort 把 "host" 或 "https://host" 规范化为 "host:443"
func hostPort(server string) string {
	server = strings.TrimPrefix(server, "https://")
	server = strings.TrimPrefix(server, "http://")
	if _, _, err := net.SplitHostPort(server); err == nil {
		return server
	}
	return net.JoinHostPort(strings.Trim(server, "[]"), "443")
}

func (r *SessionRunner) Connect(ctx context.Context, server string) error {
	if r.stopped.Load() {
		return nil
	}
	if server == "" {
		emit(r.events, base.Event{Kind: "error", Message: "缺少服务器地址"})
		return errors.New("缺少服务器地址")
	}

	ctx, cancel := context.WithCancel(ctx)
	r.mu.Lock()
	r.cancel = cancel
	r.mu.Unlock()

	base.Cfg.SetTransport(!r.dtlsEnabled, "remlink-client")
	base.InitLog()
	session.ResetPortalClient()
	session.SetSsoToken("")
	session.Sess.SetSessionToken("")

	base.Info("开始连接 ", server, " DTLS=", r.dtlsEnabled, " 自动填=", r.rememberLogin && !r.forceForm)

	// 不探测本地出口网卡时 SetRoutes 会因 localInterface 为 nil 失败
	if err := tunnel.GetLocalInterface(); err != nil {
		base.Warn("探测本地接口失败（路由可能不全）: ", err)
		emit(r.events, base.Event{Kind: "log", Message: "探测本地接口失败（路由可能不全）: " + err.Error()})
	}

	r.server = server
	hp := hostPort(server)
	host, _, _ := net.SplitHostPort(hp)
	session.SetServer(host, hp)

	emit(r.events, base.Event{Kind: "status", Status: base.StatusConnecting})
	emit(r.events, base.Event{Kind: "log", Message: "正在与网关进行身份认证…"})
	r.drainPending()

	_, err := session.InitAuth()
	if err != nil {
		var mismatch *base.CertMismatch
		if errors.As(err, &mismatch) {
			base.Warn("服务端证书与网关地址不一致，等待用户确认: ", err)
			emit(r.events, base.Event{Kind: "cert_mismatch", CertMismatch: mismatch})
			emit(r.events, base.Event{Kind: "status", Status: base.StatusError})
			return err
		}
		base.Error("认证初始化失败: ", err)
		emit(r.events, base.Event{Kind: "error", Message: "认证初始化失败: " + err.Error()})
		emit(r.events, base.Event{Kind: "status", Status: base.StatusError})
		return err
	}

	if session.SsoV2Login() == "" {
		err := errors.New("服务端未返回 WebAuth 入口")
		base.Error("认证初始化失败: ", err)
		emit(r.events, base.Event{Kind: "error", Message: "认证初始化失败: " + err.Error()})
		emit(r.events, base.Event{Kind: "status", Status: base.StatusError})
		return err
	}
	base.Info("认证初始化完成，WebAuth 入口: ", session.SsoV2Login())

	ssoToken, err := r.nativeWebAuth(ctx)
	if err != nil {
		if ctx.Err() != nil {
			// 用户主动取消（Disconnect）：状态已由取消路径下发
			emit(r.events, base.Event{Kind: "status", Status: base.StatusDisconnected})
			return ctx.Err()
		}
		base.Error("认证失败: ", err)
		emit(r.events, base.Event{Kind: "error", Message: "认证失败: " + err.Error()})
		emit(r.events, base.Event{Kind: "status", Status: base.StatusError})
		return err
	}
	if ssoToken == "" {
		emit(r.events, base.Event{Kind: "error", Message: "未获取到 SSO 令牌"})
		emit(r.events, base.Event{Kind: "status", Status: base.StatusError})
		return errors.New("未获取到 SSO 令牌")
	}

	session.SetSsoToken(ssoToken)
	return r.buildTunnel(ctx)
}

// 90s 看门狗防止认证/建隧道阻塞时无限转圈
func (r *SessionRunner) buildTunnel(ctx context.Context) error {
	done := make(chan error, 1)
	r.wg.Go(func() {
		if err := session.Dial(); err != nil {
			base.Error("重拨认证连接失败: ", err)
			done <- err
			return
		}
		if session.SsoToken() != "" {
			manifest, err := session.SSOAuth()
			if err != nil && isAbortedConn(err) {
				base.Warn("SSO 交换连接中断，重拨后重试: ", err)
				if derr := session.Dial(); derr == nil {
					manifest, err = session.SSOAuth()
				}
			}
			if err != nil {
				base.Error("SSOAuth 提交失败: ", err)
				done <- err
				return
			}
			if r.onProfile != nil {
				base.SafeGo(func() { r.onProfile(manifest) })
			}
		}
		base.Info("认证成功，正在建立安全隧道")
		emit(r.events, base.Event{Kind: "log", Message: "认证成功，正在建立安全隧道…"})
		err := tunnel.SetupTunnel(r.sess)
		if err != nil && isAbortedConn(err) {
			base.Warn("隧道协商连接中断，重拨后重试: ", err)
			if derr := session.Dial(); derr == nil {
				err = tunnel.SetupTunnel(r.sess)
			}
		}
		if err != nil {
			base.Error("建立安全隧道失败: ", err)
			done <- err
			return
		}
		if r.stopped.Load() {
			if cSess := r.sess.CSess(); cSess != nil {
				tunnel.ResetRoutes(cSess)
			}
			done <- nil
			return
		}
		base.Info("隧道已建立，连接成功")
		r.emitConnected()
		go r.watch(ctx)
		done <- nil
	})

	watchdog := time.NewTimer(90 * time.Second)
	defer watchdog.Stop()
	select {
	case err := <-done:
		if err != nil {
			emit(r.events, base.Event{Kind: "error", Message: "认证/隧道建立失败: " + err.Error()})
			emit(r.events, base.Event{Kind: "status", Status: base.StatusError})
			return err
		}
		return nil
	case <-watchdog.C:
		base.Error("连接超时：认证或隧道建立 90s 内未完成")
		_ = r.Disconnect()
		waited := make(chan struct{})
		go func() {
			r.wg.Wait()
			close(waited)
		}()
		select {
		case <-waited:
		case <-time.After(5 * time.Second):
		}
		emit(r.events, base.Event{Kind: "error", Message: "连接超时：认证或隧道建立 90s 内未完成（请查看客户端日志定位卡点）"})
		emit(r.events, base.Event{Kind: "status", Status: base.StatusError})
		return errors.New("连接超时")
	}
}

func (r *SessionRunner) Stats() *base.TunnelStats {
	cSess := r.sess.CSess()
	if cSess == nil || cSess.Stat == nil {
		return nil
	}
	st := &base.TunnelStats{
		RxBytes: cSess.Stat.BytesReceived.Load(),
		TxBytes: cSess.Stat.BytesSent.Load(),
	}
	if cSess.DtlsConnected.Load() {
		st.Channel = "DTLS"
		st.Cipher = cSess.DTLSCipherSuite
	} else {
		st.Channel = "TLS"
		st.Cipher = cSess.TLSCipherSuite
	}
	return st
}

func (r *SessionRunner) SubmitSSOToken(token string) error {
	if r.ssoTokenCh == nil {
		return errors.New("SSO 回调未就绪")
	}
	select {
	case r.ssoTokenCh <- token:
		return nil
	default:
		return errors.New("SSO 回调已在等待处理")
	}
}

// 清掉上次连接遗留的表单答案与 SSO 令牌，避免被本次认证误消费
func (r *SessionRunner) drainPending() {
	for {
		select {
		case <-r.answersCh:
		case <-r.ssoTokenCh:
		default:
			return
		}
	}
}

func (r *SessionRunner) Submit(answers map[string]string) error {
	if r.answersCh == nil {
		return nil
	}
	// 通道里只能有一份待消费答案，新的提交顶替旧的
	select {
	case <-r.answersCh:
	default:
	}
	select {
	case r.answersCh <- answers:
		return nil
	case <-time.After(2 * time.Second):
		return errors.New("认证状态未就绪，请稍后重试")
	}
}

func (r *SessionRunner) Disconnect() error {
	r.stopped.Store(true)
	r.disconnectOnce.Do(func() {
		defer func() {
			if v := recover(); v != nil {
				base.Error("断开连接时底层清理异常:", v)
			}
		}()
		r.mu.Lock()
		cancel := r.cancel
		r.mu.Unlock()
		if cancel != nil {
			cancel()
		}
		// ActiveClose 置位后 tun 不再兜底恢复路由，须在此显式恢复
		r.sess.MarkActiveClose()
		if cSess := r.sess.CSess(); cSess != nil {
			func() {
				defer func() { _ = recover() }()
				tunnel.ResetRoutes(cSess)
			}()
			func() {
				defer func() { _ = recover() }()
				cSess.Close()
			}()
		}
		func() {
			defer func() { _ = recover() }()
			if session.Conn != nil {
				_ = session.Conn.Close()
			}
		}()
		session.SetSsoToken("")
		session.Sess.SetSessionToken("")
		emit(r.events, base.Event{Kind: "status", Status: base.StatusDisconnected})
	})
	return nil
}

func isAbortedConn(err error) bool {
	if err == nil {
		return false
	}
	s := strings.ToLower(err.Error())
	for _, k := range []string{"software caused connection abort", "connection reset", "broken pipe", "use of closed network connection", "eof"} {
		if strings.Contains(s, k) {
			return true
		}
	}
	return false
}

func emit(ch chan base.Event, e base.Event) {
	select {
	case ch <- e:
	default:
	}
}

// 检查门户会话 jar 中是否已持有 portal_session cookie
func (r *SessionRunner) hasPortalSessionCookie() bool {
	u, err := url.Parse(session.BaseURL())
	if err != nil || u.Host == "" {
		return false
	}
	for _, c := range session.PortalClient().Jar.Cookies(u) {
		if c.Name == "portal_session" && c.Value != "" {
			return true
		}
	}
	return false
}
