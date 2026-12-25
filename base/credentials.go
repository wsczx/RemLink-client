package base

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"sort"
	"sync"
)

type SavedCredentials struct {
	Group    string `json:"group"`
	Username string `json:"username"`
	Password string `json:"password"`
}

type SavedCredential struct {
	Server   string `json:"server"`
	Group    string `json:"group"`
	Username string `json:"username"`
}

var credMu sync.Mutex

func credKey() []byte {
	host, _ := os.Hostname()
	home, _ := os.UserHomeDir()
	sum := sha256.Sum256([]byte("remlink-client:" + host + ":" + home + ":v1"))
	return sum[:]
}

func credPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	p := filepath.Join(dir, "remlink")
	if err := os.MkdirAll(p, 0o700); err != nil {
		return "", err
	}
	return filepath.Join(p, "credentials.dat"), nil
}

func readCreds() (map[string]SavedCredentials, error) {
	p, err := credPath()
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(p)
	if os.IsNotExist(err) {
		return map[string]SavedCredentials{}, nil
	}
	if err != nil {
		return nil, err
	}
	raw, err := base64.StdEncoding.DecodeString(string(data))
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(credKey())
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	if len(raw) < gcm.NonceSize()+gcm.Overhead() {
		return nil, errors.New("凭据文件损坏")
	}
	plain, err := gcm.Open(nil, raw[:gcm.NonceSize()], raw[gcm.NonceSize():], nil)
	if err != nil {
		return nil, err
	}
	var m map[string]SavedCredentials
	if err := json.Unmarshal(plain, &m); err != nil {
		return nil, err
	}
	if m == nil {
		m = map[string]SavedCredentials{}
	}
	return m, nil
}

func writeCreds(m map[string]SavedCredentials) error {
	p, err := credPath()
	if err != nil {
		return err
	}
	plain, err := json.Marshal(m)
	if err != nil {
		return err
	}
	block, err := aes.NewCipher(credKey())
	if err != nil {
		return err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return err
	}
	sealed := gcm.Seal(nonce, nonce, plain, nil)
	return writeFileAtomic(p, []byte(base64.StdEncoding.EncodeToString(sealed)), 0o600)
}

func LoadCredentials(server string) (*SavedCredentials, error) {
	credMu.Lock()
	defer credMu.Unlock()
	m, err := readCreds()
	if err != nil {
		return nil, err
	}
	c, ok := m[server]
	if !ok {
		return nil, os.ErrNotExist
	}
	return &c, nil
}

func SaveCredentials(server string, c SavedCredentials) error {
	credMu.Lock()
	defer credMu.Unlock()
	m, err := readCreds()
	if err != nil {
		return err
	}
	if c.Group == "" && c.Username == "" && c.Password == "" {
		delete(m, server)
	} else {
		m[server] = c
	}
	return writeCreds(m)
}

func ListCredentials() ([]SavedCredential, error) {
	credMu.Lock()
	defer credMu.Unlock()
	m, err := readCreds()
	if err != nil {
		return nil, err
	}
	out := make([]SavedCredential, 0, len(m))
	for server, c := range m {
		out = append(out, SavedCredential{Server: server, Group: c.Group, Username: c.Username})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Server < out[j].Server })
	return out, nil
}

func ClearCredentials(server string) error {
	return SaveCredentials(server, SavedCredentials{})
}

func ClearAllCredentials() error {
	credMu.Lock()
	defer credMu.Unlock()
	p, err := credPath()
	if err != nil {
		return err
	}
	if err := os.Remove(p); os.IsNotExist(err) {
		return nil
	} else {
		return err
	}
}
