package app

import (
	"net"
	"net/http"
	"strings"

	"remlink-client/base"
)

// 启动 SSO 本地回调服务，接服务端 302 过来的令牌
func (s *ClientService) startSSOCallback() {
	s.cbOnce.Do(func() {
		mux := http.NewServeMux()
		mux.HandleFunc("/api/sso/", s.handleSSOCallback)
		for _, addr := range []string{"127.0.0.1:29786", "[::1]:29786"} {
			ln, err := net.Listen("tcp", addr)
			if err != nil {
				base.Warn("SSO 回调监听 ", addr, " 失败:", err)
				continue
			}
			base.SafeGo(func() { _ = http.Serve(ln, mux) })
		}
	})
}

func (s *ClientService) handleSSOCallback(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	token := ""
	if len(parts) >= 3 {
		token = parts[2]
	}
	if token == "" {
		http.Error(w, "缺少令牌", http.StatusBadRequest)
		return
	}
	if ret := r.URL.Query().Get("return"); ret != "" {
		s.handlePortalReturn(ret)
	}
	s.handleSsoToken(token)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(`<html><body style="font-family:-apple-system,Segoe UI,Roboto,sans-serif;text-align:center;padding-top:90px;background:#1b2138;color:#e2e8f0"><h2>认证成功</h2><p>正在建立安全连接，请返回客户端…</p></body></html>`))
}
