package session

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"text/template"
)

func TestAuthReplyOnlyCarriesSsoToken(t *testing.T) {
	p := &profile{
		DeviceType: "Windows", PlatformVersion: "10",
		UniqueIdGlobal: "guid-abc", SsoToken: "state-xyz",
	}
	tpl, err := template.New("auth_reply").Parse(templateAuthReply)
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := tpl.Execute(&buf, p); err != nil {
		t.Fatal(err)
	}
	got := buf.String()
	for _, want := range []string{"<sso-token>state-xyz</sso-token>", `unique-id-global="guid-abc"`} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in auth-reply: %s", want, got)
		}
	}
	for _, unwanted := range []string{"<username>", "<password>", "<group-select>"} {
		if strings.Contains(got, unwanted) {
			t.Fatalf("auth-reply should not carry %s: %s", unwanted, got)
		}
	}
}

func TestInitTemplateHasUniqueIDGlobal(t *testing.T) {
	p := &profile{
		DeviceType: "Windows", PlatformVersion: "10",
		UniqueIdGlobal: "guid-abc",
	}
	tpl, err := template.New("init").Parse(templateInit)
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := tpl.Execute(&buf, p); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), `unique-id-global="guid-abc"`) {
		t.Fatalf("missing unique-id-global in init: %s", buf.String())
	}
}

func TestProfileOwner(t *testing.T) {
	old := *prof
	defer func() { *prof = old }()
	SetServer("vpn.example.com", "vpn.example.com:443")
	SetSsoToken("state-xyz")
	if Host() != "vpn.example.com" || HostWithPort() != "vpn.example.com:443" ||
		Scheme() != "https://" || BaseURL() != "https://vpn.example.com:443" || SsoToken() != "state-xyz" {
		t.Fatalf("会话地址写入不一致: %+v", *prof)
	}
}

func TestPortalClientReusesWebAuthCookie(t *testing.T) {
	seenCookie := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/web-auth/step":
			http.SetCookie(w, &http.Cookie{Name: "portal_session", Value: "tok-123", Path: "/"})
			_, _ = w.Write([]byte(`{"status":"done"}`))
		case "/webvpn/my-apps":
			_, err := r.Cookie("portal_session")
			seenCookie = err == nil
			if !seenCookie {
				_, _ = w.Write([]byte(`{"code":401,"msg":"请先登录"}`))
				return
			}
			_, _ = w.Write([]byte(`{"code":0,"msg":"ok","data":[{"name":"oa","note":"办公","url":"https://oa.example.com"}]}`))
		}
	}))
	defer srv.Close()

	oldScheme, oldHost := prof.Scheme, prof.HostWithPort
	prof.Scheme, prof.HostWithPort = "http://", strings.TrimPrefix(srv.URL, "http://")
	defer func() { prof.Scheme, prof.HostWithPort = oldScheme, oldHost }()
	ResetPortalClient()

	st, err := WebAuthStep("state-1", map[string]string{"username": "alice"})
	if err != nil || st.Status != "done" {
		t.Fatalf("WebAuthStep: st=%+v err=%v", st, err)
	}
	portalURL := srv.URL + "/webvpn/my-apps"
	resp, err := PortalClient().Get(portalURL)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	_ = resp.Body.Close()
	if !seenCookie {
		t.Fatalf("门户请求未复用 WebAuth 会话 cookie")
	}

	ResetPortalClient()
	resp, err = PortalClient().Get(portalURL)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	_ = resp.Body.Close()
	if seenCookie {
		t.Fatalf("重置后不应残留 cookie")
	}
}

func TestWebVPNGrantForSubdomain(t *testing.T) {
	ResetPortalClient()
	u, _ := url.Parse("https://portal.example.com:4343/web-auth/step")
	PortalClient().Jar.SetCookies(u, []*http.Cookie{
		{Name: "webvpn_grant", Value: "grant-xyz", Path: "/", Domain: ".example.com", Secure: true},
	})
	if got := WebVPNGrantFor("https://oa.example.com:4343/"); got != "grant-xyz" {
		t.Fatalf("WebVPNGrantFor: got %q want grant-xyz", got)
	}
	ResetPortalClient()
	if got := WebVPNGrantFor("https://oa.example.com:4343/"); got != "" {
		t.Fatalf("重置后不应残留 grant: %q", got)
	}
}
