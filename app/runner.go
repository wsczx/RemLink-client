package app

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"remlink-client/base"
	"remlink-client/session"
	"remlink-client/tunnel"
)

// 通过纯 Go CSTP 客户端建隧道
type SessionRunner struct {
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
	ssoTokenCh     chan string            // SSO v2：app 层本地回调捕获令牌后写入，唤醒 Connect 中的握手
	answersCh      chan map[string]string // 原生认证表单：UI 提交答案后写入，唤醒 WebAuth 状态机
}

func newSessionRunner() *SessionRunner {
	return &SessionRunner{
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
	if !strings.Contains(server, ":") {
		server += ":443"
	}
	return server
}

func (r *SessionRunner) Connect(ctx context.Context, server string) error {
	if server == "" {
		emit(r.events, base.Event{Kind: "error", Message: "缺少服务器地址"})
		return errors.New("缺少服务器地址")
	}

	ctx, cancel := context.WithCancel(ctx)
	r.mu.Lock()
	r.cancel = cancel
	r.mu.Unlock()

	base.Cfg.InsecureSkipVerify = true
	base.Cfg.NoDTLS = !r.dtlsEnabled
	base.Cfg.AgentName = "remlink-client"
	base.Cfg.AgentVersion = "0.1.1"
	base.InitLog()
	session.ResetPortalClient()

	base.Info("开始连接 ", server, " DTLS=", r.dtlsEnabled, " 自动填=", r.rememberLogin && !r.forceForm)

	// 不探测本地出口网卡时 SetRoutes 会因 localInterface 为 nil 失败
	if err := tunnel.GetLocalInterface(); err != nil {
		base.Warn("探测本地接口失败（路由可能不全）: ", err)
		emit(r.events, base.Event{Kind: "log", Message: "探测本地接口失败（路由可能不全）: " + err.Error()})
	}

	r.server = server
	hp := hostPort(server)
	session.Prof.Host = strings.TrimSuffix(
		strings.TrimPrefix(strings.TrimPrefix(server, "https://"), "http://"), ":443")
	session.Prof.HostWithPort = hp
	session.Prof.Scheme = "https://"
	session.Prof.Initialized = true

	emit(r.events, base.Event{Kind: "status", Status: base.StatusConnecting})
	emit(r.events, base.Event{Kind: "log", Message: "正在与网关进行身份认证…"})

	_, err := session.InitAuth()
	if err != nil {
		base.Error("认证初始化失败: ", err)
		emit(r.events, base.Event{Kind: "error", Message: "认证初始化失败: " + err.Error()})
		emit(r.events, base.Event{Kind: "status", Status: base.StatusError})
		return err
	}

	if session.Prof.SsoV2Login == "" {
		err := errors.New("服务端未返回 WebAuth 入口")
		base.Error("认证初始化失败: ", err)
		emit(r.events, base.Event{Kind: "error", Message: "认证初始化失败: " + err.Error()})
		emit(r.events, base.Event{Kind: "status", Status: base.StatusError})
		return err
	}
	base.Info("认证初始化完成，WebAuth 入口: ", session.Prof.SsoV2Login)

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

	session.Prof.SsoToken = ssoToken
	return r.buildTunnel(ctx)
}

// 90s 看门狗防止认证/建隧道阻塞时无限转圈
func (r *SessionRunner) buildTunnel(ctx context.Context) error {
	done := make(chan error, 1)
	r.wg.Add(1)
	go func() {
		defer r.wg.Done()
		if session.Prof.SsoToken != "" {
			if err := session.SSOAuth(); err != nil {
				base.Error("SSOAuth 提交失败: ", err)
				done <- err
				return
			}
		}
		base.Info("认证成功，正在建立安全隧道")
		emit(r.events, base.Event{Kind: "log", Message: "认证成功，正在建立安全隧道…"})
		if err := tunnel.SetupTunnel(); err != nil {
			base.Error("建立安全隧道失败: ", err)
			done <- err
			return
		}
		base.Info("隧道已建立，连接成功")
		r.emitConnected()
		go r.watch(ctx)
		done <- nil
	}()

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
		emit(r.events, base.Event{Kind: "error", Message: "连接超时：认证或隧道建立 90s 内未完成（请查看客户端日志定位卡点）"})
		emit(r.events, base.Event{Kind: "status", Status: base.StatusError})
		return errors.New("连接超时")
	}
}

