package session

import (
	"encoding/base64"
	"encoding/xml"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"go.uber.org/atomic"
	"remlink-client/base"
	"remlink-client/utils"
)

var (
	Sess = &Session{}
)

type Session struct {
	SessionToken    string
	PreMasterSecret []byte

	ActiveClose bool
	ServerClose bool          // 服务端经 CSTP 0x05 主动断开（会话已被服务端回收，勿盲目自动重连）
	Reconfigure bool          // 服务端经 CSTP 0x0A 通知重连取新配置（会话保留，token 仍有效）
	CloseChan   chan struct{} // 用于通知所有 UI，ConnSession 已关闭
	CSess       *ConnSession
}

type stat struct {
	// be sure to use the double type when parsing
	BytesSent     uint64 `json:"bytesSent"`
	BytesReceived uint64 `json:"bytesReceived"`
}

// used for both TLS and DTLS
type ConnSession struct {
	Sess *Session `json:"-"`

	ServerAddress string
	LocalAddress  string
	Hostname      string
	TunName       string
	VPNAddress    string // The IPv4 address of the client
	VPNMask       string // IPv4 netmask
	VPNAddress6   string // 服务端分配的 IPv6 地址（/128），空表示纯 v4
	DNS           []string
	DNS6          []string // IPv6 DNS（X-CSTP-DNS-IP6）
	MTU           int
	SplitInclude  []string
	SplitExclude  []string
	SplitInclude6 []string // IPv6 包含路由，CIDR 格式（X-CSTP-Split-Include-IP6）
	SplitExclude6 []string // IPv6 排除路由，CIDR 格式（X-CSTP-Split-Exclude-IP6）

	DynamicSplitTunneling       bool
	DynamicSplitIncludeDomains  []string
	DynamicSplitIncludeResolved sync.Map // https://github.com/golang/go/issues/31136
	DynamicSplitExcludeDomains  []string
	DynamicSplitExcludeResolved sync.Map

	SplitDNS            []string // X-CSTP-Split-DNS
	DefaultDomain       string   // X-CSTP-Default-Domain
	TunnelAllDNS        bool     // X-CSTP-Tunnel-All-DNS
	Compression         bool     // X-CSTP-Content-Encoding / X-DTLS-Content-Encoding
	AllowLan            bool     // X-CSTP-Split-Exclude 含 0.0.0.0/255.255.255.255
	PolicyName          string   // X-RemLink-Policy-Name（base64）
	GroupName           string   // X-RemLink-Group-Name（base64）
	SessionTimeout      string   // X-CSTP-Session-Timeout
	IdleTimeout         int      // X-CSTP-Idle-Timeout
	DisconnectedTimeout int      // X-CSTP-Disconnected-Timeout
	RekeyTime           int      // X-CSTP-Rekey-Time
	RekeyMethod         string   // X-CSTP-Rekey-Method

	TLSCipherSuite    string
	TLSDpdTime        int // https://datatracker.ietf.org/doc/html/rfc3706
	TLSKeepaliveTime  int
	DTLSPort          string
	DTLSDpdTime       int
	DTLSKeepaliveTime int
	DTLSId            string `json:"-"` // used by the server to associate the DTLS channel with the CSTP channel
	DTLSCipherSuite   string
	Stat              *stat

	closeOnce      sync.Once     `json:"-"`
	CloseChan      chan struct{} `json:"-"`
	PayloadIn      chan *Payload `json:"-"`
	PayloadOutTLS  chan *Payload `json:"-"`
	PayloadOutDTLS chan *Payload `json:"-"`

	DtlsConnected *atomic.Bool
	DtlsSetupChan chan struct{} `json:"-"`
	DSess         *DtlsSession  `json:"-"`

	ResetTLSReadDead  *atomic.Bool `json:"-"`
	ResetDTLSReadDead *atomic.Bool `json:"-"`
}

type DtlsSession struct {
	closeOnce sync.Once
	CloseChan chan struct{}
}

