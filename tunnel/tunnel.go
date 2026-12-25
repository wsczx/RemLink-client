package tunnel

import (
	"bytes"
	"crypto/tls"
	"encoding/hex"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"

	"remlink-client/base"
	"remlink-client/session"
	"remlink-client/utils"
)

var (
	reqHeaders = make(map[string]string)
)

func redactHeaders(raw string) string {
	lines := strings.Split(raw, "\n")
	for i, line := range lines {
		if strings.HasPrefix(strings.ToLower(line), "set-cookie:") {
			if idx := strings.Index(line, "="); idx >= 0 {
				end := strings.Index(line[idx+1:], ";")
				if end < 0 {
					lines[i] = line[:idx+1] + "***"
				} else {
					lines[i] = line[:idx+1] + "***" + line[idx+1+end:]
				}
			}
		}
	}
	return strings.Join(lines, "\n")
}

func InitHeaders() {
	// 双栈能力声明（与 AnyConnect 一致）：服务端配置 Ipv6CIDR 时会分配 v6 地址，
	// 通过 X-CSTP-Address-IP6 / X-CSTP-DNS-IP6 / X-CSTP-Split-*-IP6 下发
	reqHeaders["X-CSTP-Address-Type"] = "IPv6,IPv4"
	reqHeaders["X-CSTP-Full-IPv6-Capability"] = "true"
	// Payload + 8 + 加密扩展位 + TCP或UDP头 + IP头 最好小于 1500，这里参考 AnyConnect 设置
	reqHeaders["X-CSTP-MTU"] = "1399"
	reqHeaders["X-CSTP-Base-MTU"] = "1399"
	// if base.Cfg.OS == "android" || base.Cfg.OS == "ios" {
	//    reqHeaders["X-CSTP-License"] = "mobile"
	// }
}

func initTunnel() error {
	// https://datatracker.ietf.org/doc/html/draft-mavrogiannopoulos-openconnect-03#section-2.1.3
	reqHeaders["Cookie"] = "webvpn=" + session.Sess.SessionToken // 无论什么服务端都需要通过 Cookie 发送 Session
	// 注意：服务端读取的是 X-CSTP-Local-Address-IP4（RemLink/anylink/ocserv 同名），
	// 旧值 X-CSTP-Local-VPNAddress-IP4 是错误拼写，服务端永远取不到
	reqHeaders["X-CSTP-Local-Address-IP4"] = base.LocalInterface.Ip4

	// Legacy Establishment of Secondary UDP Channel https://datatracker.ietf.org/doc/html/draft-mavrogiannopoulos-openconnect-02#section-2.1.5.1
	// worker-vpn.c WSPCONFIG(ws)->udp_port != 0 && req->master_secret_set != 0 否则 disabling UDP (DTLS) connection
	// 如果开启 dtls_psk（默认开启，见配置说明） 且 CipherSuite 包含 PSK-NEGOTIATE（仅限ocserv），worker-http.c 自动设置 req->master_secret_set = 1
	// 此时无需手动设置 Secret，会自动协商建立 dtls 链接，AnyConnect 客户端不支持
	var err error
	session.Sess.PreMasterSecret, err = utils.MakeMasterSecret()
	if err != nil {
		return err
	}
	reqHeaders["X-DTLS-Master-Secret"] = hex.EncodeToString(session.Sess.PreMasterSecret) // A hex encoded pre-master secret to be used in the legacy DTLS session negotiation

	// https://gitlab.com/openconnect/ocserv/-/blob/master/src/worker-http.c#L150
	// https://github.com/openconnect/openconnect/blob/master/gnutls-dtls.c#L75
	reqHeaders["X-DTLS12-CipherSuite"] = "ECDHE-ECDSA-AES256-GCM-SHA384:ECDHE-RSA-AES256-GCM-SHA384:ECDHE-ECDSA-AES128-GCM-SHA256:ECDHE-RSA-AES128-GCM-SHA256:AES128-GCM-SHA256"
	return nil
}

