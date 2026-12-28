package utils_test

import (
	"net/http"
	"strings"
	"testing"

	"remlink-client/base"
	"remlink-client/utils"
)

func TestSetCommonHeaderRemLinkUA(t *testing.T) {
	req, _ := http.NewRequest(http.MethodPost, "https://example.com/", nil)
	utils.SetCommonHeader(req)
	ua := req.Header.Get("User-Agent")
	if !strings.Contains(ua, "remlink-client") || strings.Contains(strings.ToLower(ua), "anyconnect") {
		t.Fatalf("unexpected UA: %s", ua)
	}
	if base.Cfg.AgentName() != "remlink-client" {
		t.Fatalf("unexpected AgentName: %s", base.Cfg.AgentName())
	}
}