func (sess *Session) NewConnSession(header *http.Header) *ConnSession {
	cSess := &ConnSession{
		Sess:              sess,
		LocalAddress:      base.LocalInterface.Ip4,
		Stat:              &stat{0, 0},
		closeOnce:         sync.Once{},
		CloseChan:         make(chan struct{}),
		DtlsSetupChan:     make(chan struct{}),
		PayloadIn:         make(chan *Payload, 64),
		PayloadOutTLS:     make(chan *Payload, 64),
		PayloadOutDTLS:    make(chan *Payload, 64),
		DtlsConnected:     atomic.NewBool(false),
		ResetTLSReadDead:  atomic.NewBool(true),
		ResetDTLSReadDead: atomic.NewBool(true),
		DSess: &DtlsSession{
			closeOnce: sync.Once{},
			CloseChan: make(chan struct{}),
		},
	}
	sess.CSess = cSess

	sess.ActiveClose = false
	sess.ServerClose = false
	sess.Reconfigure = false
	sess.CloseChan = make(chan struct{})

	cSess.VPNAddress = header.Get("X-CSTP-Address")
	cSess.VPNMask = header.Get("X-CSTP-Netmask")
	cSess.MTU, _ = strconv.Atoi(header.Get("X-CSTP-MTU"))
	cSess.DNS = header.Values("X-CSTP-DNS")
	cSess.SplitDNS = header.Values("X-CSTP-Split-DNS")
	cSess.DefaultDomain = header.Get("X-CSTP-Default-Domain")
	cSess.TunnelAllDNS = strings.EqualFold(header.Get("X-CSTP-Tunnel-All-DNS"), "true")
	cSess.SessionTimeout = header.Get("X-CSTP-Session-Timeout")
	cSess.IdleTimeout, _ = strconv.Atoi(header.Get("X-CSTP-Idle-Timeout"))
	cSess.DisconnectedTimeout, _ = strconv.Atoi(header.Get("X-CSTP-Disconnected-Timeout"))
	cSess.RekeyTime, _ = strconv.Atoi(header.Get("X-CSTP-Rekey-Time"))
	cSess.RekeyMethod = header.Get("X-CSTP-Rekey-Method")
	// 如果服务器下发空字符串，字符串数组不会为 nil，会导致解析ip时报错
	cSess.SplitInclude = header.Values("X-CSTP-Split-Include")
	cSess.SplitExclude = header.Values("X-CSTP-Split-Exclude")
	cSess.Compression = header.Get("X-CSTP-Content-Encoding") != "" || header.Get("X-DTLS-Content-Encoding") != ""
	if slices.Contains(cSess.SplitExclude, "0.0.0.0/255.255.255.255") {
		cSess.AllowLan = true
	}
	cSess.PolicyName = decodeHeaderText(header.Get("X-RemLink-Policy-Name"))
	cSess.GroupName = decodeHeaderText(header.Get("X-RemLink-Group-Name"))

	// IPv6 双栈（AnyConnect 头族）：服务端仅在分配了 v6 地址时下发
	// Netmask-IP6 固定 128（/128 点对点），无需保存
	cSess.VPNAddress6 = header.Get("X-CSTP-Address-IP6")
	cSess.DNS6 = header.Values("X-CSTP-DNS-IP6")
	cSess.SplitInclude6 = header.Values("X-CSTP-Split-Include-IP6")
	cSess.SplitExclude6 = header.Values("X-CSTP-Split-Exclude-IP6")
	// debug with https://ip.900cha.com/
	// cSess.SplitExclude = append(cSess.SplitExclude, "47.243.165.103/255.255.255.255")

	cSess.TLSDpdTime, _ = strconv.Atoi(header.Get("X-CSTP-DPD"))
	cSess.TLSKeepaliveTime, _ = strconv.Atoi(header.Get("X-CSTP-Keepalive"))
	// https://datatracker.ietf.org/doc/html/draft-mavrogiannopoulos-openconnect-02#section-2.1.5.1
	cSess.DTLSId = header.Get("X-DTLS-Session-ID")
	if cSess.DTLSId == "" {
		// 兼容最新 ocserv
		cSess.DTLSId = header.Get("X-DTLS-App-ID")
	}
	cSess.DTLSPort = header.Get("X-DTLS-Port")
	cSess.DTLSDpdTime, _ = strconv.Atoi(header.Get("X-DTLS-DPD"))
	cSess.DTLSKeepaliveTime, _ = strconv.Atoi(header.Get("X-DTLS-Keepalive"))
	if base.Cfg.NoDTLS {
		cSess.DTLSCipherSuite = "Unknown"
	} else {
		cSess.DTLSCipherSuite = header.Get("X-DTLS12-CipherSuite") // 连接前后格式不同
	}

	postAuth := header.Get("X-CSTP-Post-Auth-XML")
	if postAuth != "" {
		dtd := DTD{}
		err := xml.Unmarshal([]byte(postAuth), &dtd)
		if err == nil {
			if dtd.Config.Opaque.CustomAttr.DynamicSplitIncludeDomains != "" {
				cSess.DynamicSplitIncludeDomains = strings.Split(dtd.Config.Opaque.CustomAttr.DynamicSplitIncludeDomains, ",")
				cSess.DynamicSplitTunneling = true
			} else if dtd.Config.Opaque.CustomAttr.DynamicSplitExcludeDomains != "" {
				// 字符串最后多一个逗号，导致数组最后一个元素为 ""，不排除配置错误其它元素也为空的可能，go 没有直接删除容器元素的方法，这里不处理
				cSess.DynamicSplitExcludeDomains = strings.Split(dtd.Config.Opaque.CustomAttr.DynamicSplitExcludeDomains, ",")
				cSess.DynamicSplitTunneling = true
			}

		}
	}

	return cSess
}

