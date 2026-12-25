package base

import (
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"software.sslmate.com/src/go-pkcs12"
)

// 管理导入的客户端证书（P12 或 PEM），供 TLS ClientAuth 使用
type ClientCertStore struct {
	mu   sync.RWMutex
	cert *tls.Certificate
	path string
}

var clientCertStore = &ClientCertStore{}

// 解析 P12/PEM 证书并持久化，之后连接自动用于 TLS ClientAuth
func ImportClientCert(data []byte, password string) (string, error) {
	cert, err := parseClientCert(data, password)
	if err != nil {
		return "", err
	}
	p, err := clientCertPath()
	if err != nil {
		return "", err
	}
	pemData, err := encodeClientCertPEM(cert)
	if err != nil {
		return "", err
	}
	if err := writeFileAtomic(p, pemData, 0o600); err != nil {
		return "", fmt.Errorf("保存客户端证书失败: %w", err)
	}
	clientCertStore.mu.Lock()
	clientCertStore.cert = cert
	clientCertStore.path = p
	clientCertStore.mu.Unlock()
	return certSubject(cert), nil
}

// 移除已导入的客户端证书
func ClearClientCert() error {
	clientCertStore.mu.Lock()
	defer clientCertStore.mu.Unlock()
	p := clientCertStore.path
	if p == "" {
		var err error
		p, err = clientCertPath()
		if err != nil {
			return err
		}
	}
	clientCertStore.cert = nil
	if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

// 返回当前已导入证书的描述信息，未导入时返回空
func ClientCertInfo() string {
	clientCertStore.mu.RLock()
	defer clientCertStore.mu.RUnlock()
	if clientCertStore.cert == nil {
		return ""
	}
	return certSubject(clientCertStore.cert)
}

// 供 TLS 握手读取客户端证书
func ClientCertificate() *tls.Certificate {
	clientCertStore.mu.RLock()
	defer clientCertStore.mu.RUnlock()
	return clientCertStore.cert
}

func InitClientCert() error {
	p, err := clientCertPath()
	if err != nil {
		return err
	}
	clientCertStore.mu.Lock()
	defer clientCertStore.mu.Unlock()
	clientCertStore.path = p
	data, err := os.ReadFile(p)
	if err != nil {
		if !os.IsNotExist(err) {
			Warn("读取客户端证书失败，忽略:", err)
		}
		return nil
	}
	if cert, err := tls.X509KeyPair(data, data); err == nil {
		clientCertStore.cert = &cert
	}
	return nil
}

func encodeClientCertPEM(cert *tls.Certificate) ([]byte, error) {
	keyDER, err := x509.MarshalPKCS8PrivateKey(cert.PrivateKey)
	if err != nil {
		return nil, fmt.Errorf("编码私钥失败: %w", err)
	}
	out := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: keyDER})
	for _, raw := range cert.Certificate {
		out = append(out, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: raw})...)
	}
	return out, nil
}

func clientCertPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	p := filepath.Join(dir, "remlink")
	if err := os.MkdirAll(p, 0o700); err != nil {
		return "", err
	}
	return filepath.Join(p, "client.pem"), nil
}

func parseClientCert(data []byte, password string) (*tls.Certificate, error) {
	if len(data) == 0 {
		return nil, errors.New("证书内容为空")
	}
	if block, _ := pem.Decode(data); block != nil {
		cert, err := tls.X509KeyPair(data, data)
		if err != nil {
			return nil, fmt.Errorf("解析 PEM 证书失败（需包含证书与私钥）: %w", err)
		}
		return &cert, nil
	}
	// 服务端用 LegacyDES 生成 P12，DecodeChain 已兼容 legacy 加密
	key, cert, ca, err := pkcs12.DecodeChain(data, password)
	if err != nil {
		return nil, fmt.Errorf("解析 P12 证书失败（密码错误或格式不支持）: %w", err)
	}
	tlsCert := tls.Certificate{
		Certificate: [][]byte{cert.Raw},
		PrivateKey:  key,
		Leaf:        cert,
	}
	for _, c := range ca {
		tlsCert.Certificate = append(tlsCert.Certificate, c.Raw)
	}
	return &tlsCert, nil
}

func certSubject(cert *tls.Certificate) string {
	if cert == nil || cert.Leaf == nil {
		return "已导入客户端证书"
	}
	sub := cert.Leaf.Subject
	return fmt.Sprintf("CN=%s OU=%v", sub.CommonName, sub.OrganizationalUnit)
}
