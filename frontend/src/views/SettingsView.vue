<template>
  <section class="view panel-scroll settings">
    <header class="page-head">
      <div>
        <h2>设置</h2>
        <p>管理连接偏好、服务端与安全项</p>
      </div>
    </header>

    <div class="set-group">
      <div class="set-group-title">连接偏好</div>
      <div class="set-card">
        <div class="set-row">
          <div class="set-info">
            <div class="set-name">传输协议</div>
            <div class="set-hint">自动优先 UDP（DTLS）以获得更低延迟，或仅使用 TCP。</div>
          </div>
          <n-select class="set-ctl" size="small" :value="prefs.transport || 'auto'" :options="transportOptions"
            @update:value="setTransport" />
        </div>
        <div class="set-row">
          <div class="set-info">
            <div class="set-name">启动后自动连接</div>
            <div class="set-hint">启动客户端后自动连接上次使用的网关。</div>
          </div>
          <n-switch :value="prefs.auto_connect" @update:value="setAutoConnect" />
        </div>
        <div class="set-row">
          <div class="set-info">
            <div class="set-name">开机自启</div>
            <div class="set-hint">登录系统时自动启动客户端。{{ autostartHint }}</div>
          </div>
          <n-switch :value="prefs.autostart" @update:value="setAutostart" />
        </div>
        <div class="set-row">
          <div class="set-info">
            <div class="set-name">关闭窗口时最小化到托盘</div>
            <div class="set-hint">关闭后保持后台运行，隧道不中断。</div>
          </div>
          <n-switch :value="prefs.minimize_to_tray" @update:value="setMinimizeToTray" />
        </div>
      </div>
    </div>

    <div class="set-group">
      <div class="set-group-title">服务端</div>
      <div class="set-card">
        <div v-if="serversStore.servers.length" class="srv-list">
          <div v-for="s in serversStore.servers" :key="s.host" class="set-row">
            <div class="set-info">
              <div class="set-name">{{ s.name || s.host }}</div>
              <div class="set-hint mono">{{ s.host }}</div>
            </div>
            <n-space size="small">
              <n-button size="small" secondary @click="connectTo(s.host)">连接</n-button>
              <n-button size="small" tertiary type="error" @click="remove(s.host)">删除</n-button>
            </n-space>
          </div>
        </div>
        <div v-else class="set-empty">暂无保存的服务端，在概览页连接后自动保存</div>
      </div>
    </div>

    <div class="set-group">
      <div class="set-group-title">安全</div>
      <div class="set-card">
        <div class="set-row">
          <div class="set-info">
            <div class="set-name">断网保护</div>
            <div class="set-hint">手动开启后，隧道意外中断时阻断明文出站；连接建立后可用，断开时自动关闭。</div>
          </div>
          <n-switch :value="ksOn" :disabled="!conn.connected" @update:value="toggleKS" />
        </div>
        <div class="set-row">
          <div class="set-info">
            <div class="set-name">服务端证书指纹</div>
            <div class="set-hint mono">{{ fingerprint || "尚未连接过服务端" }}</div>
          </div>
          <n-button size="small" secondary :disabled="!fingerprint" @click="resetTrust">重置信任</n-button>
        </div>
        <div class="set-row">
          <div class="set-info">
            <div class="set-name">记住账号密码</div>
            <div class="set-hint">凭据加密保存在本机；自动填写组、用户名与密码，OTP/短信等动态码仍需手动输入。关闭时清除全部已存凭据。</div>
          </div>
          <n-switch :value="prefs.remember_login" @update:value="setRememberLogin" />
        </div>
        <div v-if="savedCreds.length" class="cred-list">
          <div class="cred-head">
            <span>已保存的登录凭据</span>
            <n-button size="tiny" quaternary type="error" @click="clearAllCreds">全部清除</n-button>
          </div>
          <div v-for="c in savedCreds" :key="c.server" class="cred-row">
            <div class="set-info">
              <div class="set-name">{{ c.group || "默认组" }} · {{ c.username }}</div>
              <div class="set-hint mono">{{ c.server }}</div>
            </div>
            <n-button size="small" tertiary type="error" @click="clearCred(c.server)">清除</n-button>
          </div>
        </div>
        <div class="set-row">
          <div class="set-info">
            <div class="set-name">客户端证书</div>
            <div class="set-hint">导入 P12 / PEM 证书用于 TLS 客户端认证。</div>
          </div>
          <n-button size="small" secondary @click="emit('open-certs')">管理证书</n-button>
        </div>
      </div>
    </div>

    <div class="set-group">
      <div class="set-group-title">诊断与账户</div>
      <div class="set-card">
        <div class="set-row">
          <div class="set-info">
            <div class="set-name">日志级别</div>
            <div class="set-hint">Debug 记录完整认证与协议细节，默认 Info 只记录关键步骤与错误。</div>
          </div>
          <n-select class="set-ctl" size="small" :value="prefs.log_level || 'info'" :options="logLevelOptions"
            @update:value="setLogLevel" />
        </div>
        <div class="set-row">
          <div class="set-info">
            <div class="set-name">连接日志</div>
            <div class="set-hint">查看完整的连接与认证过程，用于排查问题。</div>
          </div>
          <n-space size="small">
            <n-button size="small" secondary @click="openLogModal">查看日志</n-button>
            <n-button size="small" quaternary @click="openLog">打开日志文件</n-button>
          </n-space>
        </div>
        <div class="set-row">
          <div class="set-info">
            <div class="set-name">WebView 缓存</div>
            <div class="set-hint">{{ cacheHint }}</div>
          </div>
          <n-button size="small" secondary :disabled="!cacheSize" @click="clearWebViewCache">清除缓存</n-button>
        </div>
      </div>
    </div>

    <div class="set-group">
      <div class="set-group-title">关于</div>
      <div class="set-card about-card">
        <div class="set-row">
          <div class="set-info">
            <div class="set-name">{{ brand.name || "RemLink" }}</div>
            <div class="set-hint">{{ brand.tagline || "企业级安全远程接入" }}</div>
          </div>
          <span class="ver-tag">{{ brand.version ? "v" + brand.version : "—" }}</span>
        </div>
        <div class="set-row">
          <div class="set-info">
            <div class="set-name">外观主题</div>
            <div class="set-hint">切换浅色或深色界面。</div>
          </div>
          <n-switch :value="themeMode === 'dark'" @update:value="emit('toggle-theme')">
            <template #checked>深色</template>
            <template #unchecked>浅色</template>
          </n-switch>
        </div>
      </div>
    </div>

    <n-modal v-model:show="showLog" preset="card" title="连接日志" style="width: min(760px, 90%)">
      <div class="log-toolbar">
        <n-button size="small" secondary @click="openLogModal">刷新</n-button>
        <n-button size="small" quaternary @click="openLog">打开日志文件</n-button>
      </div>
      <pre class="log-view">{{ logText || "暂无日志" }}</pre>
    </n-modal>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import {
  NButton, NModal, NSelect, NSpace, NSwitch, useDialog, useMessage,
} from "naive-ui";
import { ClientService, cleanError } from "../api/client";
import { useConnectionStore } from "../stores/connection";
import { useServersStore } from "../stores/servers";
import type { ThemeMode } from "../theme/tokens";

