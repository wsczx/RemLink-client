// 类型化模型：对齐 Go 侧 remlink-client/types 的导出结构。
// （本机因 cgo 墙无法跑 wails generate bindings，此处手写为生成器同款形态；
//  FQN 调用与 NewService 自动暴露完全兼容。）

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
  kill_switch: boolean;
  acl_count: number;
  bandwidth?: number;
  bandwidth_up?: number;
  quota?: number;
}

export interface PolicyInfo {
  group?: string;
  policy_name?: string;
  policy: PolicySummary;
  routes_include?: string[];
  routes_exclude?: string[];
  dns?: string[];
  split_dns_domains?: string[];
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
  status: string; // select_group | credentials | otp | sms_phone | sms | radius | change_pwd
  groups?: string[];
  hint?: string;
  error?: string;
  username?: string;
  phone_masked?: string;
  challenge_msg?: string;
  can_resend_sms?: boolean;
}

// 引擎 → UI 事件（对齐 types.Event）。
export interface AppEvent {
  kind: string; // status | webauth | tunnel | stats | log | error | sso-login | notice
  status?: ConnStatus;
  webauth?: WebAuthForm;
  tunnel?: TunnelInfo;
  message?: string;
  url?: string;
  notice?: Notice;
  stats?: TunnelStats;
}
