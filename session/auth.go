package session

import (
	"bufio"
	"bytes"
	"crypto/tls"
	"crypto/x509"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"runtime"
	"strings"
	"text/template"
	"time"

	"remlink-client/base"
	"remlink-client/platform"
	"remlink-client/utils"

	"github.com/elastic/go-sysinfo"
)

var (
	prof       = &profile{}
	Conn       *tls.Conn
	BufR       *bufio.Reader
	reqHeaders = make(map[string]string)
)

// 模板变量字段必须导出，虽然全局，但每次连接都被重置
type profile struct {
	Host string `json:"host"`

	HostWithPort string
	Scheme       string

	MacAddress string

	DeviceType      string
	PlatformVersion string
	UniqueIdGlobal  string

	SsoV2Login string
	SsoToken   string
}

// 连接前写入网关地址
func SetServer(host, hostWithPort string) {
	prof.Host = host
	prof.HostWithPort = hostWithPort
	prof.Scheme = "https://"
}

func SetSsoToken(token string) { prof.SsoToken = token }
func DeviceID() string         { return base.DeviceID() }
func Host() string             { return prof.Host }
func HostWithPort() string     { return prof.HostWithPort }
func Scheme() string           { return prof.Scheme }
func BaseURL() string          { return prof.Scheme + prof.HostWithPort }
func SsoV2Login() string       { return prof.SsoV2Login }
func SsoToken() string         { return prof.SsoToken }

const (
	tplInit = iota
	tplAuthReply
)

func InitProfile() {
	reqHeaders["X-Transcend-Version"] = "1"
	reqHeaders["X-Aggregate-Auth"] = "1"

	prof.Scheme = "https://"

	prof.UniqueIdGlobal = base.DeviceID()

	if runtime.GOOS == "android" {
		prof.DeviceType, prof.PlatformVersion = platform.DeviceInfo()
		return
	}
	host, err := sysinfo.Host()
	if err != nil || host == nil {
		prof.DeviceType = runtime.GOOS
		prof.PlatformVersion = runtime.GOARCH
		return
	}
	info := host.Info()
	os := info.OS
	prof.DeviceType = os.Name
	if runtime.GOOS == "windows" {
		prof.PlatformVersion = os.Build
	} else {
		prof.PlatformVersion = strings.Split(os.Version, " ")[0]
	}
}

// 建立（或重建）与网关的 TLS 连接
// 自动重连时单独调用：复用已有 session-token 直接重建隧道，无需重新认证
// 使用 "tcp" 而非 "tcp4"：支持 IPv6-only / 双栈网络接入
func Dial() error {
	config := tls.Config{
		InsecureSkipVerify: true,
		VerifyPeerCertificate: func(rawCerts [][]byte, _ [][]*x509.Certificate) error {
			if base.VerifyPeerCert != nil {
				return base.VerifyPeerCert(prof.HostWithPort, rawCerts)
			}
			return nil
		},
	}
	if base.ClientCert != nil {
		if cert := base.ClientCert(); cert != nil {
			config.Certificates = []tls.Certificate{*cert}
			base.Info("TLS 客户端证书已加载: " + certSubject(cert))
		} else {
			base.Info("未加载客户端证书（当前无已导入证书）")
		}
	}
	if Conn != nil {
		_ = Conn.Close()
	}
	var err error
	Conn, err = tls.DialWithDialer(&net.Dialer{Timeout: 6 * time.Second}, "tcp", prof.HostWithPort, &config)
	if err != nil {
		return err
	}
	BufR = bufio.NewReader(Conn)
	return nil
}

func certSubject(cert *tls.Certificate) string {
	if cert == nil || cert.Leaf == nil {
		return "已导入证书"
	}
	sub := cert.Leaf.Subject
	return fmt.Sprintf("CN=%s OU=%v", sub.CommonName, sub.OrganizationalUnit)
}

