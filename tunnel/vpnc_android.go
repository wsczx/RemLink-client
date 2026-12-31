//go:build android

package tunnel

import (
	"net"

	"remlink-client/base"
	"remlink-client/session"
)

func ConfigInterface(cSess *session.ConnSession) error { return nil }

func SetRoutes(cSess *session.ConnSession) error { return nil }

func ResetRoutes(cSess *session.ConnSession) {}

func DynamicAddIncludeRoutes(ips []string) {
	base.Debug("Android 不支持动态添加分流路由，需重建 VpnService")
}

func DynamicAddExcludeRoutes(ips []string) {
	base.Debug("Android 不支持动态排除分流路由，需重建 VpnService")
}

func GetLocalInterface() error {
	conn, err := net.Dial("udp", "8.8.8.8:80")
	if err != nil {
		return err
	}
	defer conn.Close()
	if addr, ok := conn.LocalAddr().(*net.UDPAddr); ok && addr.IP != nil {
		if ip := addr.IP.To4(); ip != nil {
			base.SetLocalInterface("vpn", ip.String(), "", "")
		}
	}
	return nil
}