const props = defineProps<{ themeMode: ThemeMode }>();
const emit = defineEmits<{ (e: "toggle-theme"): void; (e: "open-certs"): void }>();

const conn = useConnectionStore();
const serversStore = useServersStore();
const message = useMessage();
const dialog = useDialog();
const brand = ref<Record<string, any>>({});
const ksOn = ref(false);
const fingerprint = ref("");
const prefs = ref<Record<string, any>>({});
const savedCreds = ref<Array<{ server: string; group: string; username: string }>>([]);
const cacheSize = ref(0);

const cacheHint = computed(() =>
  cacheSize.value
    ? `当前缓存 ${cacheSizeText(cacheSize.value)}，清除后下次启动客户端时生效。`
    : "当前无 WebView 缓存；非 Windows 平台不使用该数据目录。",
);

function cacheSizeText(n: number): string {
  if (n < 1024) return `${n} B`;
  if (n < 1024 * 1024) return `${(n / 1024).toFixed(1)} KB`;
  return `${(n / 1024 / 1024).toFixed(1)} MB`;
}

const autostartHint = computed(() => {
  if (!prefs.value.autostart) return "";
  const mode = prefs.value.autostart_mode;
  if (mode === "task") return " 当前通过计划任务自启（最高权限，登录免 UAC）。";
  if (mode === "xdg") return " 当前通过 XDG 桌面自启项登录启动。";
  if (mode === "launchagent") return " 当前通过 LaunchAgent 登录启动。";
  return " 当前通过注册表 Run 项自启（登录需确认 UAC）。";
});

