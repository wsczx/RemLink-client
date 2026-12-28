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

var Sess = NewSession()

// 持有本次连接的会话事实，字段只能由自身方法写入
type Session struct {
	mu              sync.RWMutex
	sessionToken    string
	preMasterSecret []byte
	activeClose     bool
	serverClose     bool // 服务端经 CSTP 0x05 主动断开
	reconfigure     bool // 服务端经 CSTP 0x0A 通知重连取新配置
	cSess           *ConnSession
}

func NewSession() *Session { return &Session{} }

// 组合根装配时注入，隧道协程通过 cSess.Sess 拿同一实例
func SetSess(s *Session) {
	if s != nil {
		Sess = s
	}
}

func (s *Session) SessionToken() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.sessionToken
}

func (s *Session) SetSessionToken(token string) {
	s.mu.Lock()
	s.sessionToken = token
	s.mu.Unlock()
}

func (s *Session) PreMasterSecret() []byte {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]byte(nil), s.preMasterSecret...)
}

func (s *Session) SetPreMasterSecret(secret []byte) {
	s.mu.Lock()
	s.preMasterSecret = secret
	s.mu.Unlock()
}

func (s *Session) ActiveClose() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.activeClose
}

func (s *Session) ServerClose() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.serverClose
}

func (s *Session) Reconfigure() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.reconfigure
}

func (s *Session) MarkActiveClose() {
	s.mu.Lock()
	s.activeClose = true
	s.mu.Unlock()
}

func (s *Session) MarkServerClose() {
	s.mu.Lock()
	s.serverClose = true
	s.mu.Unlock()
}

func (s *Session) MarkReconfigure() {
	s.mu.Lock()
	s.reconfigure = true
	s.mu.Unlock()
}

func (s *Session) CSess() *ConnSession {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.cSess
}

func (s *Session) clearConnSession(cSess *ConnSession) {
	s.mu.Lock()
	if s.cSess == cSess {
		s.cSess = nil
	}
	s.mu.Unlock()
}

type stat struct {
	BytesSent     atomic.Uint64 `json:"bytesSent"`
	BytesReceived atomic.Uint64 `json:"bytesReceived"`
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
}

type DtlsSession struct {
	closeOnce sync.Once
	CloseChan chan struct{}
	CSess     *ConnSession `json:"-"`
}

func (sess *Session) NewConnSession(header *http.Header) *ConnSession {
	cSess := &ConnSession{
		Sess:           sess,
		LocalAddress:   base.LocalInterface().Ip4,
		Stat:           &stat{},
		CloseChan:      make(chan struct{}),
		DtlsSetupChan:  make(chan struct{}),
		PayloadIn:      make(chan *Payload, 64),
		PayloadOutTLS:  make(chan *Payload, 64),
		PayloadOutDTLS: make(chan *Payload, 64),
		DtlsConnected:  atomic.NewBool(false),
	}
	cSess.DSess = &DtlsSession{CloseChan: make(chan struct{}), CSess: cSess}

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
	if base.Cfg.NoDTLS() {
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

	sess.mu.Lock()
	sess.cSess = cSess
	sess.activeClose = false
	sess.serverClose = false
	sess.reconfigure = false
	sess.mu.Unlock()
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

func (cSess *ConnSession) Close() {
	cSess.closeOnce.Do(func() {
		if cSess.DtlsConnected.Load() {
			cSess.DSess.Close()
		}
		close(cSess.CloseChan)
		cSess.Sess.clearConnSession(cSess)
	})
}

func (dSess *DtlsSession) Close() {
	dSess.closeOnce.Do(func() {
		close(dSess.CloseChan)
		dSess.CSess.DtlsConnected.Store(false)
	})
}
