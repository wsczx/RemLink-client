package base

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
)

// 客户端持久化配置。只放值类型与整体替换的 slice
// 避免 Update 浅拷贝后并发读写同一底层数组
type AppConfig struct {
	Servers        []ServerEntry `json:"servers"`
	LastServer     string        `json:"last_server"`
	AutoConnect    bool          `json:"auto_connect"`
	RememberLogin  bool          `json:"remember_login"`
	Transport      string        `json:"transport"` // "" / "auto" 自动优先 UDP，"tcp" 仅 TCP
	MinimizeToTray *bool         `json:"minimize_to_tray,omitempty"`
	LogLevel       string        `json:"log_level,omitempty"`
	ProfileHash    string        `json:"profile_hash,omitempty"`
	Notices        []Notice      `json:"notices,omitempty"`
}

func (c *AppConfig) Tray() bool {
	return c.MinimizeToTray == nil || *c.MinimizeToTray
}

// 持有配置快照，是本地配置的唯一可写 owner
type ConfigManager struct {
	mu   sync.Mutex
	snap atomic.Pointer[AppConfig]
}

// 读取本地配置并构造管理器，文件不存在时用零值
func NewConfig() *ConfigManager {
	cfg, err := load()
	if err != nil {
		cfg = &AppConfig{}
	}
	m := &ConfigManager{}
	m.snap.Store(cfg)
	return m
}

// 返回当前配置快照，调用方只读
func (m *ConfigManager) Get() *AppConfig { return m.snap.Load() }

// 在副本上修改配置，落盘成功后原子替换快照
func (m *ConfigManager) Update(fn func(*AppConfig)) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	old := m.snap.Load()
	next := *old
	fn(&next)
	if err := next.save(); err != nil {
		return err
	}
	m.snap.Store(&next)
	return nil
}

// 返回配置文件路径（跨平台用户配置目录）
func Path() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	p := filepath.Join(dir, "remlink")
	if err := os.MkdirAll(p, 0o700); err != nil {
		return "", err
	}
	return filepath.Join(p, "config.json"), nil
}

func load() (*AppConfig, error) {
	p, err := Path()
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(p)
	if err != nil {
		if os.IsNotExist(err) {
			return &AppConfig{}, nil
		}
		return nil, err
	}
	var c AppConfig
	if err := json.Unmarshal(data, &c); err != nil {
		return nil, err
	}
	return &c, nil
}

func (c *AppConfig) save() error {
	p, err := Path()
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return writeFileAtomic(p, data, 0o600)
}

func writeFileAtomic(path string, data []byte, perm os.FileMode) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".tmp-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer func() { _ = os.Remove(tmpName) }()
	if err := tmp.Chmod(perm); err != nil {
		_ = tmp.Close()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpName, path)
}
