package app

import (
	"net"
	"strconv"
	"sync/atomic"

	"remlink-client/session"
)

var killSwitchOn atomic.Bool

// 返回断网保护当前开关状态
func KillSwitchEnabled() bool { return killSwitchOn.Load() }

// 启用或关闭断网保护，是开关状态的唯一写入口
// 启用时从当前网关地址解析服务端 host/port，供各平台放行 VPN 端口
func ApplyKillSwitch(on bool) error {
	if !on {
		if err := DisableKillSwitch(); err != nil {
			return err
		}
		killSwitchOn.Store(false)
		return nil
	}
	host := session.HostWithPort()
	port := 443
	if h, p, err := net.SplitHostPort(host); err == nil {
		host = h
		if pp, e := strconv.Atoi(p); e == nil {
			port = pp
		}
	}
	if err := EnableKillSwitch(host, port); err != nil {
		killSwitchOn.Store(false)
		return err
	}
	killSwitchOn.Store(true)
	return nil
}

func disableKillSwitchSafe() {
	defer func() { _ = recover() }()
	if DisableKillSwitch() == nil {
		killSwitchOn.Store(false)
	}
}