func SetupTunnel() error {
	if err := initTunnel(); err != nil {
		return err
	}

	// https://github.com/golang/go/commit/da6c168378b4c1deb2a731356f1f438e4723b8a7
	// https://github.com/golang/go/issues/17227#issuecomment-341855744
	req, err := http.NewRequest("CONNECT", session.Prof.Scheme+session.Prof.HostWithPort+"/CSCOSSLC/tunnel", nil)
	if err != nil {
		return err
	}
	utils.SetCommonHeader(req)
	for k, v := range reqHeaders {
		// req.Header.Set 会将首字母大写，其它小写
		req.Header[k] = []string{v}
	}

	// 发送 CONNECT 请求
	err = req.Write(session.Conn)
	if err != nil {
		session.Conn.Close()
		return err
	}
	var resp *http.Response
	// resp.Body closed when tlsChannel exit
	resp, err = http.ReadResponse(session.BufR, req)
	if err != nil {
		session.Conn.Close()
		return err
	}

	if resp.StatusCode != http.StatusOK {
		session.Conn.Close()
		return fmt.Errorf("tunnel negotiation failed %s", resp.Status)
	}
	// 协商成功，读取服务端返回的配置
	// https://datatracker.ietf.org/doc/html/draft-mavrogiannopoulos-openconnect-03#section-2.1.3

	// 提前判断是否调试模式，避免不必要的转换，http.ReadResponse.Header 将首字母大写，其余小写，即使服务端调试时正常
	if base.IsDebug() {
		headers := make([]byte, 0)
		buf := bytes.NewBuffer(headers)
		// http.ReadResponse: Keys in the map are canonicalized (see CanonicalHeaderKey).
		// https://ron-liu.medium.com/what-canonical-http-header-mean-in-golang-2e97f854316d
		_ = resp.Header.Write(buf)
		base.Debug(redactHeaders(buf.String()))
	}

	for _, ck := range resp.Cookies() {
		if ck.Name == "portal_session" && ck.Value != "" {
			if u, err := url.Parse(session.Prof.Scheme + session.Prof.HostWithPort); err == nil {
				session.PortalClient().Jar.SetCookies(u, []*http.Cookie{ck})
			}
			break
		}
	}

	cSess := session.Sess.NewConnSession(&resp.Header)
	// 用 SplitHostPort 而非 Split(":")：服务器经 IPv6 连入时地址形如 [2001:db8::1]:443
	if host, _, err := net.SplitHostPort(session.Conn.RemoteAddr().String()); err == nil {
		cSess.ServerAddress = host
	} else {
		cSess.ServerAddress = session.Conn.RemoteAddr().String()
	}
	cSess.Hostname = session.Prof.Host
	cSess.TLSCipherSuite = tls.CipherSuiteName(session.Conn.ConnectionState().CipherSuite)

	err = setupTun(cSess)
	if err != nil {
		session.Conn.Close()
		cSess.Close()
		return err
	}

	// 为了靠谱，不再异步设置，路由多的话可能要等等
	err = SetRoutes(cSess)
	if err != nil {
		session.Conn.Close()
		cSess.Close()
		return err
	}
	base.Info("tls channel negotiation succeeded")

	// 只有网卡和路由设置成功才会进行下一步
	// https://datatracker.ietf.org/doc/html/draft-mavrogiannopoulos-openconnect-03#section-2.1.4
	go tlsChannel(session.Conn, session.BufR, cSess, resp)

	if !base.Cfg.NoDTLS && cSess.DTLSPort != "" {
		// https://datatracker.ietf.org/doc/html/draft-mavrogiannopoulos-openconnect-03#section-2.1.5
		go dtlsChannel(cSess)
	}

	cSess.DPDTimer()
	cSess.ReadDeadTimer()

	return err
}