func decodeHeaderText(raw string) string {
	b, err := base64.StdEncoding.DecodeString(raw)
	if err != nil {
		return ""
	}
	return string(b)
}

func (cSess *ConnSession) DPDTimer() {
	go func() {
		defer func() {
			base.Info("dead peer detection timer exit")
		}()
		base.Debug("TLSDpdTime:", cSess.TLSDpdTime, "TLSKeepaliveTime", cSess.TLSKeepaliveTime,
			"DTLSDpdTime", cSess.DTLSDpdTime, "DTLSKeepaliveTime", cSess.DTLSKeepaliveTime)
		// 简化处理，最小15秒检测一次,至少5秒冗余
		dpdTime := max(utils.Min(cSess.TLSDpdTime, cSess.DTLSDpdTime)-5, 10)
		ticker := time.NewTicker(time.Duration(dpdTime) * time.Second)

		tlsDpd := Payload{
			Type: PTypeDPDReq,
			Data: make([]byte, 0, 8),
		}
		dtlsDpd := Payload{
			Type: PTypeDPDReq,
			Data: make([]byte, 0, 1),
		}

		for {
			select {
			case <-ticker.C:
				// base.Debug("dead peer detection")
				select {
				case cSess.PayloadOutTLS <- &tlsDpd:
				default:
				}
				if cSess.DtlsConnected.Load() {
					select {
					case cSess.PayloadOutDTLS <- &dtlsDpd:
					default:
					}
				}
			case <-cSess.CloseChan:
				ticker.Stop()
				return
			}
		}
	}()
}

func (cSess *ConnSession) ReadDeadTimer() {
	go func() {
		defer func() {
			base.Info("read dead timer exit")
		}()
		// 避免每次 for 循环都重置读超时的时间
		// 这里是绝对时间，至于链接本身，服务器没有数据时 conn.Read 会阻塞，有数据时会不断判断
		ticker := time.NewTicker(4 * time.Second)
		for range ticker.C {
			select {
			case <-cSess.CloseChan:
				ticker.Stop()
				return
			default:
				cSess.ResetTLSReadDead.Store(true)
				cSess.ResetDTLSReadDead.Store(true)
			}
		}
	}()
}

func (cSess *ConnSession) Close() {
	cSess.closeOnce.Do(func() {
		if cSess.DtlsConnected.Load() {
			cSess.DSess.Close()
		}
		close(cSess.CloseChan)
		Sess.CSess = nil

		close(Sess.CloseChan)
	})
}

func (dSess *DtlsSession) Close() {
	dSess.closeOnce.Do(func() {
		close(dSess.CloseChan)
		if Sess.CSess != nil {
			Sess.CSess.DtlsConnected.Store(false)
			Sess.CSess.DTLSCipherSuite = ""
		}
	})
}
