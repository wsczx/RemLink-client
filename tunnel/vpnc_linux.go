//go:build linux && !android

package tunnel

import (
	"errors"
	"fmt"
	"net"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/vishvananda/netlink"
	"remlink-client/base"
	"remlink-client/session"
	"remlink-client/utils"
)

var (
	localInterface netlink.Link
	iface          netlink.Link

	// 本地 v6 上行（用于 v6 排除路由和 v6 服务器直连路由）
	// 必须在给 tun 添加 v6 默认路由之前探测，否则 RouteGet 会命中隧道自身
	localGateway6      net.IP
	localGateway6Index int
	hasLocalGateway6   bool

	linkNameCache sync.Map
	resolvMu      sync.Mutex
	resolvBackup  string
	resolvActive  bool
)

func familyFlag(ip net.IP) string {
	if ip.To4() != nil {
		return "-4"
	}
	return "-6"
}

func linkNameByIndex(index int) (string, error) {
	if v, ok := linkNameCache.Load(index); ok {
		return v.(string), nil
	}
	l, err := netlink.LinkByIndex(index)
	if err != nil {
		return "", err
	}
	name := l.Attrs().Name
	linkNameCache.Store(index, name)
	return name, nil
}

func routeArgs(verb string, route *netlink.Route) []string {
	var args []string
	if route.Dst != nil {
		args = append(args, familyFlag(route.Dst.IP))
	} else if route.Gw != nil {
		args = append(args, familyFlag(route.Gw))
	}
	args = append(args, "route", verb)
	if route.Dst == nil {
		args = append(args, "default")
	} else {
		args = append(args, route.Dst.String())
	}
	if route.Gw != nil {
		args = append(args, "via", route.Gw.String())
	}
	if route.LinkIndex > 0 {
		if name, err := linkNameByIndex(route.LinkIndex); err == nil {
			args = append(args, "dev", name)
		}
	}
	if route.Priority > 0 {
		args = append(args, "metric", strconv.Itoa(route.Priority))
	}
	return args
}

func routeAdd(route *netlink.Route) error {
	_, err := base.HelperExec("ip", routeArgs("add", route), "")
	if err != nil && strings.Contains(strings.ToLower(err.Error()), "file exists") {
		return nil
	}
	return err
}

func routeDel(route *netlink.Route) error {
	_, err := base.HelperExec("ip", routeArgs("del", route), "")
	return err
}

func ConfigInterface(cSess *session.ConnSession) error {
	var err error
	iface, err = netlink.LinkByName(cSess.TunName)
	if err != nil {
		return err
	}
	// ip address
	_, _ = base.HelperExec("ip", []string{"link", "set", "dev", iface.Attrs().Name, "up"}, "")
	_, _ = base.HelperExec("ip", []string{"link", "set", "dev", iface.Attrs().Name, "multicast", "off"}, "")

	addr, err := netlink.ParseAddr(utils.IPMask2CIDR(cSess.VPNAddress, cSess.VPNMask))
	if err != nil {
		return err
	}
	if _, err := base.HelperExec("ip", []string{"-4", "addr", "add", addr.String(), "dev", iface.Attrs().Name}, ""); err != nil {
		if !strings.Contains(strings.ToLower(err.Error()), "file exists") {
			return err
		}
	}

	// IPv6 双栈：服务端分配了 v6 地址（/128 点对点）
	if cSess.VPNAddress6 != "" {
		// 新接口的 disable_ipv6 继承自 conf/default，部分系统默认禁用，须显式解除
		_ = base.HelperEnableIPv6(iface.Attrs().Name)
		if addr6, e := netlink.ParseAddr(cSess.VPNAddress6 + "/128"); e == nil {
			if _, e = base.HelperExec("ip", []string{"-6", "addr", "add", addr6.String(), "dev", iface.Attrs().Name}, ""); e != nil {
				base.Error("add ipv6 address failed:", e)
			}
		}
	}
	return nil
}

