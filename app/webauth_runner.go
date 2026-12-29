package app

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"remlink-client/base"
	"remlink-client/session"
)

// 凭据类认证直接以 state 作 sso-token；SSO 组回退 WebView 经本地回调取令牌
func (r *SessionRunner) nativeWebAuth(ctx context.Context) (string, error) {
	state := session.WebAuthStateParam(session.SsoV2Login())
	if state == "" {
		// 取不到 state（异常 URL / 旧版服务端）：回退整页 WebView 流程
		return r.webviewSso(ctx, session.SsoV2Login())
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
	var submitted base.SavedCredentials // 最后一次实际提交的凭据，认证成功时以此为准保存
	autoTried := map[string]bool{}      // 每个状态最多自动填充一次，避免凭据错误时死循环

	// RequireIdentify 时先收用户名，按权限过滤组清单
	if st.Status == "select_group" && st.RequireIdentify {
		origGroups := st.Groups
		if filtered, ferr := r.doIdentify(ctx, state, deadline, remember.Username, &submitted); ferr == nil {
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
			if r.shouldSaveCredentials() && submitted.Username != "" && submitted.Password != "" {
				if serr := base.SaveCredentials(r.server, submitted); serr != nil {
					base.Warn("保存登录凭据失败:", serr)
				}
			}
			return state, nil

		case "sso":
			u := st.RedirectURL
			if u == "" {
				// 服务端未给出 IdP 跳转地址（如 saml 类型）：回退 WebAuth 整页
				u = session.SsoV2Login()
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
			if lastForm.Status == "credentials" {
				recordCredentials(&submitted, ans)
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
			}
			submitted.Group = ans["group"]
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
				ans := map[string]string{
					"username": remember.Username,
					"password": remember.Password,
				}
				recordCredentials(&submitted, ans)
				st, err = webAuthSubmit(state, "credentials", ans)
				continue
			}
			lastForm = form
			emit(r.events, base.Event{Kind: "webauth", WebAuth: form})
			ans, werr := r.waitAnswers(ctx, deadline)
			if werr != nil {
				return "", werr
			}
			if st.Status == "credentials" {
				recordCredentials(&submitted, ans)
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

// 记录本次实际提交的凭据，自动填充与表单重试走同一入口
func recordCredentials(submitted *base.SavedCredentials, ans map[string]string) {
	submitted.Username = ans["username"]
	submitted.Password = ans["password"]
}

// doIdentify 收集用户名并提交到 /web-auth/identify，取回按权限过滤后的可选组列表
func (r *SessionRunner) doIdentify(ctx context.Context, state string, deadline *time.Timer, savedUser string, submitted *base.SavedCredentials) (*session.WebAuthState, error) {
	username := savedUser
	if username == "" || r.forceForm {
		form := &base.WebAuthForm{Status: "identify", Hint: "请输入用户名以加载可用用户组", Username: savedUser}
		emit(r.events, base.Event{Kind: "webauth", WebAuth: form})
		ans, werr := r.waitAnswers(ctx, deadline)
		if werr != nil {
			return nil, werr
		}
		username = strings.TrimSpace(ans["username"])
	}
	if username == "" {
		return nil, errors.New("请输入用户名")
	}
	base.Debug("提交用户名识别: ", username)
	submitted.Username = username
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
