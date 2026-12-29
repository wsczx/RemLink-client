<template>
  <div class="connect-view">
    <div class="hero-head">
      <h1 class="hero-title">准备连接</h1>
      <p class="hero-sub">点击下方按钮，建立安全的 VPN 隧道</p>
    </div>

    <div class="power">
      <button class="power-btn" :title="selected ? '连接 ' + selected : '新增服务器'" @click="onPower">
        <svg viewBox="0 0 24 24" width="30" height="30" fill="none" stroke="currentColor" stroke-width="2.1"
          stroke-linecap="round" stroke-linejoin="round">
          <path d="M12 2.5v8" />
          <path d="M6.4 6.6a8 8 0 1 0 11.2 0" />
        </svg>
      </button>
    </div>

    <div ref="menuWrap" class="gateway-wrap">
      <button class="gateway-card" @click="menuOpen = !menuOpen">
        <span class="gw-ico">
          <svg viewBox="0 0 20 20" width="17" height="17" fill="none" stroke="currentColor" stroke-width="1.7"
            stroke-linecap="round" stroke-linejoin="round">
            <rect x="2.5" y="3.5" width="15" height="6" rx="1.5" />
            <rect x="2.5" y="11.5" width="15" height="5" rx="1.5" />
            <path d="M5.5 6.5h.01M5.5 14h.01" />
          </svg>
        </span>
        <span class="gw-text">
          <span class="gw-name" :class="{ mono: !hasAlias }">{{ currentName }}</span>
          <span class="gw-state"><i class="gw-dot" :class="latency === -1 ? 'bad' : latency === null ? '' : 'ok'"></i>{{
            stateText }}</span>
        </span>
        <svg class="gw-chevron" :class="{ up: menuOpen }" viewBox="0 0 20 20" width="18" height="18" fill="none"
          stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round">
          <path d="M5 8l5 5 5-5" />
        </svg>
      </button>
      <button class="gw-add" title="新增服务器" @click="openAdd">
        <svg viewBox="0 0 20 20" width="18" height="18" fill="none" stroke="currentColor" stroke-width="2"
          stroke-linecap="round">
          <path d="M10 4v12M4 10h12" />
        </svg>
      </button>

      <div v-if="menuOpen" class="server-menu">
        <div class="menu-head">
          <span>选择服务器</span>
          <button @click="openAdd">+ 新增</button>
        </div>
        <button v-for="s in servers.servers" :key="s.host" class="srv-option" :class="{ active: s.host === selected }"
          @click="pick(s.host)">
          <span class="opt-check">
            <svg v-if="s.host === selected" viewBox="0 0 20 20" width="14" height="14" fill="none"
              stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round">
              <path d="M4 10.5l4 4 8-9" />
            </svg>
          </span>
          <span class="opt-text">
            <span class="opt-name">{{ s.name || bare(s.host) }}</span>
            <span class="opt-addr mono">{{ bare(s.host) }}</span>
          </span>
        </button>
        <div v-if="!servers.servers.length" class="menu-empty">暂无服务器，点击「新增」添加</div>
      </div>
    </div>

    <div class="status-chips">
      <span class="schip" :class="gatewayOk ? 'ok' : 'neutral'">
        <svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="2"
          stroke-linecap="round" stroke-linejoin="round">
          <path d="M12 2 4 5.5v6c0 5 3.4 8.4 8 10.5 4.6-2.1 8-5.5 8-10.5v-6L12 2Z" />
          <path d="m9 12 2 2 4-4" />
        </svg>
        {{ gatewayText }}
      </span>
      <span class="schip neutral">
        <svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="2"
          stroke-linecap="round" stroke-linejoin="round">
          <path d="M12 2 4 5.5v6c0 5 3.4 8.4 8 10.5 4.6-2.1 8-5.5 8-10.5v-6L12 2Z" />
        </svg>
        断网保护 {{ killSwitch ? "开启" : "关闭" }}
      </span>
      <span v-if="version" class="schip neutral">
        <svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="2"
          stroke-linecap="round" stroke-linejoin="round">
          <circle cx="12" cy="12" r="9" />
          <path d="M12 11v5M12 8h.01" />
        </svg>
        v{{ version }}
      </span>
    </div>

    <button v-if="hasSavedForSelected" class="other-account" @click="onOtherAccount">用其他账号登录</button>
    <n-alert v-if="conn.error" class="err-alert" type="error" :title="conn.error" closable @close="conn.error = ''" />

    <n-modal v-model:show="addOpen" preset="card" class="add-modal"
      :style="{ width: 'min(400px, 92vw)' }">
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
import { onMounted, onUnmounted, ref, computed, watch } from "vue";
import { NInput, NButton, NAlert, NModal, useMessage } from "naive-ui";
import { ClientService, cleanError } from "../api/client";
import { useConnectionStore } from "../stores/connection";
import { useServersStore } from "../stores/servers";

