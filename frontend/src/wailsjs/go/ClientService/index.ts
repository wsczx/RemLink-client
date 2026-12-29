// ClientService 绑定（类型化，等价 wails generate bindings 产物）。
// Go 侧 application.NewService(svc) 自动暴露 ClientService 的全部导出方法，
// FQN 与手写 bindings.js 一致；此处仅补充 TypeScript 类型。
import { Call } from "../../runtime";
import type {
  ServerEntry,
  TunnelStats,
  PolicyInfo,
  Notice,
  AppEvent,
} from "./models";

const NS = "remlink-client/app.ClientService";

const call = (method: string, args: unknown[] = []): Promise<any> =>
  (Call as any).ByName(NS + "." + method, ...args);

export const Brand = (): Promise<Record<string, any>> => call("Brand");
export const GetServers = (): Promise<ServerEntry[]> => call("GetServers");
export const AddServer = (raw: string, name: string): Promise<void> =>
  call("AddServer", [raw, name]);
export const LastServer = (): Promise<string> => call("LastServer");
export const Connect = (raw: string): Promise<string> => call("Connect", [raw]);
export const SubmitAuth = (
  answers: Record<string, string>,
): Promise<void> => call("SubmitAuth", [answers]);
export const GetStatus = (): Promise<Record<string, any>> => call("GetStatus");
export const GetStats = (): Promise<TunnelStats | null> => call("GetStats");
export const GetPolicy = (): Promise<PolicyInfo | null> => call("GetPolicy");
export const GetNotices = (): Promise<Notice[]> => call("GetNotices");
export const ClearNotices = (): Promise<void> => call("ClearNotices");
export const RemoveServer = (raw: string): Promise<void> =>
  call("RemoveServer", [raw]);
export const OpenPortal = (): Promise<void> => call("OpenPortal");
export const OpenApp = (url: string): Promise<void> => call("OpenApp", [url]);
export const WebVPNMyApps = (): Promise<
  Array<{ name: string; note: string; url: string }>
> => call("WebVPNMyApps");
export const Disconnect = (): Promise<void> => call("Disconnect");
export const Reconnect = (): Promise<void> => call("Reconnect");
export const Minimize = (): Promise<void> => call("Minimize");
export const CloseWindow = (): Promise<void> => call("CloseWindow");
export const RunDiagnostics = (): Promise<Record<string, any>> =>
  call("RunDiagnostics");
export const GetKillSwitch = (): Promise<boolean> => call("GetKillSwitch");
export const SetKillSwitch = (on: boolean): Promise<void> =>
  call("SetKillSwitch", [on]);
export const GetLoginConfig = (): Promise<Record<string, any>> =>
  call("GetLoginConfig");
export const GetMe = (): Promise<Record<string, any>> => call("GetMe");
export const GetMyGroups = (): Promise<Array<Record<string, any>>> =>
  call("GetMyGroups");
export const GetOTPStatus = (): Promise<Record<string, any>> =>
  call("GetOTPStatus");
export const RegenerateOTP = (password: string): Promise<Record<string, any>> =>
  call("RegenerateOTP", [password]);
export const GetDevices = (): Promise<Array<Record<string, any>>> =>
  call("GetDevices");
export const OfflineDevice = (token: string): Promise<void> =>
  call("OfflineDevice", [token]);
export const GetCerts = (): Promise<Array<Record<string, any>>> =>
  call("GetCerts");
export const DownloadCert = (
  groupname: string,
  password: string,
): Promise<{ filename: string; data: string }> =>
  call("DownloadCert", [groupname, password]);
export const ChangePassword = (
  oldPwd: string,
  newPwd: string,
): Promise<void> => call("ChangePassword", [oldPwd, newPwd]);
export const TrustedCertFingerprint = (): Promise<string> =>
  call("TrustedCertFingerprint");
export const ResetCertTrust = (): Promise<void> => call("ResetCertTrust");
export const ImportClientCert = (
  dataB64: string,
  password: string,
): Promise<string> => call("ImportClientCert", [dataB64, password]);
export const ClearClientCert = (): Promise<void> => call("ClearClientCert");
export const ClientCertInfo = (): Promise<string> => call("ClientCertInfo");
export const RevealOTP = (password: string): Promise<Record<string, any>> =>
  call("RevealOTP", [password]);
export const ForgotPassword = (
  username: string,
  email: string,
): Promise<string> => call("ForgotPassword", [username, email]);
export const VerifyResetPassword = (
  token: string,
): Promise<Record<string, any>> => call("VerifyResetPassword", [token]);
export const ResetPassword = (token: string, newPwd: string): Promise<void> =>
  call("ResetPassword", [token, newPwd]);
export const ForceChangePassword = (
  token: string,
  newPwd: string,
  confirm: string,
): Promise<void> => call("ForceChangePassword", [token, newPwd, confirm]);
export const GetPreferences = (): Promise<Record<string, any>> =>
  call("GetPreferences");
export const SetTransport = (v: string): Promise<void> =>
  call("SetTransport", [v]);
export const SetAutoConnect = (on: boolean): Promise<void> =>
  call("SetAutoConnect", [on]);
export const SetMinimizeToTray = (on: boolean): Promise<void> =>
  call("SetMinimizeToTray", [on]);
export const SetAutostart = (on: boolean): Promise<void> =>
  call("SetAutostart", [on]);
export const SetLogLevel = (level: string): Promise<void> =>
  call("SetLogLevel", [level]);
export const SetRememberLogin = (on: boolean): Promise<void> =>
  call("SetRememberLogin", [on]);
export const GetSavedCredentials = (): Promise<
  Array<{ server: string; group: string; username: string }>
> => call("GetSavedCredentials");
export const ClearSavedCredential = (server: string): Promise<void> =>
  call("ClearSavedCredential", [server]);
export const ConnectWithOtherAccount = (raw: string): Promise<string> =>
  call("ConnectWithOtherAccount", [raw]);
export const HasSavedCredentials = (): Promise<boolean> =>
  call("HasSavedCredentials");
export const OpenLog = (): Promise<void> => call("OpenLog");
export const GetLogTail = (lines: number): Promise<string> =>
  call("GetLogTail", [lines]);
export const WebViewCacheSize = (): Promise<number> => call("WebViewCacheSize");
export const ClearWebViewCache = (): Promise<void> => call("ClearWebViewCache");
export const LocalInfo = (): Promise<Record<string, any>> => call("LocalInfo");
export const FlushDNS = (): Promise<void> => call("FlushDNS");
export const RepairTun = (): Promise<void> => call("RepairTun");
export const MeasureLatency = (
  targets: string[],
): Promise<Record<string, number>> => call("MeasureLatency", [targets]);
export const ExportDiagnostics = (): Promise<string> => call("ExportDiagnostics");

export type { AppEvent };