const transportOptions = [
  { label: "自动（推荐）", value: "auto" },
  { label: "仅 TCP", value: "tcp" },
];
const logLevelOptions = [
  { label: "Debug", value: "debug" },
  { label: "Info", value: "info" },
  { label: "Warn", value: "warn" },
  { label: "Error", value: "error" },
];

async function load() {
  const safe = <T>(p: Promise<T>, fallback: T) =>
    p.catch((e) => { console.warn("[remlink] settings:", cleanError(e)); return fallback; });
  const [, b, fp, ks, p, creds, cache] = await Promise.all([
    safe(serversStore.load(), undefined),
    safe(ClientService.Brand(), {}),
    safe(ClientService.TrustedCertFingerprint(), ""),
    safe(ClientService.GetKillSwitch(), false),
    safe(ClientService.GetPreferences(), {}),
    safe(ClientService.GetSavedCredentials(), []),
    safe(ClientService.WebViewCacheSize(), 0),
  ]);
  brand.value = b || {};
  fingerprint.value = fp || "";
  ksOn.value = !!ks;
  prefs.value = p || {};
  savedCreds.value = creds || [];
  cacheSize.value = cache || 0;
}

function setTransport(v: string) {
  const apply = async (reconnect: boolean) => {
    try {
      await ClientService.SetTransport(v);
      prefs.value.transport = v;
      if (reconnect) {
        await ClientService.Reconnect();
        message.success("已按新协议重新连接");
      }
    } catch (e) {
      message.error(cleanError(e));
    }
  };
  if (!conn.connected) {
    void apply(false);
    return;
  }
  dialog.warning({
    title: "切换传输协议",
    content: `切换到${v === "tcp" ? "仅 TCP" : "自动（优先 UDP）"}需要重新建立隧道，是否立即重连？`,
    positiveText: "立即重连",
    negativeText: "仅保存",
    onPositiveClick: () => apply(true),
    onNegativeClick: () => apply(false),
  });
}
async function setAutoConnect(v: boolean) {
  try { await ClientService.SetAutoConnect(v); prefs.value.auto_connect = v; }
  catch (e) { message.error(cleanError(e)); }
}
async function setAutostart(v: boolean) {
  try {
    await ClientService.SetAutostart(v);
    prefs.value.autostart = v;
    if (v) prefs.value.autostart_mode = (await ClientService.GetPreferences()).autostart_mode;
  } catch (e) { message.error(cleanError(e)); }
}
async function setMinimizeToTray(v: boolean) {
  try { await ClientService.SetMinimizeToTray(v); prefs.value.minimize_to_tray = v; }
  catch (e) { message.error(cleanError(e)); }
}
async function setLogLevel(v: string) {
  try { await ClientService.SetLogLevel(v); prefs.value.log_level = v; }
  catch (e) { message.error(cleanError(e)); }
}
async function setRememberLogin(v: boolean) {
  try {
    await ClientService.SetRememberLogin(v);
    prefs.value.remember_login = v;
    savedCreds.value = v ? savedCreds.value : [];
    message.success(v ? "已开启记住账号密码" : "已清除已保存的凭据");
  } catch (e) {
    message.error(cleanError(e));
  }
}

async function clearCred(server: string) {
  try {
    await ClientService.ClearSavedCredential(server);
    savedCreds.value = savedCreds.value.filter((c) => c.server !== server);
    message.success("已清除该凭据");
  } catch (e) {
    message.error(cleanError(e));
  }
}

function clearAllCreds() {
  dialog.warning({
    title: "清除全部登录凭据",
    content: "确定清除所有已保存的账号密码？下次连接需重新输入。",
    positiveText: "清除",
    onPositiveClick: async () => {
      try {
        await ClientService.SetRememberLogin(false);
        prefs.value.remember_login = false;
        savedCreds.value = [];
        message.success("已清除全部凭据");
      } catch (e) {
        message.error(cleanError(e));
      }
    },
  });
}

async function toggleKS(v: boolean) {
  try {
    await ClientService.SetKillSwitch(v);
    ksOn.value = v;
  } catch (e) {
    message.error(cleanError(e));
  }
}

