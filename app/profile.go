package app

import (
	"strings"

	"remlink-client/base"
	"remlink-client/session"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// 旧版每次连接都把别名写成网关地址
func legacyAlias(name, host string) bool {
	name = strings.TrimSpace(name)
	return name != "" && (name == host || name == strings.TrimPrefix(host, "https://"))
}

func hasLegacyAlias(servers []base.ServerEntry) bool {
	for _, s := range servers {
		if legacyAlias(s.Name, s.Host) {
			return true
		}
	}
	return false
}

// 认证成功后按服务端 profile 同步网关别名，哈希未变且无历史别名则跳过
func (c *ConnectionManager) syncProfile(m session.ProfileManifest) {
	if m.URI == "" || m.Hash == "" {
		return
	}
	cfg := c.svc.Config.Get()
	if cfg.ProfileHash == m.Hash && !hasLegacyAlias(cfg.Servers) {
		return
	}
	hosts, err := session.FetchProfileHosts(m)
	if err != nil {
		base.Warn("同步服务端 profile 失败: ", err)
		return
	}
	if err := c.svc.Config.Update(func(cfg *base.AppConfig) {
		for _, h := range hosts {
			addr, err := normalizeServer(h.Address)
			if err != nil {
				continue
			}
			found := false
			for i := range cfg.Servers {
				if cfg.Servers[i].Host != addr {
					continue
				}
				if strings.TrimSpace(cfg.Servers[i].Name) == "" || legacyAlias(cfg.Servers[i].Name, cfg.Servers[i].Host) {
					cfg.Servers[i].Name = h.Name
				}
				found = true
				break
			}
			if !found {
				cfg.Servers = append(cfg.Servers, base.ServerEntry{Name: h.Name, Host: addr})
			}
		}
		cfg.ProfileHash = m.Hash
	}); err != nil {
		base.Warn("保存服务端 profile 失败: ", err)
		return
	}
	if app := application.Get(); app != nil {
		app.Event.Emit("event", base.Event{Kind: "servers"})
	}
}
