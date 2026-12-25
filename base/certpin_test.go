package base

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"math/big"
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
