package base

import "testing"

func TestRuntimeConfigOwnsTransport(t *testing.T) {
	old := Cfg
	defer func() { Cfg = old }()
	Cfg = &RuntimeConfig{agentName: "remlink-client", agentVersion: Version()}
	if Cfg.NoDTLS() || Cfg.AgentName() != "remlink-client" || Cfg.AgentVersion() != Version() {
		t.Fatal("默认协议参数不正确")
	}
	Cfg.SetTransport(true, "remlink-client")
	if !Cfg.NoDTLS() {
		t.Fatal("SetTransport 未写入 NoDTLS")
	}
	Cfg.SetLogLevel("Debug")
	if Cfg.LogLevel() != "Debug" || Cfg.LogPath() != "" {
		t.Fatal("日志配置读写不一致")
	}
}

func TestLocalInterfaceOwnsSnapshot(t *testing.T) {
	ifaceMu.Lock()
	old := localIface
	ifaceMu.Unlock()
	defer func() {
		ifaceMu.Lock()
		localIface = old
		ifaceMu.Unlock()
	}()
	SetLocalInterface("eth0", "10.0.0.2", "aa:bb", "10.0.0.1")
	got := LocalInterface()
	if got.Name != "eth0" || got.Gateway != "10.0.0.1" {
		t.Fatalf("网卡信息不一致: %+v", got)
	}
	got.Gateway = "changed"
	if LocalInterface().Gateway != "10.0.0.1" {
		t.Fatal("返回的副本不应影响内部状态")
	}
}
