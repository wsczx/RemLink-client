package base

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"math/big"
	"testing"
	"time"

	"software.sslmate.com/src/go-pkcs12"
)

func TestParseClientCertP12LegacyDES(t *testing.T) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "alice", OrganizationalUnit: []string{"cert-group"}},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	p12, err := pkcs12.LegacyDES.Encode(key, cert, nil, "pass123")
	if err != nil {
		t.Fatal(err)
	}

	got, err := parseClientCert(p12, "pass123")
	if err != nil {
		t.Fatalf("parseClientCert failed: %v", err)
	}
	if got.Leaf == nil || got.Leaf.Subject.CommonName != "alice" ||
		len(got.Leaf.Subject.OrganizationalUnit) != 1 || got.Leaf.Subject.OrganizationalUnit[0] != "cert-group" {
		t.Fatalf("unexpected cert identity: %+v", got.Leaf)
	}
	if _, err := parseClientCert(p12, "wrong"); err == nil {
		t.Fatal("wrong password should fail")
	}

	pemData, err := encodeClientCertPEM(got)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tls.X509KeyPair(pemData, pemData); err != nil {
		t.Fatalf("PEM roundtrip failed: %v", err)
	}
}
