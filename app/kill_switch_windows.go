//go:build windows

package app

import (
	"fmt"
	"sync"

	"remlink-client/tunnel"

	"golang.zx2c4.com/wireguard/windows/tunnel/firewall"
)

var killSwitchMu sync.Mutex

// 启用断网保护：WFP 放行当前进程、隧道接口、回环与 DHCP/NDP，
// 阻断其余明文出站。取不到隧道 LUID 时拒绝启用，避免把客户端一起锁死
func EnableKillSwitch(server string, port int) error {
	killSwitchMu.Lock()
	defer killSwitchMu.Unlock()
	luid := tunnel.WintunLUID()
	if luid == 0 {
		return fmt.Errorf("无法确定隧道接口 LUID，未启用断网保护")
	}
	firewall.DisableFirewall()
	if err := firewall.EnableFirewall(luid, false, nil); err != nil {
		return fmt.Errorf("启用 Windows 断网保护失败: %w", err)
	}
	return nil
}

// 关闭断网保护：WFP 动态会话关闭即撤销全部规则
func DisableKillSwitch() error {
	killSwitchMu.Lock()
	defer killSwitchMu.Unlock()
	firewall.DisableFirewall()
	return nil
}
