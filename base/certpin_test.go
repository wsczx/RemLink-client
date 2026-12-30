package base

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha1"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"encoding/json"
	"errors"
	"math/big"
	"net"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func selfSignedDER(t *testing.T, serial int64) []byte {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(serial),
		Subject:      pkix.Name{CommonName: "remlink-test"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	return der
}

func TestCertStoreTOFU(t *testing.T) {
	store := &CertStore{}
	if err := store.load(filepath.Join(t.TempDir(), "trusted-certs.json")); err != nil {
		t.Fatal(err)
	}
	host := "vpn.example.com:443"
	first := selfSignedDER(t, 1)
	second := selfSignedDER(t, 2)

	if err := store.verify(host, [][]byte{first}); err != nil {
		t.Fatalf("首次信任失败: %v", err)
	}
	fp := store.get(host)
	if fp == "" {
		t.Fatal("首次信任未记录指纹")
	}
	if err := store.verify(host, [][]byte{first}); err != nil {
		t.Fatalf("相同证书应放行: %v", err)
	}
	if err := store.verify(host, [][]byte{second}); err == nil || !strings.Contains(err.Error(), "指纹已变更") {
		t.Fatalf("证书变更应拒绝，got %v", err)
	}
	// 重载后指纹仍在，证明已持久化
	s2 := &CertStore{}
	if err := s2.load(store.path); err != nil {
		t.Fatal(err)
	}
	if s2.get(host) != fp {
		t.Fatal("指纹未持久化")
	}
	if err := s2.reset(host); err != nil {
		t.Fatal(err)
	}
	if s2.get(host) != "" {
		t.Fatal("重置后仍有指纹")
	}
	if err := s2.verify(host, [][]byte{second}); err != nil {
		t.Fatalf("重置后应可重新信任: %v", err)
	}
}

func caDER(t *testing.T) ([]byte, *ecdsa.PrivateKey, *x509.Certificate) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber:          big.NewInt(100),
		Subject:               pkix.Name{CommonName: "remlink-test-ca"},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(time.Hour),
		KeyUsage:              x509.KeyUsageCertSign,
		BasicConstraintsValid: true,
		IsCA:                  true,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	return der, key, cert
}

func issuedDER(t *testing.T, ca *x509.Certificate, caKey *ecdsa.PrivateKey, serial int64, dns string, ip net.IP) []byte {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(serial),
		Subject:      pkix.Name{CommonName: dns},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		DNSNames:     []string{dns},
	}
	if ip != nil {
		tmpl.IPAddresses = []net.IP{ip}
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, ca, &key.PublicKey, caKey)
	if err != nil {
		t.Fatal(err)
	}
	return der
}

func fingerprintOf(der []byte) string {
	sum := sha1.Sum(der)
	return strings.ToUpper(hex.EncodeToString(sum[:]))
}

func TestCertMismatchConfirm(t *testing.T) {
	if err := certStore.load(filepath.Join(t.TempDir(), "trusted-certs.json")); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { certStore = &CertStore{} })
	caBytes, caKey, caCert := caDER(t)
	roots := x509.NewCertPool()
	roots.AddCert(caCert)
	host := "172.16.0.88:4343"
	first := issuedDER(t, caCert, caKey, 1, "vpn.example.com", nil)
	second := issuedDER(t, caCert, caKey, 2, "vpn.example.com", nil)

	err := certStore.verifyWithRoots(host, [][]byte{first, caBytes}, roots)
	var mismatch *CertMismatch
	if !errors.As(err, &mismatch) {
		t.Fatalf("CA 证书与 IP 不匹配应返回 CertMismatch，got %v", err)
	}
	if mismatch.Host != host || mismatch.Fingerprint != fingerprintOf(first) {
		t.Fatalf("CertMismatch 内容不符: %+v", mismatch)
	}
	raw, err := json.Marshal(mismatch)
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{`"host":`, `"fingerprint":`, `"reason":`} {
		if !strings.Contains(string(raw), key) {
			t.Fatalf("CertMismatch JSON 缺少 %s: %s", key, raw)
		}
	}
	if err := TrustCert(mismatch.Host, mismatch.Fingerprint); err != nil {
		t.Fatal(err)
	}
	if err := certStore.verifyWithRoots(host, [][]byte{first, caBytes}, roots); err != nil {
		t.Fatalf("用户确认后应放行: %v", err)
	}
	if err := certStore.verifyWithRoots(host, [][]byte{second, caBytes}, roots); err == nil || !strings.Contains(err.Error(), "指纹已变更") {
		t.Fatalf("确认后证书变更应拒绝，got %v", err)
	}
	if err := ResetTrust(host); err != nil {
		t.Fatal(err)
	}
	if err := certStore.verifyWithRoots(host, [][]byte{second, caBytes}, roots); !errors.As(err, &mismatch) {
		t.Fatalf("重置后应重新提示确认，got %v", err)
	}
	if okDER := issuedDER(t, caCert, caKey, 3, "vpn.example.com", net.ParseIP("172.16.0.88")); certStore.verifyWithRoots(host, [][]byte{okDER, caBytes}, roots) != nil {
		t.Fatal("带 IP SAN 的正式证书应直接放行")
	}
}
