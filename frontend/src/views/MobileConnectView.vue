<template>
  <div class="connect-screen">
    <div class="connect-glow"></div>

    <div class="connect-brand">
      <svg viewBox="0 0 64 64" width="30" height="30" aria-label="RemLink">
        <defs>
          <linearGradient id="m-logo-grad" x1="0" y1="0" x2="1" y2="1">
            <stop offset="0%" stop-color="#409EFF" />
            <stop offset="100%" stop-color="#2f7fe0" />
          </linearGradient>
        </defs>
        <rect x="2" y="2" width="60" height="60" rx="15" fill="url(#m-logo-grad)" />
        <path d="M14 40 L30 24 L38 32" fill="none" stroke="#F0F9FF" stroke-width="5" stroke-linecap="round"
          stroke-linejoin="round" />
        <path d="M30 24 L50 24 L42 34" fill="none" stroke="#F0F9FF" stroke-width="5" stroke-linecap="round"
          stroke-linejoin="round" />
        <circle cx="14" cy="40" r="5" fill="#d6ebff" />
        <circle cx="50" cy="24" r="5" fill="#d6ebff" />
        <circle cx="30" cy="24" r="4" fill="#F0F9FF" />
      </svg>
      <span class="brand-name">RemLink</span>
      <button class="brand-theme" :title="themeMode === 'dark' ? '切换浅色模式' : '切换夜间模式'"
        @click="$emit('toggle-theme')">
        <svg v-if="themeMode === 'dark'" viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="currentColor"
          stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round">
          <circle cx="12" cy="12" r="4" />
          <path
            d="M12 2v2M12 20v2M4.9 4.9l1.4 1.4M17.7 17.7l1.4 1.4M2 12h2M20 12h2M4.9 19.1l1.4-1.4M17.7 6.3l1.4-1.4" />
        </svg>
        <svg v-else viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="currentColor" stroke-width="1.9"
          stroke-linecap="round" stroke-linejoin="round">
          <path d="M21 12.8A9 9 0 1 1 11.2 3a7 7 0 0 0 9.8 9.8Z" />
        </svg>
      </button>
      <span v-if="version" class="brand-ver">v{{ version }}</span>
    </div>

    <div class="connect-center">
      <div class="connect-intro">
        <p class="intro-eyebrow">企业级安全远程接入</p>
        <h1 class="intro-title">{{ conn.busy ? connectingText : "准备连接" }}</h1>
        <p class="intro-sub">{{ conn.busy ? "正在建立加密隧道，请稍候" : "选择网关后点击下方按钮建立安全连接" }}</p>
      </div>

      <button class="gateway-card" @click="menuOpen = true">
        <span class="gw-ico">
          <svg viewBox="0 0 20 20" width="19" height="19" fill="none" stroke="currentColor" stroke-width="1.7"
            stroke-linecap="round" stroke-linejoin="round">
            <rect x="2.5" y="3.5" width="15" height="6" rx="1.5" />
            <rect x="2.5" y="11.5" width="15" height="5" rx="1.5" />
            <path d="M5.5 6.5h.01M5.5 14h.01" />
          </svg>
        </span>
        <span class="gw-text">
          <strong :class="{ mono: !hasAlias }">{{ currentName }}</strong>
          <small><i class="gw-dot" :class="latency === null ? '' : latency >= 0 ? 'ok' : 'bad'"></i>{{ stateText }}</small>
        </span>
        <svg class="gw-arrow" viewBox="0 0 20 20" width="18" height="18" fill="none" stroke="currentColor"
          stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
          <path d="M7 4l6 6-6 6" />
        </svg>
      </button>

      <button v-if="!servers.servers.length" class="add-gateway" @click="openAdd">+ 添加网关</button>

      <div class="power-wrap">
        <button class="power-btn" :class="{ busy: conn.busy }" :disabled="conn.busy"
          :title="selected ? '连接 ' + selected : '新增网关'" @click="onPower">
          <span v-if="conn.busy" class="power-spinner"></span>
          <svg v-else viewBox="0 0 24 24" width="34" height="34" fill="none" stroke="currentColor" stroke-width="2.1"
            stroke-linecap="round" stroke-linejoin="round">
            <path d="M12 2.5v8" />
            <path d="M6.4 6.6a8 8 0 1 0 11.2 0" />
          </svg>
        </button>
        <span class="power-label">{{ conn.busy ? "连接中…" : selected ? "点击连接" : "添加网关" }}</span>
      </div>

      <div class="status-chips">
        <span class="chip" :class="gatewayOk ? 'ok' : ''">{{ gatewayText }}</span>
        <span class="chip">加密隧道</span>
      </div>

      <button v-if="hasSavedForSelected && !conn.busy" class="other-account" @click="onOtherAccount">
        用其他账号登录
      </button>
      <n-alert v-if="conn.error" class="err-alert" type="error" :title="conn.error" closable
        @close="conn.error = ''" />
    </div>

    <p class="connect-foot">安全连接 · 保护每一次访问</p>

    <div v-if="menuOpen" class="sheet-mask" @click="menuOpen = false">
      <div class="sheet" @click.stop>
        <div class="sheet-head">
          <strong>选择网关</strong>
          <button @click="menuOpen = false">关闭</button>
        </div>
        <button v-for="s in servers.servers" :key="s.host" class="sheet-item"
          :class="{ active: s.host === selected }" @click="pick(s.host)">
          <span class="sheet-check">
            <svg v-if="s.host === selected" viewBox="0 0 20 20" width="14" height="14" fill="none"
              stroke="currentColor" stroke-width="2.3" stroke-linecap="round" stroke-linejoin="round">
              <path d="M4 10.5l4 4 8-9" />
            </svg>
          </span>
          <span class="sheet-text">
            <strong>{{ s.name || bare(s.host) }}</strong>
            <small class="mono">{{ bare(s.host) }}</small>
          </span>
        </button>
        <p v-if="!servers.servers.length" class="sheet-empty">暂无网关</p>
        <button class="sheet-add" @click="openAdd">+ 新增网关</button>
      </div>
    </div>

    <n-modal v-model:show="addOpen" preset="card" class="add-modal" :style="{ width: 'min(400px, 92vw)' }">
      <label class="field-label">服务器地址</label>
      <n-input v-model:value="newAddr" size="large" placeholder="vpn.example.com:443" @keyup.enter="submitAdd" />
      <label class="field-label field-gap">别名（可选）</label>
      <n-input v-model:value="newName" size="large" placeholder="例如：公司主网关" @keyup.enter="submitAdd" />
      <div class="modal-actions">
        <n-button @click="addOpen = false">取消</n-button>
        <n-button type="primary" :disabled="!newAddr.trim()" :loading="adding" @click="submitAdd">
          连接并保存
        </n-button>
      </div>
    </n-modal>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref, computed, watch } from "vue";
