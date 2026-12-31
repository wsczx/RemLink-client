package runner

import (
	"encoding/json"
	"net"
	"runtime"
	"strings"
	"time"

	"remlink-client/base"
	"remlink-client/platform"
	"remlink-client/session"

	sysinfo "github.com/elastic/go-sysinfo"
	"github.com/jackpal/gateway"
)

type ifaceInfo struct {
	Name string   `json:"name"`
	MAC  string   `json:"mac"`
	IPs  []string `json:"ips"`
}

func LocalInfo() map[string]any {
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
	if runtime.GOOS == "android" {
		_, ver := platform.DeviceInfo()
		osName := "Android"
		if ver != "" {
			osName += " " + ver
		}
		if model := platform.DeviceModel(); model != "" {
			osName += " · " + model
			if res["hostname"] == "" {
				res["hostname"] = model
			}
		}
		res["os_name"] = osName
		res["package"] = platform.AppPackage()
		res["signature"] = platform.AppSignature()
		applyNetInfo(res, platform.NetInfo())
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

// Android 桥返回的网络信息覆盖桌面采集路径；桌面路径在该平台被 SELinux 禁掉
func applyNetInfo(res map[string]any, netInfo string) {
	if netInfo == "" {
		return
	}
	var m struct {
		LocalIP    string      `json:"local_ip"`
		Gateway    string      `json:"gateway"`
		Interfaces []ifaceInfo `json:"interfaces"`
	}
	if err := json.Unmarshal([]byte(netInfo), &m); err != nil {
		return
	}
	if m.LocalIP != "" {
		res["local_ip"] = m.LocalIP
	}
	if m.Gateway != "" {
		res["gateway"] = m.Gateway
	}
	if len(m.Interfaces) > 0 {
		res["interfaces"] = m.Interfaces
	}
}

func dialAddr(raw string) (string, bool) {
	addr := strings.TrimPrefix(strings.TrimSpace(raw), "https://")
	addr = strings.TrimPrefix(addr, "http://")
	if i := strings.IndexByte(addr, '/'); i >= 0 {
		addr = addr[:i]
	}
	if addr == "" {
		return "", false
	}
	if _, _, err := net.SplitHostPort(addr); err != nil {
		addr = net.JoinHostPort(addr, "443")
	}
	return addr, true
}

func probeTCP(addr string) (bool, int) {
	start := time.Now()
	c, err := net.DialTimeout("tcp", addr, 2*time.Second)
	if err != nil {
		return false, 0
	}
	_ = c.Close()
	return true, int(time.Since(start).Milliseconds())
}

func (r *SessionRunner) RunDiagnostics(lastServer string) (map[string]any, error) {
	res := map[string]any{}
	cSess := r.sess.CSess()
	if cSess == nil {
		res["tunnel"] = false
		local := LocalInfo()
		if gw, ok := local["gateway"]; ok {
			res["local_gateway"] = gw
		}
		if addr, ok := dialAddr(lastServer); ok {
			res["gw_addr"] = addr
			okPing, ms := probeTCP(addr)
			res["gw_ping"] = okPing
			res["gw_latency_ms"] = ms
		} else {
			res["gw_ping"] = false
		}
		res["dns"] = dnsReachable()
		return res, nil
	}

	res["tunnel"] = true
	addr, ok := dialAddr(session.HostWithPort())
	if !ok {
		addr, ok = dialAddr(cSess.ServerAddress)
	}
	if ok {
		res["gw_addr"] = addr
		okPing, ms := probeTCP(addr)
		res["gw_ping"] = okPing
		res["gw_latency_ms"] = ms
	} else {
		res["gw_ping"] = false
	}
	res["vpn_addr"] = cSess.VPNAddress
	if cSess.VPNAddress6 != "" {
		res["vpn_addr6"] = cSess.VPNAddress6
	}
	res["mtu"] = cSess.MTU
	if len(cSess.DNS) > 0 {
		res["dns_server"] = cSess.DNS[0]
	}
	res["dns"] = dnsReachable()
	res["routes_include"] = len(cSess.SplitInclude) + len(cSess.SplitInclude6)
	res["routes_exclude"] = len(cSess.SplitExclude) + len(cSess.SplitExclude6)
	return res, nil
}

func dnsReachable() bool {
	_, err := net.LookupHost("www.baidu.com")
	return err == nil
}