// 凭据类认证直接以 state 作 sso-token；SSO 组回退 WebView 经本地回调取令牌
func (r *SessionRunner) nativeWebAuth(ctx context.Context) (string, error) {
	state := session.WebAuthStateParam(session.Prof.SsoV2Login)
	if state == "" {
		// 取不到 state（异常 URL / 旧版服务端）：回退整页 WebView 流程
		return r.webviewSso(ctx, session.Prof.SsoV2Login)
	}

	base.Info("进入原生 WebAuth 流程 state=", state)
	st, err := session.WebAuthStart(state)
	if err != nil {
		return "", err
	}

	// 整个交互式认证共用一个总超时（组选择 + 输入凭据 + 挑战码）
	deadline := time.NewTimer(10 * time.Minute)
	defer deadline.Stop()

	var lastForm *base.WebAuthForm // 上一次下发的表单，凭据错误时携带错误信息重发
	var remember base.SavedCredentials
	if r.rememberLogin && !r.forceForm {
		if saved, lerr := base.LoadCredentials(r.server); lerr == nil {
			remember = *saved
		}
	}
	autoTried := map[string]bool{} // 每个状态最多自动填充一次，避免凭据错误时死循环

	// RequireIdentify 时先收用户名，按权限过滤组清单
	if st.Status == "select_group" && st.RequireIdentify {
		origGroups := st.Groups
		if filtered, ferr := r.doIdentify(ctx, state, deadline, remember.Username, autoTried); ferr == nil {
			st = filtered
		} else {
			st = &session.WebAuthState{Status: "select_group", Groups: origGroups}
		}
	}

	for {
		base.Info("WebAuth 步骤: ", st.Status, " message=", st.Message, " sso_type=", st.SsoType)
		switch st.Status {
		case "done":
			base.Info("WebAuth 认证完成")
			if r.shouldSaveCredentials() && remember.Username != "" && remember.Password != "" {
				if serr := base.SaveCredentials(r.server, remember); serr != nil {
					base.Warn("保存登录凭据失败:", serr)
				}
			}
			return state, nil

		case "sso":
			u := st.RedirectURL
			if u == "" {
				// 服务端未给出 IdP 跳转地址（如 saml 类型）：回退 WebAuth 整页
				u = session.Prof.SsoV2Login
			}
			base.Info("第三方认证跳转 WebView: sso_type=", st.SsoType, " url=", u)
			return r.webviewSso(ctx, u)

		case "error":
			base.Warn("WebAuth 返回错误: ", st.Message)
			// 无表单上下文（start/选组前置失败）或会话已失效：终止
			if lastForm == nil || strings.Contains(st.Message, "过期") {
				if st.Message == "" {
					st.Message = "认证失败"
				}
				return "", errors.New(st.Message)
			}
			// 凭据类错误：原表单就地重发（带错误信息），允许用户重试
			f := *lastForm
			f.Error = st.Message
			emit(r.events, base.Event{Kind: "webauth", WebAuth: &f})
			ans, werr := r.waitAnswers(ctx, deadline)
			if werr != nil {
				return "", werr
			}
			st, err = webAuthSubmit(state, lastForm.Status, ans)

		case "ok":
			// 短信验证码已重发，重新展示当前表单继续等待输入
			if lastForm == nil {
				return "", errors.New("短信验证码已重发，但表单上下文丢失")
			}
			f := *lastForm
			f.Hint = "验证码已重新发送"
			emit(r.events, base.Event{Kind: "webauth", WebAuth: &f})
			ans, werr := r.waitAnswers(ctx, deadline)
			if werr != nil {
				return "", werr
			}
			st, err = webAuthSubmit(state, lastForm.Status, ans)

		case "select_group":
			form := &base.WebAuthForm{Status: "select_group", Groups: st.Groups, Hint: st.Hint, Error: st.Message}
			lastForm = form
			ans := map[string]string{}
			if remember.Group != "" && !autoTried["select_group"] && contains(st.Groups, remember.Group) {
				ans["group"] = remember.Group
				autoTried["select_group"] = true
			} else {
				emit(r.events, base.Event{Kind: "webauth", WebAuth: form})
				var werr error
				ans, werr = r.waitAnswers(ctx, deadline)
				if werr != nil {
					return "", werr
				}
				remember.Group = ans["group"]
			}
			st, err = webAuthSubmit(state, "select_group", ans)

		case "credentials", "otp", "sms", "sms_phone", "radius", "change_pwd":
			form := &base.WebAuthForm{
				Status:       st.Status,
				Hint:         st.Hint,
				Username:     st.Username,
				PhoneMasked:  st.PhoneMasked,
				ChallengeMsg: st.ChallengeMsg,
				CanResendSMS: st.Status == "sms",
			}
			auto := st.Status == "credentials" && remember.Username != "" && remember.Password != "" && !autoTried["credentials"]
			if auto {
				lastForm = form
				autoTried["credentials"] = true
				st, err = webAuthSubmit(state, "credentials", map[string]string{
					"username": remember.Username,
					"password": remember.Password,
				})
				continue
			}
			lastForm = form
			emit(r.events, base.Event{Kind: "webauth", WebAuth: form})
			ans, werr := r.waitAnswers(ctx, deadline)
			if werr != nil {
				return "", werr
			}
			if st.Status == "credentials" {
				remember.Username = ans["username"]
				remember.Password = ans["password"]
			}
			st, err = webAuthSubmit(state, st.Status, ans)

		default:
			return "", fmt.Errorf("服务端返回未知认证状态: %s", st.Status)
		}
		if err != nil {
			return "", err
		}
	}
}

