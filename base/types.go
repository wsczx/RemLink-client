package base

type ConnStatus int

const (
	StatusIdle ConnStatus = iota
	StatusConnecting
	StatusNeedAuth
	StatusConnected
	StatusReconnecting
	StatusDisconnected
	StatusError
)

func (s ConnStatus) String() string {
	switch s {
	case StatusIdle:
		return "idle"
	case StatusConnecting:
		return "connecting"
	case StatusNeedAuth:
		return "need_auth"
	case StatusConnected:
		return "connected"
	case StatusReconnecting:
		return "reconnecting"
	case StatusDisconnected:
		return "disconnected"
	case StatusError:
		return "error"
	default:
		return "unknown"
	}
}

// 让引擎事件里的 status 以字符串（而非整数）下发，便于前端判断
func (s ConnStatus) MarshalJSON() ([]byte, error) {
	return []byte(`"` + s.String() + `"`), nil
}

// 用户保存的连接配置
type ServerEntry struct {
	Name     string `json:"name"`
	Host     string `json:"host"` // 例如 vpn.example.com 或 https://vpn.example.com
	Group    string `json:"group"`
	Username string `json:"username"`
}

// 隧道建立后分配的地址与实时流量统计
type TunnelInfo struct {
	IPv4         string   `json:"ipv4"`
	IPv6         string   `json:"ipv6"`
	DNS          []string `json:"dns"`
	MTU          uint32   `json:"mtu"`
	RxBytes      uint64   `json:"rx_bytes"`
	TxBytes      uint64   `json:"tx_bytes"`
	DurationSecs uint64   `json:"duration_secs"`
	Server       string   `json:"server"`
}

// 连接期间的实时统计（UI 轮询用）
type TunnelStats struct {
	RxBytes uint64 `json:"rx_bytes"`
	TxBytes uint64 `json:"tx_bytes"`
	Channel string `json:"channel"` // 数据通道："DTLS" 或 "TLS"
	Cipher  string `json:"cipher"`  // 当前数据通道的密码套件
}

// 由隧道协商头推导的策略摘要
type PolicySummary struct {
	PreferIPv6         bool `json:"prefer_ipv6"`
	Compression        bool `json:"compression"`
	FakeDNS            bool `json:"fakedns"`
	SplitDNS           bool `json:"split_dns"`
	AllowLan           bool `json:"allow_lan"`
	DisableDTLS        bool `json:"disable_dtls"`
	DynamicSplitTunnel bool `json:"dynamic_split_tunnel"`
}

// 策略可视化载荷（配额与限速取自门户用户资料）
type PolicyInfo struct {
	Group                 string        `json:"group,omitempty"`
	PolicyName            string        `json:"policy_name,omitempty"`
	Policy                PolicySummary `json:"policy"`
	RoutesInclude         []string      `json:"routes_include,omitempty"`
	RoutesExclude         []string      `json:"routes_exclude,omitempty"`
	DNS                   []string      `json:"dns,omitempty"`
	SplitDNSDomain        []string      `json:"split_dns_domains,omitempty"`
	DynamicSplitInclude   []string      `json:"dynamic_split_include_domains,omitempty"`
	DynamicSplitExclude   []string      `json:"dynamic_split_exclude_domains,omitempty"`
	DynamicSplitTunneling bool          `json:"dynamic_split_tunneling,omitempty"`
	DefaultDomain         string        `json:"default_domain,omitempty"`
	TunnelAllDNS          bool          `json:"tunnel_all_dns,omitempty"`
	SessionTimeout        string        `json:"session_timeout,omitempty"`
	IdleTimeout           int           `json:"idle_timeout,omitempty"`
	RekeyTime             int           `json:"rekey_time,omitempty"`
	Endpoints             []string      `json:"endpoints,omitempty"`
}

// 通知中心条目（服务端消息/断开原因等）
type Notice struct {
	Level string `json:"level"` // info | warn | error
	Text  string `json:"text"`
	Time  int64  `json:"time"` // Unix 秒
}

// WebVPN 应用门户条目（/webvpn/my-apps）
type WebApp struct {
	Name string `json:"name"`
	Note string `json:"note"`
	URL  string `json:"url"`
}

// 在线设备条目（/portal/api/devices）
type PortalDevice struct {
	Token            string `json:"token"`
	IP               string `json:"ip"`
	MacAddr          string `json:"mac_addr"`
	RemoteAddr       string `json:"remote_addr"`
	Transport        string `json:"transport"`
	Client           string `json:"client"`
	DeviceType       string `json:"device_type"`
	PlatformVersion  string `json:"platform_version"`
	BandwidthUp      string `json:"bandwidth_up"`
	BandwidthDown    string `json:"bandwidth_down"`
	BandwidthUpAll   string `json:"bandwidth_up_all"`
	BandwidthDownAll string `json:"bandwidth_down_all"`
	LastLogin        string `json:"last_login"`
}

// 客户端证书条目（/portal/api/certs）
type PortalCert struct {
	ID                   int    `json:"id"`
	Groupname            string `json:"groupname"`
	Status               int    `json:"status"`
	StatusText           string `json:"status_text"`
	IsCSRBased           bool   `json:"is_csr_based"`
	SerialNumber         string `json:"serial_number"`
	NotAfter             string `json:"not_after"`
	CreatedAt            string `json:"created_at"`
	DeviceBindingEnabled bool   `json:"device_binding_enabled"`
	MaxDevices           int    `json:"max_devices"`
	DeviceCount          int    `json:"device_count"`
}

// 原生认证表单（引擎消费服务端 WebAuth JSON API 后下发给 UI）
// Status 决定 UI 渲染哪种输入：
//
//	identify → 用户名；select_group → 组下拉框；credentials → 用户名/密码；otp → 动态码；
//	sms_phone → 手机号；sms → 短信码；radius → 挑战码；change_pwd → 新密码×2
//
// Error 非空表示上一次提交失败，UI 就地显示错误并允许重新输入
type WebAuthForm struct {
	Status       string   `json:"status"`
	Groups       []string `json:"groups,omitempty"`
	Hint         string   `json:"hint,omitempty"`
	Error        string   `json:"error,omitempty"`
	Username     string   `json:"username,omitempty"`
	PhoneMasked  string   `json:"phone_masked,omitempty"`
	ChallengeMsg string   `json:"challenge_msg,omitempty"`
	CanResendSMS bool     `json:"can_resend_sms,omitempty"`
}

// 引擎 → UI 的事件通道载荷
type Event struct {
	Kind         string        `json:"kind"` // status | webauth | tunnel | stats | log | error | cert_mismatch | sso-login | notice | servers
	Status       ConnStatus    `json:"status,omitempty"`
	WebAuth      *WebAuthForm  `json:"webauth,omitempty"`      // webauth: 原生认证表单（组选择/凭据/挑战码）
	CertMismatch *CertMismatch `json:"cert_mismatch,omitempty"` // cert_mismatch: 正式 CA 证书与网关地址不一致
	Tunnel       *TunnelInfo   `json:"tunnel,omitempty"`
	Message      string        `json:"message,omitempty"`
	URL          string        `json:"url,omitempty"`    // sso-login: WebAuth 登录地址，由 app 层打开 webview
	Notice       *Notice       `json:"notice,omitempty"` // notice: 通知中心条目
	Stats        *TunnelStats  `json:"stats,omitempty"`  // stats: 实时流量/通道统计
}
