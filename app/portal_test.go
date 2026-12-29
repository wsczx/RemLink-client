package app

import (
	"net/http/httptest"
	"strings"
	"testing"

	"remlink-client/base"
)

func TestSetPortalAgentUsesRemLinkIdentity(t *testing.T) {
	req := httptest.NewRequest("GET", "https://vpn.example.com/portal/api/devices", nil)
	setPortalAgent(req)
	ua := req.Header.Get("User-Agent")
	if ua != base.Cfg.AgentName() || !strings.Contains(ua, "remlink-client") {
		t.Fatalf("门户请求未携带专属客户端标识: %q", ua)
	}
}
