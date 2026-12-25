//go:build linux

package app

import (
	"fmt"

	"remlink-client/base"
	"remlink-client/session"
)

// Linux 断网保护：用 iptables 在 OUTPUT 链前置一个专用链，
// 仅放行回环 / 经隧道接口的流量 / 到 VPN 服务端端口的流量，其余明文出网 DROP
const killSwitchChain = "REMLINK_KS"

// 启用断网保护。server 为 VPN 服务端 host，port 为其监听端口
func EnableKillSwitch(server string, port int) error {
	// 建链（已存在则忽略错误）
	_ = runIPT("-N", killSwitchChain)
	// 清空旧规则，避免重复叠加
	_ = runIPT("-F", killSwitchChain)

	tunName := ""
	if cSess := session.Sess.CSess; cSess != nil {
		tunName = cSess.TunName
	}
	if tunName == "" {
		return fmt.Errorf("无法确定隧道接口名，未启用断网保护")
	}
	rules := [][]string{
		{"-A", killSwitchChain, "-o", "lo", "-j", "ACCEPT"},
		{"-A", killSwitchChain, "-o", tunName, "-j", "ACCEPT"},
		{"-A", killSwitchChain, "-p", "tcp", "-d", server, "--dport", fmt.Sprintf("%d", port), "-j", "ACCEPT"},
		{"-A", killSwitchChain, "-p", "udp", "--dport", "53", "-j", "ACCEPT"},
		{"-A", killSwitchChain, "-p", "tcp", "--dport", "53", "-j", "ACCEPT"},
		{"-A", killSwitchChain, "-m", "state", "--state", "RELATED,ESTABLISHED", "-j", "ACCEPT"},
		{"-A", killSwitchChain, "-j", "DROP"},
	}
	for _, r := range rules {
		if err := runIPT(r...); err != nil {
			return fmt.Errorf("添加 Kill Switch 规则失败: %w", err)
		}
	}
	// OUTPUT 跳转到专用链（已存在跳转则忽略）
	if err := runIPT("-I", "OUTPUT", "-j", killSwitchChain); err != nil {
		return fmt.Errorf("插入 OUTPUT 跳转失败: %w", err)
	}
	return nil
}

// 关闭断网保护：删 OUTPUT 跳转并清空专用链
func DisableKillSwitch() error {
	if !base.AdminHelperInstalled() {
		return nil
	}
	_ = runIPT("-D", "OUTPUT", "-j", killSwitchChain)
	_ = runIPT("-F", killSwitchChain)
	_ = runIPT("-X", killSwitchChain)
	return nil
}

func runIPT(args ...string) error {
	_, err := base.HelperExec("iptables", args, "")
	return err
}
