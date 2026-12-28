//go:build darwin

package app

import (
	"fmt"
	"strings"

	"remlink-client/base"
	"remlink-client/session"
)

const pfAnchor = "remlink_killswitch"

// 启用断网保护：pf anchor 放行回环、隧道接口与到服务端的流量，阻断其余明文出站
func EnableKillSwitch(server string, port int) error {
	tunName := ""
	if cSess := session.Sess.CSess(); cSess != nil {
		tunName = cSess.TunName
	}
	if tunName == "" {
		return fmt.Errorf("无法确定隧道接口名，未启用断网保护")
	}
	if _, err := base.HelperExec("pf-anchor", nil, ""); err != nil {
		return err
	}
	if _, err := base.HelperExec("pfctl", []string{"-a", pfAnchor, "-F", "all"}, ""); err != nil {
		return fmt.Errorf("清理旧 pf 规则失败: %w", err)
	}
	rules := fmt.Sprintf(`
pass quick on lo0 all
pass quick on %s all
pass out quick proto tcp from any to %s port %d keep state
pass out quick proto udp from any to %s port %d keep state
block drop out all
`, tunName, server, port, server, port)
	if _, err := base.HelperExec("pfctl", []string{"-a", pfAnchor, "-f", "-"}, rules); err != nil {
		return fmt.Errorf("加载 pf 断网保护规则失败: %w", err)
	}
	if _, err := base.HelperExec("pfctl", []string{"-e"}, ""); err != nil && !strings.Contains(err.Error(), "already enabled") {
		return fmt.Errorf("启用 pf 失败: %w", err)
	}
	base.Info("macOS 断网保护已启用")
	return nil
}

func DisableKillSwitch() error {
	if !base.AdminHelperInstalled() {
		return nil
	}
	_, err := base.HelperExec("pfctl", []string{"-a", pfAnchor, "-F", "all"}, "")
	return err
}
