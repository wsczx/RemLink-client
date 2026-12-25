package session

import (
	"encoding/base64"
	"net/http"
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
	if sess.Reconfigure {
		t.Fatal("新会话应重置 Reconfigure")
	}
}

func TestNewConnSessionParsesRemLinkHeaders(t *testing.T) {
	h := http.Header{}
	h.Set("X-RemLink-Policy-Name", base64.StdEncoding.EncodeToString([]byte("办公策略")))
	h.Set("X-RemLink-Group-Name", base64.StdEncoding.EncodeToString([]byte("研发组")))
	cSess := (&Session{}).NewConnSession(&h)
	if cSess.PolicyName != "办公策略" || cSess.GroupName != "研发组" {
		t.Fatalf("PolicyName=%q GroupName=%q", cSess.PolicyName, cSess.GroupName)
	}
}
