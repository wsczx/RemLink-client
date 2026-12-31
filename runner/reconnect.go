package runner

import (
	"context"
	"fmt"
	"runtime"
	"strings"
	"time"

	"remlink-client/base"
	"remlink-client/session"
	"remlink-client/tunnel"
)

// emitConnected 下发连接成功状态与隧道信息
func (r *SessionRunner) emitConnected() {
	cSess := r.sess.CSess()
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
	cSess := r.sess.CSess()
	if cSess == nil {
		return
	}
	reconfigure := r.sess.Reconfigure()

	// X-CSTP-Rekey-Time 到期主动带原 token 重建隧道（new-tunnel）
	var rekeyCancel context.CancelFunc
	if cSess.RekeyTime > 0 && strings.EqualFold(cSess.RekeyMethod, "new-tunnel") {
		rekeyCtx, cancel := context.WithCancel(ctx)
		rekeyCancel = cancel
		rc := cSess
		go func() {
			timer := time.NewTimer(time.Duration(rc.RekeyTime) * time.Second)
			defer timer.Stop()
			select {
			case <-timer.C:
				r.sess.MarkReconfigure()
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
	case <-cSess.CloseChan:
	case <-ctx.Done():
		return
	}
	if r.sess.ActiveClose() {
		return
	}
	base.Info("隧道中断，ActiveClose=", r.sess.ActiveClose(),
		" ServerClose=", r.sess.ServerClose(), " Reconfigure=", r.sess.Reconfigure())
	if r.sess.ServerClose() {
		tunnel.ResetRoutes(cSess)
		emit(r.events, base.Event{Kind: "error", Message: "服务端已断开连接"})
		emit(r.events, base.Event{Kind: "status", Status: base.StatusDisconnected})
		return
	}
	if r.sess.Reconfigure() || reconfigure {
		tunnel.ResetRoutes(cSess)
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
	// 锁屏断网恢复较慢，手机端拉长重试窗口覆盖整个锁屏期
	maxRetry := 5
	if runtime.GOOS == "android" {
		maxRetry = 20
	}
	if r.reconnectWithToken(ctx, maxRetry, 2*time.Second) {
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
		if r.sess.ActiveClose() {
			return false
		}
		err := r.retryTunnel()
		if err == nil {
			base.Info("重连成功")
			r.emitConnected()
			emit(r.events, base.Event{Kind: "log", Message: "重连成功"})
			if !r.hasPortalSessionCookie() {
				emit(r.events, base.Event{Kind: "notice", Notice: &base.Notice{
					Level: "warn",
					Text:  "门户会话令牌未同步，门户功能可能暂不可用，请尝试重新连接",
				}})
			}
			return true
		}
		base.Warn("第 ", attempt, " 次重连失败: ", err)
		emit(r.events, base.Event{Kind: "log", Message: fmt.Sprintf("第 %d 次重连失败: %v", attempt, err)})
		if strings.Contains(err.Error(), "401") {
			emit(r.events, base.Event{Kind: "error", Message: "会话已过期，请重新连接"})
			emit(r.events, base.Event{Kind: "status", Status: base.StatusDisconnected})
			return false
		}
		// 授权类失败重试也不会成功，直接回到断开态等用户处理
		if strings.Contains(err.Error(), "授权") || strings.Contains(err.Error(), "拒绝建立 TUN") {
			emit(r.events, base.Event{Kind: "error", Message: err.Error()})
			emit(r.events, base.Event{Kind: "status", Status: base.StatusDisconnected})
			return false
		}
		if backoff < maxBackoff {
			backoff *= 2
			if backoff > maxBackoff {
				backoff = maxBackoff
			}
		}
	}
	emit(r.events, base.Event{Kind: "error", Message: fmt.Sprintf("自动重连 %d 次均失败，已断开连接", maxRetry)})
	emit(r.events, base.Event{Kind: "status", Status: base.StatusDisconnected})
	return false
}

// 门户令牌被服务端吊销（门户登出、SSO 分组变更）后隧道仍在，带原 session-token 重建一次换取新门户 cookie
func (r *SessionRunner) RenewPortalSession() bool {
	cSess := r.sess.CSess()
	if cSess == nil || r.sess.ActiveClose() {
		return false
	}
	base.Info("门户会话已失效，重建隧道刷新门户 cookie")
	r.sess.MarkReconfigure()
	cSess.Close()
	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		time.Sleep(300 * time.Millisecond)
		if r.sess.CSess() != cSess && r.hasPortalSessionCookie() {
			return true
		}
	}
	return false
}

func (r *SessionRunner) retryTunnel() error {
	if err := tunnel.GetLocalInterface(); err != nil {
		return err
	}
	if err := session.Dial(); err != nil {
		return err
	}
	return tunnel.SetupTunnel(r.sess)
}
