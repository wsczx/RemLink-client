package app

import (
	"errors"
	"fmt"
	"net"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"remlink-client/base"
	"remlink-client/runner"
	"remlink-client/tunnel"
)

func (s *ClientService) LocalInfo() map[string]any { return runner.LocalInfo() }

func (s *ClientService) FlushDNS() error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("ipconfig", "/flushdns")
	case "darwin":
		cmd = exec.Command("dscacheutil", "-flushcache")
	default:
		cmd = exec.Command("resolvectl", "flush-caches")
		if _, err := exec.LookPath("resolvectl"); err != nil {
			return errors.New("当前系统不支持自动刷新 DNS 缓存，请手动执行 resolvectl flush-caches")
		}
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("刷新 DNS 缓存失败: %w (%s)", err, strings.TrimSpace(string(out)))
	}
	return nil
}

func (s *ClientService) RepairTun() error {
	if runtime.GOOS != "windows" {
		return errors.New("虚拟网卡修复仅支持 Windows")
	}
	if s.conn.isConnected() {
		return errors.New("请先断开连接再修复虚拟网卡")
	}
	tunnel.HealWintun()
	return nil
}

func (s *ClientService) MeasureLatency(targets []string) map[string]int {
	out := make(map[string]int, len(targets))
	for _, t := range targets {
		addr := strings.TrimSpace(t)
		if addr == "" {
			continue
		}
		addr = strings.TrimPrefix(addr, "https://")
		addr = strings.TrimPrefix(addr, "http://")
		if i := strings.IndexByte(addr, '/'); i >= 0 {
			addr = addr[:i]
		}
		if !strings.Contains(addr, ":") {
			addr = net.JoinHostPort(addr, "443")
		}
		start := time.Now()
		conn, err := net.DialTimeout("tcp", addr, 2*time.Second)
		if err != nil {
			out[t] = -1
			continue
		}
		_ = conn.Close()
		out[t] = int(time.Since(start).Milliseconds())
	}
	return out
}

func (s *ClientService) ExportDiagnostics() (string, error) {
	var b strings.Builder
	b.WriteString("=== RemLink 客户端诊断报告 ===\n")
	fmt.Fprintf(&b, "生成时间: %s\n\n", time.Now().Format("2006-01-02 15:04:05"))
	info := runner.LocalInfo()
	b.WriteString("[本机信息]\n")
	for _, k := range []string{"os", "arch", "os_name", "hostname", "version", "local_ip", "gateway"} {
		if v, ok := info[k]; ok {
			b.WriteString(fmt.Sprintf("%s: %v\n", k, v))
		}
	}
	b.WriteString("\n[隧道诊断]\n")
	if diag, err := s.conn.runDiagnostics(); err == nil {
		for k, v := range diag {
			b.WriteString(fmt.Sprintf("%s: %v\n", k, v))
		}
	} else {
		fmt.Fprintf(&b, "未建立隧道: %s\n", err.Error())
	}
	b.WriteString("\n[最近日志]\n")
	b.WriteString(base.LogTail(120))
	return b.String(), nil
}