defineProps<{ killSwitch: boolean; version: string }>();

const conn = useConnectionStore();
const servers = useServersStore();
const message = useMessage();
const selected = ref("");
const addOpen = ref(false);
const menuOpen = ref(false);
const menuWrap = ref<HTMLElement | null>(null);
const newAddr = ref("");
const newName = ref("");
const adding = ref(false);
const savedServers = ref<string[]>([]);
const latency = ref<number | null>(null);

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
  return latency.value >= 0 ? `在线 · 延迟 ${latency.value} ms` : "网关不可达";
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
  if (selected.value) {
    void conn.connect(selected.value);
  } else {
    openAdd();
  }
}

function onOtherAccount() {
  if (selected.value) {
    void conn.connectWithOtherAccount(selected.value);
  }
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

function onDocClick(e: MouseEvent) {
  if (menuWrap.value && !menuWrap.value.contains(e.target as Node)) {
    menuOpen.value = false;
  }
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

onMounted(() => {
  void loadSaved();
  document.addEventListener("click", onDocClick);
});
onUnmounted(() => document.removeEventListener("click", onDocClick));
</script>

<style scoped>
.connect-view {
  position: relative;
  z-index: 1;
  flex: 1;
  width: 100%;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 4px 0 8px;
}

.hero-head {
  width: min(520px, 100%);
}

.hero-title {
  margin: 0;
  font-size: 26px;
  font-weight: 750;
  letter-spacing: -0.5px;
  color: var(--text-primary);
}

.hero-sub {
  margin: 4px 0 0;
  font-size: 13px;
  color: var(--text-secondary);
}

/* ── 连接按钮 ── */
.power {
  position: relative;
  width: 112px;
  height: 112px;
  display: grid;
  place-items: center;
  margin: 4px 0 10px;
}

.power::before,
.power::after {
  content: "";
  position: absolute;
  border-radius: 50%;
  pointer-events: none;
}

.power::before {
  inset: 0;
  border: 1px solid var(--hero-ring);
  background: rgba(255, 255, 255, 0.16);
}

.power::after {
  inset: 10px;
  border: 1px solid var(--hero-ring);
  box-shadow: 0 8px 24px rgba(40, 100, 210, 0.14);
}

.power-btn {
  position: relative;
  z-index: 1;
  width: 78px;
  height: 78px;
  border-radius: 50%;
  border: none;
  background: var(--hero-blue);
  color: #fff;
  box-shadow: 0 10px 28px rgba(30, 100, 220, 0.36), inset 0 2px 0 rgba(255, 255, 255, 0.3);
  display: grid;
  place-items: center;
  cursor: pointer;
  transition: filter var(--transition-fast), transform var(--transition-fast);
}

.power-btn:hover {
  filter: brightness(1.07);
}

.power-btn:active {
  transform: scale(0.97);
}

/* ── 网关卡 ── */
.gateway-wrap {
  position: relative;
  display: flex;
  align-items: stretch;
  gap: 8px;
  width: min(400px, 100%);
}

.gateway-card {
  flex: 1;
  min-width: 0;
  height: 52px;
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 0 14px;
  border: var(--glass-border);
  border-radius: 12px;
  background: var(--glass-card);
  backdrop-filter: var(--glass-blur);
  -webkit-backdrop-filter: var(--glass-blur);
  box-shadow: var(--glass-shadow);
  cursor: pointer;
  text-align: left;
  transition: box-shadow var(--transition-fast);
}

.gateway-card:hover {
  box-shadow: 0 12px 30px rgba(38, 80, 150, 0.14);
}

.gw-ico {
  flex: none;
  width: 32px;
  height: 32px;
  border-radius: 8px;
  display: grid;
  place-items: center;
  background: linear-gradient(145deg, #4aa0ff, #2f74e6);
  color: #fff;
}

.gw-text {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 3px;
}

.mono {
  font-family: ui-monospace, "SF Mono", Menlo, monospace;
}

.gw-name {
  font-size: 13.5px;
  font-weight: 700;
  color: var(--text-primary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.gw-state {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  font-size: 11.5px;
  color: var(--text-secondary);
}

.gw-dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: var(--text-placeholder);
}

.gw-dot.ok {
  background: var(--connected-green);
}

.gw-dot.bad {
  background: var(--color-danger);
}

.gw-chevron {
  flex: none;
  color: var(--text-secondary);
  transition: transform var(--transition-fast);
}

.gw-chevron.up {
  transform: rotate(180deg);
}

.gw-add {
  flex: none;
  width: 44px;
  border: var(--glass-border);
  border-radius: 12px;
  background: var(--glass-card);
  backdrop-filter: var(--glass-blur);
  -webkit-backdrop-filter: var(--glass-blur);
  box-shadow: var(--glass-shadow);
  color: var(--text-regular);
  display: grid;
  place-items: center;
  cursor: pointer;
}

.gw-add:hover {
  color: var(--color-primary);
}

.server-menu {
  position: absolute;
  top: calc(100% + 8px);
  left: 0;
  right: 52px;
  z-index: 20;
  padding: 8px;
  border-radius: 12px;
  border: var(--glass-border);
  background: var(--glass-card);
  backdrop-filter: var(--glass-blur);
  -webkit-backdrop-filter: var(--glass-blur);
  box-shadow: var(--glass-shadow);
  max-height: 240px;
  overflow-y: auto;
}

.menu-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 5px 10px 9px;
  font-size: 12px;
  font-weight: 600;
  color: var(--text-secondary);
  border-bottom: 1px solid var(--glass-line);
  margin-bottom: 6px;
}

.menu-head button {
  border: none;
  border-radius: 6px;
  padding: 3px 9px;
  background: var(--state-blue-bg);
  color: var(--color-primary);
  font-size: 11.5px;
  font-weight: 600;
  cursor: pointer;
}

.srv-option {
  width: 100%;
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 10px;
  border: none;
  border-radius: 9px;
  background: transparent;
  text-align: left;
  cursor: pointer;
}

.srv-option:hover {
  background: var(--bg-hover);
}

.srv-option.active {
  background: var(--state-blue-bg);
}

.opt-check {
  flex: none;
  width: 16px;
  color: var(--color-primary);
}

.opt-text {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
}

.opt-name {
  font-size: 13.5px;
  font-weight: 600;
  color: var(--text-primary);
}

.srv-option.active .opt-name {
  color: var(--color-primary);
}

.opt-addr {
  font-size: 11.5px;
  color: var(--text-secondary);
}

.menu-empty {
  padding: 16px 10px;
  text-align: center;
  font-size: 12px;
  color: var(--text-secondary);
}

/* ── 状态标签 ── */
.status-chips {
  display: flex;
  flex-wrap: wrap;
  justify-content: center;
  gap: 8px;
  margin: 16px 0 4px;
}

.schip {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 5px 11px;
  border-radius: 999px;
  border: 1px solid rgba(140, 175, 225, 0.28);
  background: var(--state-blue-bg);
  font-size: 12px;
  font-weight: 600;
  color: var(--text-regular);
}

.schip.ok {
  background: var(--state-green-bg);
  border-color: transparent;
  color: var(--connected-green);
}

.other-account {
  margin-top: 10px;
  border: none;
  background: transparent;
  color: var(--text-secondary);
  font-size: 12px;
  cursor: pointer;
  text-decoration: underline;
  text-underline-offset: 3px;
}

.other-account:hover {
  color: var(--color-primary);
}

.err-alert {
  width: min(470px, 100%);
  margin-top: 12px;
  border-radius: 8px !important;
}

.field-label {
  display: block;
  font-size: 13px;
  font-weight: 600;
  color: var(--text-regular);
  margin-bottom: 10px;
}

.field-gap {
  margin-top: 16px;
}

.modal-actions {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
  margin-top: 20px;
}
</style>
