package tunnel

import (
	"fmt"
	"os/exec"
	"strings"

	"golang.org/x/sys/windows"
	"remlink-client/base"
	"remlink-client/session"
)

const nrptPrefix = "RemLink-SplitDNS-"

// 服务端 X-CSTP-Tunnel-All-DNS=true 时由 setDNS 全局接管，不走这里
func applySplitDNS(cSess *session.ConnSession) error {
	var servers []string
	for _, d := range cSess.DNS {
		if d != "" {
			servers = append(servers, fmt.Sprintf("'%s'", d))
		}
	}
	if len(servers) == 0 || len(cSess.SplitDNS) == 0 {
		return nil
	}
	clearSplitDNS()

	var lines []string
	for i, domain := range cSess.SplitDNS {
		domain = strings.TrimSpace(domain)
		if domain == "" {
			continue
		}
		ns := strings.TrimPrefix(domain, ".")
		lines = append(lines, fmt.Sprintf("Add-DnsClientNrptRule -Namespace '%s' -NameServers %s -DisplayName '%s%d' -ErrorAction SilentlyContinue",
			ns, strings.Join(servers, ","), nrptPrefix, i))
	}
	if len(lines) == 0 {
		return nil
	}
	script := strings.Join(lines, "; ")
	cmd := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-Command", script)
	cmd.SysProcAttr = &windows.SysProcAttr{CreationFlags: windows.CREATE_NO_WINDOW}
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("配置 Split-DNS 失败: %w %s", err, strings.TrimSpace(string(out)))
	}
	base.Info("已配置 Split-DNS 域名数:", len(lines))
	return nil
}

func clearSplitDNS() {
	script := fmt.Sprintf("Get-DnsClientNrptRule | Where-Object { $_.DisplayName -like '%s*' } | ForEach-Object { Remove-DnsClientNrptRule -Name $_.Name -Force -ErrorAction SilentlyContinue }", nrptPrefix)
	cmd := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-Command", script)
	cmd.SysProcAttr = &windows.SysProcAttr{CreationFlags: windows.CREATE_NO_WINDOW}
	if out, err := cmd.CombinedOutput(); err != nil {
		base.Warn("清理 Split-DNS 规则失败:", err, strings.TrimSpace(string(out)))
	}
}
