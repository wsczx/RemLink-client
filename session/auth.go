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
	"remlink-client/utils"

	"github.com/elastic/go-sysinfo"
)

var (
	Prof       = &Profile{Initialized: false}
	Conn       *tls.Conn
	BufR       *bufio.Reader
	reqHeaders = make(map[string]string)
)

// 模板变量字段必须导出，虽然全局，但每次连接都被重置
type Profile struct {
	Host        string `json:"host"`
	Initialized bool
	AppVersion  string // for report to server in xml

	HostWithPort string
	Scheme       string

	MacAddress string

	ComputerName    string
	DeviceType      string
	PlatformVersion string
	UniqueId        string
	UniqueIdGlobal  string

	SsoV2Login string
	SsoToken   string
}

const (
	tplInit = iota
	tplAuthReply
)

func InitProfile() {
	reqHeaders["X-Transcend-Version"] = "1"
	reqHeaders["X-Aggregate-Auth"] = "1"

	Prof.Scheme = "https://"

	host, _ := sysinfo.Host()
	info := host.Info()
	Prof.ComputerName = info.Hostname
	Prof.UniqueId = info.UniqueID
	Prof.UniqueIdGlobal = info.UniqueID
	if Prof.UniqueIdGlobal == "" {
		Prof.UniqueIdGlobal = info.Hostname
	}

	os := info.OS
	Prof.DeviceType = os.Name
	if runtime.GOOS == "windows" {
		Prof.PlatformVersion = os.Build
	} else {
		Prof.PlatformVersion = strings.Split(os.Version, " ")[0]
	}
	// log.Printf("%+v %+v", info, os)
}

// 建立（或重建）与网关的 TLS 连接
// 自动重连时单独调用：复用已有 session-token 直接重建隧道，无需重新认证
// 使用 "tcp" 而非 "tcp4"：支持 IPv6-only / 双栈网络接入
func Dial() error {
	config := tls.Config{
		InsecureSkipVerify: true,
		VerifyPeerCertificate: func(rawCerts [][]byte, _ [][]*x509.Certificate) error {
			if base.VerifyPeerCert != nil {
				return base.VerifyPeerCert(Prof.HostWithPort, rawCerts)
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
	var err error
	Conn, err = tls.DialWithDialer(&net.Dialer{Timeout: 6 * time.Second}, "tcp", Prof.HostWithPort, &config)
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
	if err := Dial(); err != nil {
		return nil, err
	}
	dtd := new(DTD)
	Prof.AppVersion = base.Cfg.AgentVersion
	Prof.MacAddress = base.LocalInterface.Mac
	if err := postTemplate(tplInit, "/", dtd); err != nil {
		return nil, err
	}
	Prof.SsoV2Login = dtd.Auth.SsoV2Login
	return dtd, nil
}

// 提交 SSO 令牌完成认证，换取 session-token
func SSOAuth() error {
	dtd := new(DTD)
	err := postTemplate(tplAuthReply, "/", dtd)
	if err != nil {
		return err
	}
	if dtd.Type == "auth-request" {
		if dtd.Auth.Error.Value != "" {
			return errors.New(dtd.Auth.Error.Value)
		}
		return errors.New(dtd.Auth.Message)
	}
	Sess.SessionToken = dtd.SessionToken
	base.Debug("SSOAuth 完成，已获取 SessionToken")
	return nil
}

// 渲染模板并发送请求
func postTemplate(typ int, path string, dtd *DTD) error {
	tplBuffer := new(bytes.Buffer)
	if typ == tplInit {
		t, _ := template.New("init").Parse(templateInit)
		_ = t.Execute(tplBuffer, Prof)
	} else {
		t, _ := template.New("auth_reply").Parse(templateAuthReply)
		_ = t.Execute(tplBuffer, Prof)
	}
	if base.IsDebug() {
		post := tplBuffer.String()
		if typ == tplAuthReply {
			post = utils.RemoveBetween(post, "<auth>", "</auth>")
		}
		base.Debug(post)
	}
	url := fmt.Sprintf("%s%s%s", Prof.Scheme, Prof.HostWithPort, path)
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
	return fmt.Errorf("auth error %s", resp.Status)
}

var templateInit = `<?xml version="1.0" encoding="UTF-8"?>
<config-auth client="vpn" type="init" aggregate-auth-version="2">
    <version who="vpn">{{.AppVersion}}</version>
    <device-id computer-name="{{.ComputerName}}" device-type="{{.DeviceType}}" platform-version="{{.PlatformVersion}}" unique-id="{{.UniqueId}}" unique-id-global="{{.UniqueIdGlobal}}"></device-id>
</config-auth>`

var templateAuthReply = `<?xml version="1.0" encoding="UTF-8"?>
<config-auth client="vpn" type="auth-reply" aggregate-auth-version="2">
    <version who="vpn">{{.AppVersion}}</version>
    <device-id computer-name="{{.ComputerName}}" device-type="{{.DeviceType}}" platform-version="{{.PlatformVersion}}" unique-id="{{.UniqueId}}" unique-id-global="{{.UniqueIdGlobal}}"></device-id>
    <mac-address-list>
        <mac-address public-interface="true">{{.MacAddress}}</mac-address>
    </mac-address-list>
    <auth>
        <sso-token>{{.SsoToken}}</sso-token>
    </auth>
</config-auth>`