func SetRoutes(cSess *session.ConnSession) error {
	if iface == nil || localInterface == nil {
		return errors.New("本地接口未初始化")
	}
	ifaceIndex := iface.Attrs().Index
	localInterfaceIndex := localInterface.Attrs().Index
	gateway := net.ParseIP(base.LocalInterface().Gateway)

	// 探测本地 v6 上行（必须先于任何 v6 路由变更，否则 RouteGet 命中隧道）
	if cSess.VPNAddress6 != "" {
		probeGateway6()
	} else {
		hasLocalGateway6 = false
	}

	// 服务器直连路由：按地址族走对应的本地上行网关
	serverIP := net.ParseIP(cSess.ServerAddress)
	if serverIP != nil && serverIP.To4() == nil {
		if hasLocalGateway6 {
			dst6, _ := netlink.ParseIPNet(cSess.ServerAddress + "/128")
			err := routeAdd(&netlink.Route{LinkIndex: localGateway6Index, Dst: dst6, Gw: localGateway6})
			if err != nil {
				return routingError(dst6, err)
			}
		}
	} else {
		dst, _ := netlink.ParseIPNet(cSess.ServerAddress + "/32")
		route := netlink.Route{LinkIndex: localInterfaceIndex, Dst: dst, Gw: gateway}
		err := routeAdd(&route)
		if err != nil {
			return routingError(dst, err)
		}
	}

	// 全局模式 = v4/v6 均未下发包含路由
	globalMode := len(cSess.SplitInclude) == 0 && len(cSess.SplitInclude6) == 0

	var dst *net.IPNet
	var route netlink.Route
	var err error

	// 如果包含路由为空必为全局路由，如果使用包含域名，则包含路由必须填写一个，如 dns 地址
	if len(cSess.SplitInclude) == 0 {
		cSess.SplitInclude = append(cSess.SplitInclude, "0.0.0.0/0.0.0.0")

		// 全局模式，重置默认路由优先级，如 OpenWrt 默认优先级为 0
		zero, _ := netlink.ParseIPNet("0.0.0.0/0")
		delAllRoute(&netlink.Route{LinkIndex: localInterfaceIndex, Dst: zero})
		_ = routeAdd(&netlink.Route{LinkIndex: localInterfaceIndex, Dst: zero, Gw: gateway, Priority: 10})
	}

	// 如果使用域名包含，原则上不支持在顶级域名匹配中排除某个具体域名的 IP
	for _, ipMask := range cSess.SplitInclude {
		dst, _ = netlink.ParseIPNet(utils.IPMaskToCIDR(ipMask))
		route = netlink.Route{LinkIndex: ifaceIndex, Dst: dst, Priority: 6}
		err = routeAdd(&route)
		if err != nil {
			return routingError(dst, err)
		}
	}

	// 支持在 SplitInclude 网段中排除某个路由
	if len(cSess.SplitExclude) > 0 {
		for _, ipMask := range cSess.SplitExclude {
			dst, _ = netlink.ParseIPNet(utils.IPMaskToCIDR(ipMask))
			route = netlink.Route{LinkIndex: localInterfaceIndex, Dst: dst, Gw: gateway, Priority: 5}
			err = routeAdd(&route)
			if err != nil {
				return routingError(dst, err)
			}
		}
	}

	// IPv6 路由（服务端 -IP6 头，CIDR 格式）
	if cSess.VPNAddress6 != "" {
		include6 := cSess.SplitInclude6
		if len(include6) == 0 && globalMode {
			include6 = []string{"::/0"}
		}
		for _, cidr := range include6 {
			dst6, e := netlink.ParseIPNet(cidr)
			if e != nil {
				continue
			}
			e = routeAdd(&netlink.Route{LinkIndex: ifaceIndex, Dst: dst6, Priority: 6})
			if e != nil {
				base.Error("add ipv6 include route failed:", dst6.String(), e)
			}
		}
		// v6 排除路由回本地上行；无 v6 上行时跳过（不阻断连接）
		if len(cSess.SplitExclude6) > 0 {
			if hasLocalGateway6 {
				for _, cidr := range cSess.SplitExclude6 {
					dst6, e := netlink.ParseIPNet(cidr)
					if e != nil {
						continue
					}
					_ = routeAdd(&netlink.Route{LinkIndex: localGateway6Index, Dst: dst6, Gw: localGateway6, Priority: 5})
				}
			} else {
				base.Info("no local ipv6 uplink, skip ipv6 exclude routes")
			}
		}
	}

	if len(cSess.DNS) > 0 || len(cSess.DNS6) > 0 {
		if len(cSess.SplitDNS) > 0 && !cSess.TunnelAllDNS {
			setSplitDNS(cSess)
		} else {
			setDNS(cSess)
		}
	}

	return nil
}

