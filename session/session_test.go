package session

import (
	"encoding/base64"
	"net/http"
	"sync"
	"testing"
)

func TestNewConnSessionParsesPolicyHeaders(t *testing.T) {
	h := http.Header{}
	h.Set("X-CSTP-Split-DNS", "corp.local")
	h.Add("X-CSTP-Split-DNS", "*.internal")
	h.Set("X-CSTP-Default-Domain", "corp.local")
	h.Set("X-CSTP-Tunnel-All-DNS", "false")
	h.Set("X-CSTP-Idle-Timeout", "18000")
	h.Set("X-CSTP-Disconnected-Timeout", "18000")
	h.Set("X-CSTP-Rekey-Time", "86400")
	h.Set("X-CSTP-Rekey-Method", "new-tunnel")
	h.Set("X-CSTP-Session-Timeout", "none")

	sess := &Session{}
	cSess := sess.NewConnSession(&h)
	if len(cSess.SplitDNS) != 2 || cSess.SplitDNS[0] != "corp.local" {
		t.Fatalf("SplitDNS=%v", cSess.SplitDNS)
	}
	if cSess.DefaultDomain != "corp.local" || cSess.TunnelAllDNS {
		t.Fatalf("DefaultDomain=%q TunnelAllDNS=%v", cSess.DefaultDomain, cSess.TunnelAllDNS)
	}
	if cSess.IdleTimeout != 18000 || cSess.DisconnectedTimeout != 18000 || cSess.RekeyTime != 86400 {
		t.Fatalf("timeout/rekey=%d/%d/%d", cSess.IdleTimeout, cSess.DisconnectedTimeout, cSess.RekeyTime)
	}
	if cSess.RekeyMethod != "new-tunnel" || cSess.SessionTimeout != "none" {
		t.Fatalf("RekeyMethod=%q SessionTimeout=%q", cSess.RekeyMethod, cSess.SessionTimeout)
	}
	if sess.Reconfigure() {
		t.Fatal("新会话应重置 Reconfigure")
	}
}

func TestNewConnSessionParsesRemLinkHeaders(t *testing.T) {
	h := http.Header{}
	h.Set("X-RemLink-Policy-Name", base64.StdEncoding.EncodeToString([]byte("办公策略")))
	h.Set("X-RemLink-Group-Name", base64.StdEncoding.EncodeToString([]byte("研发组")))
	cSess := NewSession().NewConnSession(&h)
	if cSess.PolicyName != "办公策略" || cSess.GroupName != "研发组" {
		t.Fatalf("PolicyName=%q GroupName=%q", cSess.PolicyName, cSess.GroupName)
	}
}

func TestSessionOwnsConnState(t *testing.T) {
	sess := NewSession()
	sess.SetSessionToken("token")
	sess.MarkActiveClose()
	sess.MarkServerClose()
	sess.MarkReconfigure()
	if sess.SessionToken() != "token" || !sess.ActiveClose() || !sess.ServerClose() || !sess.Reconfigure() {
		t.Fatal("会话状态未写入")
	}

	first := sess.NewConnSession(&http.Header{})
	if sess.CSess() != first || sess.ActiveClose() || sess.ServerClose() || sess.Reconfigure() {
		t.Fatal("新会话应接管 CSess 并复位全部标记")
	}
	second := sess.NewConnSession(&http.Header{})
	first.Close()
	if sess.CSess() != second {
		t.Fatal("旧会话关闭不应清掉新会话")
	}
	select {
	case <-first.CloseChan:
	default:
		t.Fatal("旧会话 CloseChan 应已关闭")
	}
	select {
	case <-second.CloseChan:
		t.Fatal("新会话 CloseChan 不应被旧会话关闭")
	default:
	}
	second.Close()
	if sess.CSess() != nil {
		t.Fatal("会话关闭后应清空 CSess")
	}
}

func TestSessionConcurrentState(t *testing.T) {
	sess := NewSession()
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sess.MarkReconfigure()
			sess.MarkServerClose()
			sess.MarkActiveClose()
			sess.SetSessionToken("token")
			sess.SetPreMasterSecret([]byte{1})
			_ = sess.Reconfigure()
			_ = sess.ServerClose()
			_ = sess.ActiveClose()
			_ = sess.SessionToken()
			_ = sess.PreMasterSecret()
			_ = sess.CSess()
			sess.NewConnSession(&http.Header{}).Close()
		}()
	}
	wg.Wait()
}