// 发起 init 协商并读取服务端 WebAuth 入口
func InitAuth() (*DTD, error) {
	// Android 启动时 InitProfile 先于 Java 侧 attach，机型当时拿不到，认证时刷新
	if runtime.GOOS == "android" {
		prof.DeviceType, prof.PlatformVersion = platform.DeviceInfo()
	}
	if err := Dial(); err != nil {
		return nil, err
	}
	dtd := new(DTD)
	prof.MacAddress = base.LocalInterface().Mac
	if err := postTemplate(tplInit, dtd); err != nil {
		return nil, err
	}
	prof.SsoV2Login = dtd.Auth.SsoV2Login
	return dtd, nil
}

// 提交 SSO 令牌完成认证，换取 session-token 与 profile 清单
func SSOAuth() (ProfileManifest, error) {
	dtd := new(DTD)
	err := postTemplate(tplAuthReply, dtd)
	if err != nil {
		return ProfileManifest{}, err
	}
	if dtd.Type == "auth-request" {
		if dtd.Auth.Error.Value != "" {
			return ProfileManifest{}, errors.New(dtd.Auth.Error.Value)
		}
		return ProfileManifest{}, errors.New(dtd.Auth.Message)
	}
	Sess.SetSessionToken(dtd.SessionToken)
	base.Debug("SSOAuth 完成，已获取 SessionToken")
	m := dtd.Config.Profile
	m.Host = BaseURL()
	return m, nil
}

// 渲染模板并发送请求
func postTemplate(typ int, dtd *DTD) error {
	tplBuffer := new(bytes.Buffer)
	if typ == tplInit {
		t, _ := template.New("init").Parse(templateInit)
		_ = t.Execute(tplBuffer, prof)
	} else {
		t, _ := template.New("auth_reply").Parse(templateAuthReply)
		_ = t.Execute(tplBuffer, prof)
	}
	if base.IsDebug() {
		post := tplBuffer.String()
		if typ == tplAuthReply {
			post = utils.RemoveBetween(post, "<auth>", "</auth>")
		}
		base.Debug(post)
	}
	url := fmt.Sprintf("%s%s/", prof.Scheme, prof.HostWithPort)
	req, _ := http.NewRequest("POST", url, tplBuffer)

	utils.SetCommonHeader(req)
	for k, v := range reqHeaders {
		req.Header[k] = []string{v}
	}

	err := req.Write(Conn)
	if err != nil {
		Conn.Close()
		return err
	}

	var resp *http.Response
	resp, err = http.ReadResponse(BufR, req)
	if err != nil {
		Conn.Close()
		return err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		Conn.Close()
		return err
	}
	if base.IsDebug() {
		base.Debug(utils.RemoveBetween(string(body), "<session-token>", "</session-token>"))
	}

	if resp.StatusCode == http.StatusOK {
		return xml.Unmarshal(body, dtd)
	}
	Conn.Close()
	detail := strings.TrimSpace(string(body))
	if len(detail) > 200 {
		detail = detail[:200]
	}
	if detail != "" {
		return fmt.Errorf("auth error %s: %s", resp.Status, detail)
	}
	return fmt.Errorf("auth error %s", resp.Status)
}

var templateInit = `<?xml version="1.0" encoding="UTF-8"?>
<config-auth client="vpn" type="init" aggregate-auth-version="2">
    <device-id device-type="{{.DeviceType}}" platform-version="{{.PlatformVersion}}" unique-id-global="{{.UniqueIdGlobal}}"></device-id>
</config-auth>`

var templateAuthReply = `<?xml version="1.0" encoding="UTF-8"?>
<config-auth client="vpn" type="auth-reply" aggregate-auth-version="2">
    <device-id device-type="{{.DeviceType}}" platform-version="{{.PlatformVersion}}" unique-id-global="{{.UniqueIdGlobal}}"></device-id>
    <mac-address-list>
        <mac-address public-interface="true">{{.MacAddress}}</mac-address>
    </mac-address-list>
    <auth>
        <sso-token>{{.SsoToken}}</sso-token>
    </auth>
</config-auth>`