var splitDNSByResolved atomic.Bool

// 通过 systemd-resolved 仅对 SplitDNS 域名走隧道 DNS，其余域名沿用本地解析
func setSplitDNS(cSess *session.ConnSession) {
	splitDNSByResolved.Store(false)
	if _, err := exec.LookPath("resolvectl"); err != nil {
		base.Warn("systemd-resolved 不可用，Split-DNS 退回全局 DNS 接管")
		setDNS(cSess)
		return
	}
	allDNS := append(append([]string{}, cSess.DNS...), cSess.DNS6...)
	domains := make([]string, 0, len(cSess.SplitDNS))
	for _, d := range cSess.SplitDNS {
		d = strings.TrimPrefix(strings.TrimSpace(d), ".")
		if d != "" {
			domains = append(domains, d)
		}
	}
	if len(domains) == 0 {
		setDNS(cSess)
		return
	}
	args := append([]string{"dns", cSess.TunName}, allDNS...)
	if _, err := base.HelperExec("resolvectl", args, ""); err != nil {
		base.Warn("resolvectl dns 失败，退回全局 DNS:", err)
		setDNS(cSess)
		return
	}
	domArgs := append([]string{"domain", cSess.TunName}, domains...)
	if _, err := base.HelperExec("resolvectl", domArgs, ""); err != nil {
		base.Warn("resolvectl domain 失败，退回全局 DNS:", err)
		_, _ = base.HelperExec("resolvectl", []string{"revert", cSess.TunName}, "")
		setDNS(cSess)
		return
	}
	_, _ = base.HelperExec("resolvectl", []string{"default-route", cSess.TunName, "false"}, "")
	splitDNSByResolved.Store(true)
}

// probeGateway6 通过路由查询探测本地 v6 上行网关（best-effort，无 v6 网络时静默失败）
func probeGateway6() {
	hasLocalGateway6 = false
	routes, err := netlink.RouteGet(net.ParseIP("2400:3200::1"))
	if err != nil || len(routes) == 0 {
		return
	}
	r := routes[0]
	if r.Gw == nil {
		return
	}
	localGateway6 = r.Gw
	localGateway6Index = r.LinkIndex
	hasLocalGateway6 = true
}

func ResetRoutes(cSess *session.ConnSession) {
	// routes
	localInterfaceIndex := localInterface.Attrs().Index

	if slices.Contains(cSess.SplitInclude, "0.0.0.0/0.0.0.0") {
		// 重置默认路由优先级
		zero, _ := netlink.ParseIPNet("0.0.0.0/0")
		gateway := net.ParseIP(base.LocalInterface().Gateway)
		_ = routeDel(&netlink.Route{LinkIndex: localInterfaceIndex, Dst: zero})
		_ = routeAdd(&netlink.Route{LinkIndex: localInterfaceIndex, Dst: zero, Gw: gateway})
	}

	// 服务器直连路由（按地址族）
	serverIP := net.ParseIP(cSess.ServerAddress)
	if serverIP != nil && serverIP.To4() == nil {
		if hasLocalGateway6 {
			dst6, _ := netlink.ParseIPNet(cSess.ServerAddress + "/128")
			_ = routeDel(&netlink.Route{LinkIndex: localGateway6Index, Dst: dst6})
		}
	} else {
		dst4, _ := netlink.ParseIPNet(cSess.ServerAddress + "/32")
		_ = routeDel(&netlink.Route{LinkIndex: localInterfaceIndex, Dst: dst4})
	}

	var dst *net.IPNet
	if len(cSess.SplitExclude) > 0 {
		for _, ipMask := range cSess.SplitExclude {
			dst, _ = netlink.ParseIPNet(utils.IPMaskToCIDR(ipMask))
			_ = routeDel(&netlink.Route{LinkIndex: localInterfaceIndex, Dst: dst})
		}
	}

	// v6 排除路由（v6 包含路由挂在 tun 上，随设备销毁自动消失）
	if len(cSess.SplitExclude6) > 0 && hasLocalGateway6 {
		for _, cidr := range cSess.SplitExclude6 {
			dst6, e := netlink.ParseIPNet(cidr)
			if e != nil {
				continue
			}
			_ = routeDel(&netlink.Route{LinkIndex: localGateway6Index, Dst: dst6})
		}
	}

	if len(cSess.DynamicSplitExcludeDomains) > 0 {
		cSess.DynamicSplitExcludeResolved.Range(func(_, value any) bool {
			ips := value.([]string)
			for _, ip := range ips {
				dst, _ = netlink.ParseIPNet(ip + "/32")
				_ = routeDel(&netlink.Route{LinkIndex: localInterfaceIndex, Dst: dst})
			}

			return true
		})
	}

	if splitDNSByResolved.Swap(false) {
		_, _ = base.HelperExec("resolvectl", []string{"revert", cSess.TunName}, "")
	} else if len(cSess.DNS) > 0 || len(cSess.DNS6) > 0 {
		restoreDNS(cSess)
	}
}

