package app

import (
	"crypto/sha1"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"remlink-client/base"
	"remlink-client/session"
)

const syncProfileXML = `<?xml version="1.0" encoding="UTF-8"?>
<AnyConnectProfile xmlns="http://schemas.xmlsoap.org/encoding/">
    <ServerList>
        <HostEntry><HostName>主服务器</HostName><HostAddress>https://vpn.zh.example.com:59527</HostAddress></HostEntry>
        <HostEntry><HostName>备服务器</HostName><HostAddress>https://vpn.example.com:59527</HostAddress></HostEntry>
    </ServerList>
</AnyConnectProfile>`

func profileTestManifest(t *testing.T) session.ProfileManifest {
	t.Helper()
	sum := sha1.Sum([]byte(syncProfileXML))
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(syncProfileXML))
	}))
	t.Cleanup(srv.Close)
	return session.ProfileManifest{URI: "/profile.xml", Hash: hex.EncodeToString(sum[:]), Host: srv.URL}
}

func TestSyncProfileKeepsLocalAliases(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	m := profileTestManifest(t)
	c := newConnectionManager(Services{Config: base.NewConfig()}, &WindowManager{}, session.NewSession())
	if err := c.svc.Config.Update(func(cfg *base.AppConfig) {
		cfg.Servers = []base.ServerEntry{
			{Name: "我的备用", Host: "https://vpn.example.com:59527"},
			{Name: "我的主服务器", Host: "https://vpn.zh.example.com:59527"},
		}
	}); err != nil {
		t.Fatal(err)
	}
	c.syncProfile(m)
	cfg := c.svc.Config.Get()
	if cfg.ProfileHash != m.Hash || len(cfg.Servers) != 2 {
		t.Fatalf("profile 同步结果异常: %+v", cfg)
	}
	if cfg.Servers[0].Name != "我的备用" || cfg.Servers[1].Name != "我的主服务器" {
		t.Fatal("服务端 profile 不应覆盖本地已有别名")
	}
}

func TestSyncProfileFillsEmptyNameOnly(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	m := profileTestManifest(t)
	c := newConnectionManager(Services{Config: base.NewConfig()}, &WindowManager{}, session.NewSession())
	if err := c.svc.Config.Update(func(cfg *base.AppConfig) {
		cfg.Servers = []base.ServerEntry{{Host: "https://vpn.example.com:59527"}}
	}); err != nil {
		t.Fatal(err)
	}
	c.syncProfile(m)
	cfg := c.svc.Config.Get()
	if len(cfg.Servers) != 2 || cfg.Servers[0].Name != "备服务器" {
		t.Fatalf("空别名应由服务端 profile 补齐: %+v", cfg.Servers)
	}
	if cfg.Servers[1].Name != "主服务器" || cfg.Servers[1].Host != "https://vpn.zh.example.com:59527" {
		t.Fatalf("新增网关别名不正确: %+v", cfg.Servers[1])
	}
}

func TestSyncProfileReplacesLegacyAliases(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	sum := sha1.Sum([]byte(syncProfileXML))
	var gets atomic.Int32
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gets.Add(1)
		_, _ = w.Write([]byte(syncProfileXML))
	}))
	defer srv.Close()
	m := session.ProfileManifest{URI: "/profile.xml", Hash: hex.EncodeToString(sum[:]), Host: srv.URL}

	c := newConnectionManager(Services{Config: base.NewConfig()}, &WindowManager{}, session.NewSession())
	if err := c.svc.Config.Update(func(cfg *base.AppConfig) {
		cfg.ProfileHash = m.Hash
		cfg.Servers = []base.ServerEntry{
			{Name: "vpn.example.com:59527", Host: "https://vpn.example.com:59527"},
			{Name: "https://vpn.zh.example.com:59527", Host: "https://vpn.zh.example.com:59527"},
			{Name: "我的备用", Host: "https://old.example.com:59527"},
		}
	}); err != nil {
		t.Fatal(err)
	}
	c.syncProfile(m)
	cfg := c.svc.Config.Get()
	if gets.Load() != 1 {
		t.Fatal("哈希未变但存在历史别名时应重新拉取 profile")
	}
	if cfg.Servers[0].Name != "备服务器" || cfg.Servers[1].Name != "主服务器" {
		t.Fatalf("旧版地址别名应由服务端 profile 替换: %+v", cfg.Servers)
	}
	if cfg.Servers[2].Name != "我的备用" {
		t.Fatal("用户自定义别名不应被覆盖")
	}
	c.syncProfile(m)
	if gets.Load() != 1 {
		t.Fatal("历史别名清理完后应按哈希跳过")
	}
}
