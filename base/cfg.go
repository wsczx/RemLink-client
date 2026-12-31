package base

import (
	"crypto/tls"
	"runtime"
	"sync"
)

// 持有本次连接的协议运行参数，字段只能由自身方法写入
type RuntimeConfig struct {
	mu           sync.RWMutex
	logLevel     string
	logPath      string
	noDTLS       bool
	agentName    string
	agentVersion string
}

var (
	Cfg            = &RuntimeConfig{agentName: "remlink-client", agentVersion: Version()}
	ifaceMu        sync.RWMutex
	localIface     Interface
	VerifyPeerCert func(host string, rawCerts [][]byte) error
	ClientCert     func() *tls.Certificate
)

// 返回本机出口网卡信息副本，调用方只读
func LocalInterface() Interface {
	ifaceMu.RLock()
	defer ifaceMu.RUnlock()
	return localIface
}

// 探测完成后一次性写入
func SetLocalInterface(name, ip4, mac, gateway string) {
	ifaceMu.Lock()
	localIface = Interface{Name: name, Ip4: ip4, Mac: mac, Gateway: gateway}
	ifaceMu.Unlock()
}

func (c *RuntimeConfig) LogLevel() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.logLevel
}

func (c *RuntimeConfig) LogPath() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.logPath
}

func (c *RuntimeConfig) NoDTLS() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.noDTLS
}

func (c *RuntimeConfig) AgentVersion() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.agentVersion
}

func (c *RuntimeConfig) AgentName() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.agentName == "" {
		return "remlink-client"
	}
	return c.agentName
}

// 协议请求 UA：客户端名/版本 + 平台，服务端据此判定移动端能力
func (c *RuntimeConfig) AgentUA() string {
	return c.AgentName() + "/" + c.AgentVersion() + " (" + runtime.GOOS + ")"
}

func (c *RuntimeConfig) SetLogLevel(level string) {
	c.mu.Lock()
	c.logLevel = level
	c.mu.Unlock()
}

// 每次连接前一次性写入协议参数
func (c *RuntimeConfig) SetTransport(noDTLS bool, agentName string) {
	c.mu.Lock()
	c.noDTLS = noDTLS
	c.agentName = agentName
	c.mu.Unlock()
}

func SetVerifyPeerCert(fn func(host string, rawCerts [][]byte) error) {
	VerifyPeerCert = fn
}

func SetClientCert(fn func() *tls.Certificate) {
	ClientCert = fn
}

type Interface struct {
	Name    string `json:"name"`
	Ip4     string `json:"ip4"`
	Mac     string `json:"mac"`
	Gateway string `json:"gateway"`
}