func DynamicAddIncludeRoutes(ips []string) {
	ifaceIndex := iface.Attrs().Index

	for _, ip := range ips {
		dst, _ := netlink.ParseIPNet(ip + "/32")
		route := netlink.Route{LinkIndex: ifaceIndex, Dst: dst, Priority: 6}
		_ = routeAdd(&route)
	}
}

func DynamicAddExcludeRoutes(ips []string) {
	localInterfaceIndex := localInterface.Attrs().Index
	gateway := net.ParseIP(base.LocalInterface().Gateway)

	for _, ip := range ips {
		dst, _ := netlink.ParseIPNet(ip + "/32")
		route := netlink.Route{LinkIndex: localInterfaceIndex, Dst: dst, Gw: gateway, Priority: 5}
		_ = routeAdd(&route)
	}
}

func GetLocalInterface() error {
	routes, err := netlink.RouteGet(net.ParseIP("8.8.8.8"))
	if err != nil {
		return err
	}
	if len(routes) == 0 || routes[0].Gw == nil {
		return errors.New("未找到本地默认网关")
	}
	route := routes[0]
	localInterface, err = netlink.LinkByIndex(route.LinkIndex)
	if err != nil {
		return err
	}
	base.SetLocalInterface(localInterface.Attrs().Name, route.Src.String(), localInterface.Attrs().HardwareAddr.String(), route.Gw.String())

	base.Info("GetLocalInterface:", fmt.Sprintf("%+v", base.LocalInterface()))
	return nil
}

func delAllRoute(route *netlink.Route) {
	for range 64 {
		if err := routeDel(route); err != nil {
			return
		}
	}
}

func routingError(dst *net.IPNet, err error) error {
	return fmt.Errorf("routing error: %s %s", dst.String(), err)
}

func setDNS(cSess *session.ConnSession) {
	splitDNSByResolved.Store(false)
	// dns（v4 + v6，resolv.conf 的 nameserver 原生支持 v6 地址）
	allDNS := append(append([]string{}, cSess.DNS...), cSess.DNS6...)
	if len(allDNS) == 0 {
		return
	}
	// 使用动态域名路由时 DNS 一定走 VPN 才能进行流量分析
	if len(cSess.DynamicSplitIncludeDomains) > 0 {
		DynamicAddIncludeRoutes(cSess.DNS)
	}
	resolvMu.Lock()
	if resolvBackup == "" {
		backup, err := base.HelperReadResolvConf()
		if err != nil {
			resolvMu.Unlock()
			base.Error("读取 /etc/resolv.conf 失败: ", err)
			return
		}
		resolvBackup = backup
	}
	resolvActive = true
	resolvMu.Unlock()

	var dnsString strings.Builder
	for _, dns := range allDNS {
		dnsString.WriteString(fmt.Sprintf("nameserver %s\n", dns))
	}
	// 部分云服务器会在设置路由时重写 /etc/resolv.conf，延迟两秒再设置
	go func() {
		select {
		case <-time.After(2 * time.Second):
		case <-cSess.CloseChan:
			return
		}
		select {
		case <-cSess.CloseChan:
			return
		default:
		}
		resolvMu.Lock()
		defer resolvMu.Unlock()
		if !resolvActive {
			return
		}
		if err := base.HelperWriteResolvConf(dnsString.String()); err != nil {
			base.Error("set DNS failed: ", err)
		}
	}()
}

func restoreDNS(cSess *session.ConnSession) {
	resolvMu.Lock()
	backup := resolvBackup
	resolvBackup = ""
	resolvActive = false
	resolvMu.Unlock()
	if backup == "" {
		return
	}
	if err := base.HelperWriteResolvConf(backup); err != nil {
		base.Error("恢复 DNS 失败: ", err)
	}
}
