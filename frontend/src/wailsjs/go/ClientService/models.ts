// 类型化模型：对齐 Go 侧 base/types.go

export type ConnStatus =
  | "idle"
  | "connecting"
  | "need_auth"
  | "connected"
  | "reconnecting"
  | "disconnected"
  | "error";

export interface ServerEntry {
  name: string;
  host: string;
  group: string;
  username: string;
}

export interface TunnelInfo {
  ipv4: string;
  ipv6: string;
  dns: string[];
  mtu: number;
  rx_bytes: number;
  tx_bytes: number;
  duration_secs: number;
  server: string;
}

export interface TunnelStats {
  rx_bytes: number;
  tx_bytes: number;
  channel: string;
  cipher: string;
}

export interface PolicySummary {
  prefer_ipv6: boolean;
  compression: boolean;
  fakedns: boolean;
  split_dns: boolean;
  allow_lan: boolean;
  disable_dtls: boolean;
  dynamic_split_tunnel: boolean;
}

export interface PolicyInfo {
  group?: string;
  policy_name?: string;
  policy: PolicySummary;
  routes_include?: string[];
  routes_exclude?: string[];
  dns?: string[];
  split_dns_domains?: string[];
  dynamic_split_include_domains?: string[];
  dynamic_split_exclude_domains?: string[];
  dynamic_split_tunneling?: boolean;
  default_domain?: string;
  tunnel_all_dns?: boolean;
  session_timeout?: string;
  idle_timeout?: number;
  rekey_time?: number;
  endpoints?: string[];
}

export interface Notice {
  level: string; // info | warn | error
  text: string;
  time: number; // Unix 秒
}

// 原生认证表单（引擎消费服务端 WebAuth JSON API 后下发）。
export interface WebAuthForm {
  status: string; // identify | select_group | credentials | otp | sms_phone | sms | radius | change_pwd
  groups?: string[];
  hint?: string;
  error?: string;
  username?: string;
  phone_masked?: string;
  challenge_msg?: string;
  can_resend_sms?: boolean;
}

export interface CertMismatch {
  host: string;
  fingerprint: string;
  reason: string;
}

// 引擎 → UI 事件（对齐 types.Event）。
export interface AppEvent {
  kind: string; // status | webauth | tunnel | stats | log | error | cert_mismatch | sso-login | notice | servers
  status?: ConnStatus;
  webauth?: WebAuthForm;
  cert_mismatch?: CertMismatch;
  tunnel?: TunnelInfo;
  message?: string;
  url?: string;
  notice?: Notice;
  stats?: TunnelStats;
}
