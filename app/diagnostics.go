package app

import (
	"net"
	"strings"
	"time"

	"remlink-client/session"
)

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
	cSess := session.Sess.CSess
	if cSess == nil {
		res["tunnel"] = false
		local := localInfo()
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
	addr, ok := dialAddr(session.Prof.HostWithPort)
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