// webAuthSubmit 按表单类型把 UI 答案提交到对应端点
// ans["_resend_sms"] 表示请求重发短信验证码，保持当前 sms 表单
func webAuthSubmit(state, formStatus string, ans map[string]string) (*session.WebAuthState, error) {
	fields := make([]string, 0, len(ans))
	for k := range ans {
		fields = append(fields, k)
	}
	base.Debug("提交 WebAuth 表单 ", formStatus, " 字段=", strings.Join(fields, ","))
	if ans["_resend_sms"] == "1" {
		return session.WebAuthResendSMS(state)
	}
	switch formStatus {
	case "select_group":
		return session.WebAuthSelectGroup(state, ans["group"])
	case "change_pwd":
		return session.WebAuthChangePassword(state, ans["new_password"], ans["new_password_confirm"])
	default:
		// credentials/otp/sms/sms_phone/radius：键名与服务端 WebAuthStep 对齐
		return session.WebAuthStep(state, ans)
	}
}

// doIdentify 收集用户名并提交到 /web-auth/identify，取回按权限过滤后的可选组列表
func (r *SessionRunner) doIdentify(ctx context.Context, state string, deadline *time.Timer, savedUser string, autoTried map[string]bool) (*session.WebAuthState, error) {
	username := savedUser
	if username == "" || autoTried["identify"] {
		form := &base.WebAuthForm{Status: "identify", Hint: "请输入用户名以加载可用用户组", Username: savedUser}
		emit(r.events, base.Event{Kind: "webauth", WebAuth: form})
		ans, werr := r.waitAnswers(ctx, deadline)
		if werr != nil {
			return nil, werr
		}
		username = strings.TrimSpace(ans["username"])
	} else {
		autoTried["identify"] = true
	}
	if username == "" {
		return nil, errors.New("请输入用户名")
	}
	base.Debug("提交用户名识别: ", username)
	return session.WebAuthIdentify(state, username)
}

