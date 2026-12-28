package app

import (
	"errors"
	"fmt"
	"net"
	"os/exec"
	"runtime"
	"strings"
	"time"

	sysinfo "github.com/elastic/go-sysinfo"
	"github.com/jackpal/gateway"
	"remlink-client/base"
	"remlink-client/session"
	"remlink-client/tunnel"
)

type ifaceInfo struct {
	Name string   `json:"name"`
	MAC  string   `json:"mac"`
	IPs  []string `json:"ips"`
}

func localInfo() map[string]any {
	res := map[string]any{
		"os":        runtime.GOOS,
		"arch":      runtime.GOARCH,
		"version":   base.Version(),
		"device_id": session.DeviceID(),
		"hostname":  "",
		"os_name":   "",
	}
	if h, err := sysinfo.Host(); err == nil {
		info := h.Info()
		res["hostname"] = info.Hostname
		if info.OS != nil {
			parts := []string{info.OS.Name}
			if info.OS.Version != "" {
				parts = append(parts, info.OS.Version)
			}
			res["os_name"] = strings.Join(parts, " ")
		}
	}
	if gw, err := gateway.DiscoverGateway(); err == nil {
		res["gateway"] = gw.String()
	}
	if ip, err := gateway.DiscoverInterface(); err == nil {
		res["local_ip"] = ip.String()
	}
	if ifaces, err := net.Interfaces(); err == nil {
		list := make([]ifaceInfo, 0, len(ifaces))
		for _, iface := range ifaces {
			if iface.Flags&net.FlagUp == 0 {
				continue
			}
			addrs, err := iface.Addrs()
			if err != nil || len(addrs) == 0 {
				continue
			}
			ips := make([]string, 0, len(addrs))
			for _, a := range addrs {
				if ipnet, ok := a.(*net.IPNet); ok {
					ips = append(ips, ipnet.IP.String())
				}
			}
			list = append(list, ifaceInfo{Name: iface.Name, MAC: iface.HardwareAddr.String(), IPs: ips})
		}
		res["interfaces"] = list
	}
	return res
}

func (s *ClientService) LocalInfo() map[string]any { return localInfo() }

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
	info := localInfo()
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
