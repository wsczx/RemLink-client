package session

import (
	"crypto/tls"
	"testing"
)

func TestPortalTLSClientCertCallbackNeverNil(t *testing.T) {
	cfg := portalTLSConfig()
	cert, err := cfg.GetClientCertificate(&tls.CertificateRequestInfo{})
	if err != nil {
		t.Fatal(err)
	}
	if cert == nil {
		t.Fatal("GetClientCertificate 返回 nil，TLS 1.3 握手会 panic")
	}
}