func contains(list []string, target string) bool {
	for _, s := range list {
		if s == target {
			return true
		}
	}
	return false
}

// waitAnswers 阻塞等待 UI 提交表单答案（Submit 写入 answersCh）
func (r *SessionRunner) waitAnswers(ctx context.Context, deadline *time.Timer) (map[string]string, error) {
	select {
	case ans := <-r.answersCh:
		return ans, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-deadline.C:
		base.Warn("等待认证表单输入超时")
		return nil, errors.New("认证超时，请重新连接")
	}
}

// webviewSso 打开 WebView 完成 SSO（企微/飞书扫码或整页 WebAuth 回退），
// 等待本地回调（localhost:29786）捕获令牌
func (r *SessionRunner) webviewSso(ctx context.Context, url string) (string, error) {
	base.Info("打开 SSO WebView: ", url)
	emit(r.events, base.Event{Kind: "sso-login", URL: url})
	ssoWait := time.NewTimer(10 * time.Minute)
	defer ssoWait.Stop()
	select {
	case token := <-r.ssoTokenCh:
		base.Info("SSO 回调已收到令牌")
		return token, nil
	case <-ctx.Done():
		return "", ctx.Err()
	case <-ssoWait.C:
		base.Warn("SSO WebView 登录超时: ", url)
		return "", errors.New("WebAuth 登录超时，请重新连接")
	}
}

// emitConnected 下发连接成功状态与隧道信息
func (r *SessionRunner) emitConnected() {
	cSess := session.Sess.CSess
	emit(r.events, base.Event{Kind: "status", Status: base.StatusConnected})
	emit(r.events, base.Event{Kind: "log", Message: "隧道已建立，连接成功"})
	if cSess != nil {
		emit(r.events, base.Event{Kind: "tunnel", Tunnel: &base.TunnelInfo{
			IPv4:   cSess.VPNAddress,
			IPv6:   cSess.VPNAddress6,
			DNS:    append(append([]string{}, cSess.DNS...), cSess.DNS6...),
			MTU:    uint32(cSess.MTU),
			Server: r.server,
		}})
	}
}

// 异常中断、0x0A 重配置与 Rekey 到期时，用已有 session-token 重建隧道
func (r *SessionRunner) watch(ctx context.Context) {
	cSess := session.Sess.CSess
	closeChan := session.Sess.CloseChan
	reconfigure := session.Sess.Reconfigure

	// X-CSTP-Rekey-Time 到期主动带原 token 重建隧道（new-tunnel）
	var rekeyCancel context.CancelFunc
	if cSess != nil && cSess.RekeyTime > 0 && strings.EqualFold(cSess.RekeyMethod, "new-tunnel") {
		rekeyCtx, cancel := context.WithCancel(ctx)
		rekeyCancel = cancel
		rc := cSess
		go func() {
			timer := time.NewTimer(time.Duration(rc.RekeyTime) * time.Second)
			defer timer.Stop()
			select {
			case <-timer.C:
				session.Sess.Reconfigure = true
				rc.Close()
			case <-rekeyCtx.Done():
			}
		}()
	}
	defer func() {
		if rekeyCancel != nil {
			rekeyCancel()
		}
	}()

	select {
	case <-closeChan:
	case <-ctx.Done():
		return
	}
	if session.Sess.ActiveClose {
		return
	}
	base.Info("隧道中断，ActiveClose=", session.Sess.ActiveClose,
		" ServerClose=", session.Sess.ServerClose, " Reconfigure=", session.Sess.Reconfigure)
	if session.Sess.ServerClose {
		if cSess != nil {
			tunnel.ResetRoutes(cSess)
		}
		emit(r.events, base.Event{Kind: "status", Status: base.StatusDisconnected})
		emit(r.events, base.Event{Kind: "error", Message: "服务端已断开连接"})
		return
	}
	if session.Sess.Reconfigure || reconfigure {
		if cSess != nil {
			tunnel.ResetRoutes(cSess)
		}
		emit(r.events, base.Event{Kind: "status", Status: base.StatusReconnecting})
		emit(r.events, base.Event{Kind: "log", Message: "服务端配置已更新，正在重连获取新策略…"})
		if r.reconnectWithToken(ctx, 3, 1*time.Second) {
			emit(r.events, base.Event{Kind: "log", Message: "已应用新配置"})
			go r.watch(ctx)
		}
		return
	}

	emit(r.events, base.Event{Kind: "status", Status: base.StatusReconnecting})
	emit(r.events, base.Event{Kind: "log", Message: "连接中断，正在自动重连…"})
	if r.reconnectWithToken(ctx, 5, 2*time.Second) {
		go r.watch(ctx)
	}
}

