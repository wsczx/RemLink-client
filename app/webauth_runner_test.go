package app

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"remlink-client/base"
	"remlink-client/session"
)

func TestRecordCredentialsKeepsLastSubmission(t *testing.T) {
	var submitted base.SavedCredentials
	recordCredentials(&submitted, map[string]string{"username": "old", "password": "bad"})
	submitted.Group = "研发"
	recordCredentials(&submitted, map[string]string{"username": "new", "password": "good"})
	if submitted.Username != "new" || submitted.Password != "good" || submitted.Group != "研发" {
		t.Fatalf("最后一次提交凭据未生效: %+v", submitted)
	}
}

func TestDoIdentifyUsesCurrentUsername(t *testing.T) {
	var gotUser string
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]string
		_ = json.NewDecoder(r.Body).Decode(&body)
		gotUser = body["username"]
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"select_group","groups":["研发"]}`))
	}))
	defer srv.Close()
	u, _ := url.Parse(srv.URL)
	origHost, origPort := session.Host(), session.HostWithPort()
	defer session.SetServer(origHost, origPort)
	session.SetServer(u.Host, u.Host)
	session.ResetPortalClient()

	newRunner := func() *SessionRunner { return newSessionRunner(session.NewSession()) }
	deadline := func() *time.Timer { return time.NewTimer(5 * time.Second) }

	t.Run("保存的用户名自动识别", func(t *testing.T) {
		r := newRunner()
		var submitted base.SavedCredentials
		d := deadline()
		defer d.Stop()
		st, err := r.doIdentify(context.Background(), "state", d, "alice", &submitted)
		if err != nil || st.Status != "select_group" {
			t.Fatalf("自动识别失败: %v %+v", err, st)
		}
		if gotUser != "alice" || submitted.Username != "alice" {
			t.Fatalf("识别用户名不一致: got=%s submitted=%+v", gotUser, submitted)
		}
		select {
		case e := <-r.events:
			t.Fatalf("自动识别不应弹表单: %+v", e)
		default:
		}
	})

	t.Run("换账号时重新输入用户名", func(t *testing.T) {
		r := newRunner()
		r.SetForceForm(true)
		r.answersCh <- map[string]string{"username": "bob"}
		var submitted base.SavedCredentials
		d := deadline()
		defer d.Stop()
		if _, err := r.doIdentify(context.Background(), "state", d, "alice", &submitted); err != nil {
			t.Fatal(err)
		}
		select {
		case e := <-r.events:
			if e.WebAuth == nil || e.WebAuth.Status != "identify" {
				t.Fatalf("换账号应弹出用户名识别表单: %+v", e)
			}
		default:
			t.Fatal("换账号未弹出用户名识别表单")
		}
		if gotUser != "bob" || submitted.Username != "bob" {
			t.Fatalf("换账号仍按旧用户名过滤组: got=%s submitted=%+v", gotUser, submitted)
		}
	})
}