import { NInput, NButton, NAlert, NModal, useMessage } from "naive-ui";
import { ClientService, cleanError } from "../api/client";
import { useConnectionStore } from "../stores/connection";
import { useServersStore } from "../stores/servers";
import { useBackClose } from "../utils/backClose";

defineProps<{ version?: string; themeMode?: "dark" | "light" }>();
defineEmits<{ (e: "toggle-theme"): void }>();

const conn = useConnectionStore();
const servers = useServersStore();
const message = useMessage();
const selected = ref("");
const addOpen = ref(false);
const menuOpen = ref(false);
const newAddr = ref("");
const newName = ref("");
const adding = ref(false);
const savedServers = ref<string[]>([]);
const latency = ref<number | null>(null);

useBackClose(menuOpen, () => { menuOpen.value = false; });
useBackClose(addOpen, () => { addOpen.value = false; });

function bare(host: string): string {
  return (host || "").replace(/^https?:\/\//, "");
}

async function loadSaved() {
  try {
    const list = await ClientService.GetSavedCredentials();
    savedServers.value = (list || []).map((c) => c.server);
  } catch {
    savedServers.value = [];
  }
}

async function probe() {
  const host = selected.value;
  if (!host) {
    latency.value = null;
    return;
  }
  latency.value = null;
  try {
    const r = await ClientService.MeasureLatency([host]);
    const ms = r?.[host];
    latency.value = typeof ms === "number" && ms >= 0 ? ms : -1;
  } catch {
    latency.value = -1;
  }
}

const hasSavedForSelected = computed(() => !!selected.value && savedServers.value.includes(selected.value));
const currentServer = computed(() => servers.servers.find((s) => s.host === selected.value));
const currentAddr = computed(() => selected.value ? bare(selected.value) : "尚未添加网关");
const currentName = computed(() => currentServer.value?.name || currentAddr.value);
const hasAlias = computed(() => !!currentServer.value?.name);
const gatewayOk = computed(() => latency.value !== null && latency.value >= 0);
const gatewayText = computed(() => {
  if (!selected.value) return "暂无网关";
  if (latency.value === null) return "检测中";
  return latency.value >= 0 ? "网关正常" : "网关异常";
});
const stateText = computed(() => {
  if (!selected.value) return "尚未添加网关";
  if (latency.value === null) return "正在探测";
  return latency.value >= 0 ? `在线 · ${latency.value} ms` : "网关不可达";
});
const connectingText = computed(() => {
  switch (conn.status) {
    case "reconnecting": return "正在重连…";
    case "need_auth": return "等待身份认证…";
    default: return "正在连接…";
  }
});

watch(
  () => [servers.last, servers.servers] as const,
  () => {
    if (!selected.value || !servers.servers.some((s) => s.host === selected.value)) {
      selected.value = servers.last || servers.servers[0]?.host || "";
    }
  },
  { immediate: true },
);
watch(selected, probe, { immediate: true });

function onPower() {
  if (selected.value) void conn.connect(selected.value);
  else openAdd();
}

function onOtherAccount() {
  if (selected.value) void conn.connectWithOtherAccount(selected.value);
}

function pick(host: string) {
  selected.value = host;
  menuOpen.value = false;
}

function openAdd() {
  menuOpen.value = false;
  newAddr.value = "";
  newName.value = "";
  addOpen.value = true;
}

async function submitAdd() {
  const raw = newAddr.value.trim();
  if (!raw) return;
  adding.value = true;
  try {
    await ClientService.AddServer(raw, newName.value.trim());
    if (await conn.connect(raw)) {
      addOpen.value = false;
      await servers.load();
    }
  } catch (e) {
    message.error(cleanError(e));
  } finally {
    adding.value = false;
  }
}

onMounted(() => void loadSaved());
</script>

<style scoped>
.connect-screen {
  position: relative;
  height: 100%;
  display: flex;
  flex-direction: column;
  padding: calc(16px + env(safe-area-inset-top)) 20px calc(16px + env(safe-area-inset-bottom));
  background: var(--overview-bg);
  overflow-y: auto;
}

.connect-glow {
  position: absolute;
  top: -80px;
  left: 50%;
  width: 380px;
  height: 380px;
  transform: translateX(-50%);
  border-radius: 50%;
  background: radial-gradient(circle, var(--glow-primary) 0%, transparent 68%);
  opacity: 0.45;
  pointer-events: none;
}

.connect-brand {
  position: relative;
  z-index: 1;
  display: flex;
  align-items: center;
  gap: 9px;
}

.brand-name {
  font-size: 17px;
  font-weight: 750;
  color: var(--text-primary);
}

.brand-theme {
  width: 34px;
  height: 34px;
  margin-left: auto;
  border: var(--tile-border);
  border-radius: 10px;
  background: var(--glass-card);
  color: var(--text-regular);
  display: grid;
  place-items: center;
  cursor: pointer;
}

.brand-theme:active {
  background: var(--bg-hover);
}

.brand-ver {
  font-size: 11px;
  color: var(--text-secondary);
  padding: 3px 8px;
  border-radius: 999px;
  background: var(--bg-card);
  border: var(--tile-border);
}

.connect-center {
  position: relative;
  z-index: 1;
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 18px;
  padding: 18px 0;
}

.connect-intro {
  text-align: center;
}

.intro-eyebrow {
  margin: 0 0 6px;
  font-size: 12px;
  font-weight: 600;
  letter-spacing: 1px;
  color: var(--color-primary-light, #409eff);
}

.intro-title {
  margin: 0;
  font-size: 27px;
  font-weight: 750;
  letter-spacing: -0.5px;
  color: var(--text-primary);
}

.intro-sub {
  margin: 7px 0 0;
  font-size: 13px;
  color: var(--text-secondary);
}

.gateway-card {
  width: 100%;
  min-height: 64px;
  padding: 11px 14px;
  border: var(--glass-border);
  border-radius: 14px;
  background: var(--glass-card);
  box-shadow: var(--glass-shadow);
  backdrop-filter: var(--glass-blur);
  -webkit-backdrop-filter: var(--glass-blur);
  display: flex;
  align-items: center;
  gap: 12px;
  cursor: pointer;
  text-align: left;
}

.gw-ico {
  flex: none;
  width: 38px;
  height: 38px;
  border-radius: 10px;
  display: grid;
  place-items: center;
  background: var(--state-blue-bg);
  color: var(--color-primary-light, #409eff);
}

.gw-text {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 3px;
}

.gw-text strong {
  font-size: 15px;
  font-weight: 650;
  color: var(--text-primary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.gw-text small {
  display: flex;
  align-items: center;
  gap: 5px;
  font-size: 12px;
  color: var(--text-secondary);
}

.gw-dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: var(--text-placeholder);
}

.gw-dot.ok { background: var(--connected-green); }
.gw-dot.bad { background: #f56c6c; }
.gw-arrow { flex: none; color: var(--text-placeholder); }
.mono { font-family: ui-monospace, SFMono-Regular, Menlo, monospace; }

.add-gateway {
  margin-top: -6px;
  border: none;
  background: transparent;
  color: var(--color-primary-light, #409eff);
  font-size: 13px;
  font-weight: 600;
  cursor: pointer;
}

.power-wrap {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 10px;
  margin: 4px 0;
}

.power-btn {
  position: relative;
  width: 94px;
  height: 94px;
  border: 5px solid var(--hero-ring);
  border-radius: 50%;
  background: var(--hero-blue);
  color: #fff;
  box-shadow: 0 14px 34px rgba(30, 100, 220, 0.36), inset 0 2px 0 rgba(255, 255, 255, 0.3);
  display: grid;
  place-items: center;
  cursor: pointer;
}

.power-btn:active:not(:disabled) { transform: scale(0.96); }
.power-btn.busy { opacity: 0.85; cursor: default; }

.power-spinner {
  width: 32px;
  height: 32px;
  border: 3px solid rgba(255, 255, 255, 0.35);
  border-top-color: #fff;
  border-radius: 50%;
  animation: spin 0.9s linear infinite;
}

@keyframes spin { to { transform: rotate(360deg); } }

.power-label {
  font-size: 13px;
  font-weight: 600;
  color: var(--text-regular);
}

.status-chips {
  display: flex;
  gap: 8px;
}

.chip {
  padding: 5px 12px;
  border-radius: 999px;
  font-size: 11.5px;
  font-weight: 600;
  background: var(--state-blue-bg);
  color: var(--text-regular);
}

.chip.ok {
  background: var(--state-green-bg);
  color: var(--connected-green);
}

.other-account {
  border: none;
  background: transparent;
  color: var(--color-primary-light, #409eff);
  font-size: 12.5px;
  cursor: pointer;
}

.err-alert {
  width: 100%;
}

.connect-foot {
  position: relative;
  z-index: 1;
  margin: 0;
  text-align: center;
  font-size: 11.5px;
  color: var(--text-placeholder);
}

.sheet-mask {
  position: fixed;
  inset: 0;
  z-index: 20;
  background: var(--modal-mask);
  display: flex;
  align-items: flex-end;
}

.sheet {
  width: 100%;
  max-height: 72vh;
  overflow-y: auto;
  padding: 16px 16px calc(16px + env(safe-area-inset-bottom));
  border-radius: 18px 18px 0 0;
  background: var(--panel-bg);
  box-shadow: var(--modal-shadow);
}

.sheet-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 12px;
  color: var(--text-primary);
}

.sheet-head button {
  border: none;
  background: transparent;
  color: var(--color-primary-light, #409eff);
  font-size: 13px;
  cursor: pointer;
}

.sheet-item {
  width: 100%;
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 12px 10px;
  border: none;
  border-bottom: 1px solid var(--panel-divider);
  background: transparent;
  cursor: pointer;
  text-align: left;
}

.sheet-item.active { background: var(--state-blue-bg); border-radius: 10px; }

.sheet-check {
  flex: none;
  width: 18px;
  height: 18px;
  border: 1.5px solid var(--border-base);
  border-radius: 50%;
  display: grid;
  place-items: center;
  color: var(--color-primary-light, #409eff);
}

.sheet-item.active .sheet-check { border-color: var(--color-primary-light, #409eff); }

.sheet-text {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
}

.sheet-text strong { font-size: 14px; color: var(--text-primary); }
.sheet-text small { font-size: 11.5px; color: var(--text-secondary); }
.sheet-empty { text-align: center; color: var(--text-secondary); font-size: 13px; padding: 20px 0; }

.sheet-add {
  width: 100%;
  margin-top: 14px;
  padding: 12px;
  border: 1px dashed var(--color-primary-light, #409eff);
  border-radius: 10px;
  background: transparent;
  color: var(--color-primary-light, #409eff);
  font-size: 14px;
  font-weight: 600;
  cursor: pointer;
}

.field-label { display: block; font-size: 12.5px; color: var(--text-regular); margin-bottom: 6px; }
.field-gap { margin-top: 14px; }
.modal-actions { display: flex; justify-content: flex-end; gap: 10px; margin-top: 20px; }
</style>