func (r *SessionRunner) reconnectWithToken(ctx context.Context, maxRetry int, backoff time.Duration) bool {
	const maxBackoff = 30 * time.Second
	for attempt := 1; attempt <= maxRetry; attempt++ {
		select {
		case <-ctx.Done():
			return false
		case <-time.After(backoff):
		}
		if session.Sess.ActiveClose {
			return false
		}
		err := r.retryTunnel()
		if err == nil {
			base.Info("重连成功")
			r.emitConnected()
			emit(r.events, base.Event{Kind: "log", Message: "重连成功"})
			return true
		}
		base.Warn("第 ", attempt, " 次重连失败: ", err)
		emit(r.events, base.Event{Kind: "log", Message: fmt.Sprintf("第 %d 次重连失败: %v", attempt, err)})
		if strings.Contains(err.Error(), "401") {
			emit(r.events, base.Event{Kind: "status", Status: base.StatusDisconnected})
			emit(r.events, base.Event{Kind: "error", Message: "会话已过期，请重新连接"})
			return false
		}
		if backoff < maxBackoff {
			backoff *= 2
			if backoff > maxBackoff {
				backoff = maxBackoff
			}
		}
	}
	emit(r.events, base.Event{Kind: "status", Status: base.StatusDisconnected})
	emit(r.events, base.Event{Kind: "error", Message: fmt.Sprintf("自动重连 %d 次均失败，已断开连接", maxRetry)})
	return false
}

func (r *SessionRunner) Stats() *base.TunnelStats {
	cSess := session.Sess.CSess
	if cSess == nil || cSess.Stat == nil {
		return nil
	}
	st := &base.TunnelStats{
		RxBytes: cSess.Stat.BytesReceived,
		TxBytes: cSess.Stat.BytesSent,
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

func (r *SessionRunner) retryTunnel() error {
	if err := tunnel.GetLocalInterface(); err != nil {
		return err
	}
	if err := session.Dial(); err != nil {
		return err
	}
	return tunnel.SetupTunnel()
}

func (r *SessionRunner) SubmitSSOToken(token string) error {
	if r.ssoTokenCh != nil {
		select {
		case r.ssoTokenCh <- token:
		default:
		}
	}
	return nil
}

func (r *SessionRunner) Submit(answers map[string]string) error {
	if r.answersCh == nil {
		return nil
	}
	select {
	case r.answersCh <- answers:
		return nil
	case <-time.After(2 * time.Second):
		return errors.New("认证状态未就绪，请稍后重试")
	}
}

func (r *SessionRunner) Disconnect() error {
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
		session.Sess.ActiveClose = true
		if cSess := session.Sess.CSess; cSess != nil {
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
		disableKillSwitchSafe()
		emit(r.events, base.Event{Kind: "status", Status: base.StatusDisconnected})
	})
	return nil
}

func emit(ch chan base.Event, e base.Event) {
	select {
	case ch <- e:
	default:
	}
}
