package base

import (
	"crypto/sha1"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// 正式 CA 证书与网关地址不匹配，需用户确认后按指纹固定
type CertMismatch struct {
	Host        string `json:"host"`
	Fingerprint string `json:"fingerprint"`
	Reason      string `json:"reason"`
}

func (e *CertMismatch) Error() string {
	return "服务端证书与网关地址不匹配: " + e.Reason
}

// 按 host:port 保存首次信任的服务端证书指纹（SHA-1 大写十六进制）
type CertStore struct {
	mu    sync.Mutex
	path  string
	trust map[string]string
}

var certStore = &CertStore{}

// 初始化默认信任库，注入到 TLS 握手校验点
func InitCertStore() error {
	p, err := certStorePath()
	if err != nil {
		return err
	}
	return certStore.load(p)
}

// 在 TLS 握手时校验服务端证书：首次信任并记住，后续指纹变更则拒绝
func VerifyServerCert(host string, rawCerts [][]byte) error {
	return certStore.verify(host, rawCerts)
}

// 返回指定 host 已信任的证书指纹
func TrustedFingerprint(host string) string {
	return certStore.get(host)
}

// 清除指定 host 的信任记录，下次连接重新执行首次信任
func ResetTrust(host string) error {
	return certStore.reset(host)
}

// 用户确认地址不匹配后，按 host:port 固定服务端证书指纹
func TrustCert(host, fingerprint string) error {
	return certStore.trustCert(host, fingerprint)
}

func certStorePath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	p := filepath.Join(dir, "remlink")
	if err := os.MkdirAll(p, 0o700); err != nil {
		return "", err
	}
	return filepath.Join(p, "trusted-certs.json"), nil
}

func (s *CertStore) load(path string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.path = path
	s.trust = make(map[string]string)
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		Warn("读取证书信任库失败，忽略:", err)
		return nil
	}
	if err := json.Unmarshal(data, &s.trust); err != nil {
		Warn("证书信任库损坏，忽略:", err)
		s.trust = make(map[string]string)
		return nil
	}
	return nil
}

func (s *CertStore) save() error {
	data, err := json.MarshalIndent(s.trust, "", "  ")
	if err != nil {
		return err
	}
	return writeFileAtomic(s.path, data, 0o600)
}

func normalizeHost(host string) string {
	host = strings.TrimPrefix(strings.TrimPrefix(strings.TrimSpace(host), "https://"), "http://")
	host = strings.TrimSuffix(host, "/")
	if host == "" {
		return ""
	}
	if _, _, err := net.SplitHostPort(host); err == nil {
		return host
	}
	return net.JoinHostPort(strings.Trim(host, "[]"), "443")
}

func certHostname(host string) string {
	h, _, err := net.SplitHostPort(normalizeHost(host))
	if err != nil {
		return ""
	}
	return strings.Trim(h, "[]")
}

func (s *CertStore) get(host string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.trust[normalizeHost(host)]
}

func (s *CertStore) reset(host string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.trust, normalizeHost(host))
	return s.save()
}

func (s *CertStore) trustCert(host, fingerprint string) error {
	host = normalizeHost(host)
	fingerprint = strings.ToUpper(strings.TrimSpace(fingerprint))
	if host == "" || len(fingerprint) != 40 {
		return errors.New("证书指纹或网关地址无效")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.trust == nil {
		s.trust = make(map[string]string)
	}
	s.trust[host] = fingerprint
	return s.save()
}

func (s *CertStore) verify(host string, rawCerts [][]byte) error {
	return s.verifyWithRoots(host, rawCerts, nil)
}

func (s *CertStore) verifyWithRoots(host string, rawCerts [][]byte, roots *x509.CertPool) error {
	if len(rawCerts) == 0 {
		return errors.New("服务端未返回 TLS 证书")
	}
	certs := make([]*x509.Certificate, 0, len(rawCerts))
	for _, raw := range rawCerts {
		cert, err := x509.ParseCertificate(raw)
		if err != nil {
			return fmt.Errorf("解析服务端证书失败: %w", err)
		}
		certs = append(certs, cert)
	}
	leaf := certs[0]
	now := time.Now()
	if now.Before(leaf.NotBefore) || now.After(leaf.NotAfter) {
		return errors.New("服务端证书已过期或尚未生效")
	}
	sum := sha1.Sum(leaf.Raw)
	fp := strings.ToUpper(hex.EncodeToString(sum[:]))
	host = normalizeHost(host)

	s.mu.Lock()
	defer s.mu.Unlock()
	if s.trust == nil {
		s.trust = make(map[string]string)
	}
	old, trusted := s.trust[host]
	if trusted && !strings.EqualFold(old, fp) {
		return fmt.Errorf("服务端证书指纹已变更（host=%s 期望 %s 实际 %s），可能是中间人攻击或服务端更换了证书；确认可信后请清除本地信任记录再连接", host, old, fp)
	}
	inter := x509.NewCertPool()
	for _, cert := range certs[1:] {
		inter.AddCert(cert)
	}
	// 正式 CA 证书按标准链与主机名校验，自签证书才走指纹固定
	if _, err := leaf.Verify(x509.VerifyOptions{
		Roots:         roots,
		Intermediates: inter,
		KeyUsages:     []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}); err == nil {
		if err := leaf.VerifyHostname(certHostname(host)); err != nil {
			if trusted {
				return nil
			}
			return &CertMismatch{Host: host, Fingerprint: fp, Reason: err.Error()}
		}
		return nil
	}
	if trusted {
		return nil
	}
	s.trust[host] = fp
	if err := s.save(); err != nil {
		return fmt.Errorf("保存证书信任记录失败: %w", err)
	}
	Info("首次信任服务端证书 host=", host, " sha1=", fp)
	return nil
}