async function connectTo(host: string) {
  try {
    await ClientService.Connect(host);
    message.success("已发起连接");
  } catch (e) {
    message.error(cleanError(e));
  }
}

function remove(host: string) {
  dialog.warning({
    title: "删除服务端",
    content: `确定删除 ${host}？`,
    positiveText: "删除",
    onPositiveClick: async () => {
      try {
        await serversStore.remove(host);
      } catch (e) {
        message.error(cleanError(e));
      }
    },
  });
}

function resetTrust() {
  dialog.warning({
    title: "重置证书信任",
    content: "清除后下次连接将重新信任服务端证书。若指纹异常变更，请先确认服务端身份。",
    positiveText: "重置",
    onPositiveClick: async () => {
      try {
        await ClientService.ResetCertTrust();
        await load();
        message.success("已重置证书信任");
      } catch (e) {
        message.error(cleanError(e));
      }
    },
  });
}

const showLog = ref(false);
const logText = ref("");
async function openLogModal() {
  showLog.value = true;
  try { logText.value = await ClientService.GetLogTail(300); }
  catch (e) { message.error(cleanError(e)); }
}

async function openLog() {
  try { await ClientService.OpenLog(); }
  catch (e) { message.error(cleanError(e)); }
}

function clearWebViewCache() {
  dialog.warning({
    title: "清除 WebView 缓存",
    content: "清除 SSO 登录窗口留下的 cookie 与缓存，下次启动客户端时生效。",
    positiveText: "清除",
    onPositiveClick: async () => {
      try {
        await ClientService.ClearWebViewCache();
        message.success("已标记清除，下次启动客户端时生效");
      } catch (e) {
        message.error(cleanError(e));
      }
    },
  });
}

onMounted(load);
</script>

<style scoped>
.settings {
  max-width: 720px;
}

.set-group {
  margin-bottom: 16px;
}

.set-group-title {
  display: flex;
  align-items: center;
  gap: 7px;
  font-size: 13px;
  font-weight: 650;
  color: var(--text-primary);
  margin: 0 0 10px 2px;
}

.set-group-title::before {
  content: "";
  width: 3px;
  height: 14px;
  border-radius: 2px;
  background: var(--color-primary);
}

.set-card {
  background: var(--panel-bg);
  border: 1px solid var(--panel-border);
  border-radius: 12px;
  backdrop-filter: var(--glass-blur);
  -webkit-backdrop-filter: var(--glass-blur);
  box-shadow: var(--glass-shadow);
  padding: 2px 18px;
}

.set-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 18px;
  padding: 14px 0;
}

.set-row+.set-row {
  border-top: 1px solid var(--border-color-light);
}

.set-info {
  min-width: 0;
}

.set-name {
  font-size: 13.5px;
  font-weight: 500;
  color: var(--text-primary);
}

.set-hint {
  font-size: 11.5px;
  color: var(--text-secondary);
  margin-top: 4px;
  line-height: 1.5;
}

.mono {
  font-family: ui-monospace, "SF Mono", Menlo, monospace;
  overflow-wrap: anywhere;
}

.set-ctl {
  width: 140px;
}

.set-empty {
  font-size: 13px;
  color: var(--text-secondary);
  padding: 16px 0;
}

.cred-list {
  border-top: 1px solid var(--border-color-light);
  padding: 12px 0 4px;
}

.cred-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-size: 12.5px;
  font-weight: 600;
  color: var(--text-secondary);
  margin-bottom: 6px;
}

.cred-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 14px;
  padding: 8px 0;
}

.ver-tag {
  flex: none;
  font-size: 12px;
  font-weight: 600;
  font-family: ui-monospace, "SF Mono", Menlo, monospace;
  color: var(--color-primary);
  background: var(--color-primary-bg);
  padding: 4px 10px;
  border-radius: 8px;
}

.log-toolbar {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
  margin-bottom: 10px;
}

.log-view {
  max-height: 60vh;
  overflow: auto;
  padding: 12px;
  border-radius: 8px;
  background: var(--bg-hover);
  font-size: 11.5px;
  font-family: ui-monospace, "SFMono-Regular", Menlo, monospace;
  line-height: 1.5;
  white-space: pre-wrap;
  word-break: break-all;
  margin: 0;
}
</style>
