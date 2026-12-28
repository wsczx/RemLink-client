//go:build linux

package app

import (
	"fmt"
	"net"

	"remlink-client/base"
	"remlink-client/session"
)

// Linux 断网保护：用 iptables 在 OUTPUT 链前置一个专用链，
// 仅放行回环 / 隧道接口 / 到网关的 VPN 与本地 DNS 流量，其余明文出网 DROP
const killSwitchChain = "REMLINK_KS"

// 启用断网保护。server 为 VPN 服务端 host，port 为其监听端口
func EnableKillSwitch(server string, port int) error {
	_ = runIPT("-N", killSwitchChain)
	_ = runIPT("-F", killSwitchChain)

	tunName := ""
	if cSess := session.Sess.CSess(); cSess != nil {
		tunName = cSess.TunName
	}
	if tunName == "" {
		return fmt.Errorf("无法确定隧道接口名，未启用断网保护")
	}
	rules := [][]string{
		{"-A", killSwitchChain, "-o", "lo", "-j", "ACCEPT"},
		{"-A", killSwitchChain, "-o", tunName, "-j", "ACCEPT"},
		{"-A", killSwitchChain, "-p", "tcp", "-d", server, "--dport", fmt.Sprintf("%d", port), "-j", "ACCEPT"},
		// DTLS 端口由服务端下发，可能与 TLS 不同，放行到网关的全部 UDP
		{"-A", killSwitchChain, "-p", "udp", "-d", server, "-j", "ACCEPT"},
	}
	if gw := net.ParseIP(base.LocalInterface().Gateway); gw != nil {
		for _, proto := range []string{"udp", "tcp"} {
			rules = append(rules, []string{"-A", killSwitchChain, "-p", proto, "-d", gw.String(), "--dport", "53", "-j", "ACCEPT"})
		}
	}
	rules = append(rules,
		[]string{"-A", killSwitchChain, "-m", "state", "--state", "RELATED,ESTABLISHED", "-j", "ACCEPT"},
		[]string{"-A", killSwitchChain, "-j", "DROP"},
	)
	for _, r := range rules {
		if err := runIPT(r...); err != nil {
			return fmt.Errorf("添加 Kill Switch 规则失败: %w", err)
		}
	}
	_ = runIPT("-D", "OUTPUT", "-j", killSwitchChain)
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
