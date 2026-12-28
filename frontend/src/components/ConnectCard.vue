<template>
  <div class="connect-view">
    <div class="orb" :class="{ live: !!selected }">
      <div class="orb-halo"></div>
      <svg class="orb-ring" viewBox="0 0 200 200" aria-hidden="true">
        <circle class="ring-track" cx="100" cy="100" r="92" />
        <circle class="ring-arc" cx="100" cy="100" r="92" />
      </svg>
      <button class="orb-btn" :class="{ live: !!selected }" :title="selected ? '连接 ' + selected : '新增服务器'"
        @click="onPower">
        <svg viewBox="0 0 24 24" width="36" height="36" fill="none" stroke="currentColor" stroke-width="2"
          stroke-linecap="round" stroke-linejoin="round">
          <path d="M12 2.5v8" />
          <path d="M6.4 6.6a8 8 0 1 0 11.2 0" />
        </svg>
      </button>
    </div>

    <div class="stage-title">{{ selected ? "准备连接" : "添加第一个网关" }}</div>
    <div class="stage-sub">{{ selected ? "点击上方按钮建立安全隧道" : "输入服务端地址后即可开始接入" }}</div>

    <div ref="menuWrap" class="server-bar-wrap">
      <button class="server-bar" @click="menuOpen = !menuOpen">
        <span class="srv-ico">
          <svg viewBox="0 0 20 20" width="18" height="18" fill="none" stroke="currentColor" stroke-width="1.7"
            stroke-linecap="round" stroke-linejoin="round">
            <rect x="2.5" y="3.5" width="15" height="6" rx="1.5" />
            <rect x="2.5" y="11.5" width="15" height="5" rx="1.5" />
            <path d="M5.5 6.5h.01M5.5 14h.01" />
          </svg>
        </span>
        <span class="srv-text">
          <span class="srv-name">{{ currentName }}</span>
          <span class="srv-addr mono">{{ currentAddr }}</span>
        </span>
        <svg class="srv-chevron" :class="{ up: menuOpen }" viewBox="0 0 20 20" width="16" height="16" fill="none"
          stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
          <path d="M5 8l5 5 5-5" />
        </svg>
      </button>
      <button class="srv-add" title="新增服务器" @click="openAdd">
        <svg viewBox="0 0 20 20" width="16" height="16" fill="none" stroke="currentColor" stroke-width="2"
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

    <div class="meta-chips">
      <span class="mchip">网关 {{ servers.servers.length }}</span>
      <span class="mchip">断网保护 {{ killSwitch ? "开启" : "关闭" }}</span>
      <span v-if="version" class="mchip">v{{ version }}</span>
    </div>

    <button v-if="hasSavedForSelected" class="other-account" @click="onOtherAccount">用其他账号登录</button>
    <n-alert v-if="conn.error" class="err-alert" type="error" :title="conn.error" closable @close="conn.error = ''" />

    <n-modal v-model:show="addOpen" preset="card" title="新增服务器" class="add-modal"
      :style="{ width: 'min(400px, 92vw)' }">
      <label class="field-label">网关地址</label>
      <n-input v-model:value="newAddr" size="large" placeholder="vpn.example.com:443" @keyup.enter="submitAdd" />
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
import { NInput, NButton, NAlert, NModal } from "naive-ui";
import { ClientService } from "../api/client";
import { useConnectionStore } from "../stores/connection";
import { useServersStore } from "../stores/servers";

const conn = useConnectionStore();
const servers = useServersStore();
const selected = ref("");
const addOpen = ref(false);
const menuOpen = ref(false);
const menuWrap = ref<HTMLElement | null>(null);
const newAddr = ref("");
const adding = ref(false);
const killSwitch = ref(false);
const version = ref("");
const savedServers = ref<string[]>([]);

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

async function loadMeta() {
  try { killSwitch.value = await ClientService.GetKillSwitch(); } catch { /* 忽略 */ }
  try { version.value = String((await ClientService.Brand()).version || ""); } catch { /* 忽略 */ }
}

const hasSavedForSelected = computed(() => !!selected.value && savedServers.value.includes(selected.value));
const currentName = computed(() => {
  const s = servers.servers.find((x) => x.host === selected.value);
  return s?.name || (selected.value ? bare(selected.value) : "选择网关");
});
const currentAddr = computed(() => selected.value ? bare(selected.value) : "尚未添加网关");

watch(
  () => [servers.last, servers.servers] as const,
  () => {
    if (!selected.value || !servers.servers.some((s) => s.host === selected.value)) {
      selected.value = servers.last || servers.servers[0]?.host || "";
    }
  },
  { immediate: true },
);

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
    if (await conn.connect(raw)) {
      addOpen.value = false;
      await servers.load();
    }
  } finally {
    adding.value = false;
  }
}

onMounted(() => {
  void loadSaved();
  void loadMeta();
  document.addEventListener("click", onDocClick);
});
onUnmounted(() => document.removeEventListener("click", onDocClick));
</script>

<style scoped>
.connect-view {
  width: 100%;
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 12px 0 24px;
}

/* ── 中心环形按钮 ── */
.orb {
  position: relative;
  width: 200px;
  height: 200px;
  display: grid;
  place-items: center;
  margin-bottom: 20px;
}

.orb-halo {
  position: absolute;
  width: 190px;
  height: 190px;
  border-radius: 50%;
  background: radial-gradient(circle, var(--canvas-glow) 0%, transparent 68%);
  filter: blur(18px);
  opacity: 0.6;
  transition: opacity var(--transition-normal), transform var(--transition-normal);
}

.orb.live .orb-halo {
  opacity: 1;
  animation: breathe 3.6s ease-in-out infinite;
}

@keyframes breathe {
  0%, 100% { transform: scale(1); opacity: 0.7; }
  50% { transform: scale(1.08); opacity: 1; }
}

.orb-ring {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  transform: rotate(-90deg);
  overflow: visible;
}

.ring-track,
.ring-arc {
  fill: none;
  stroke-width: 2;
}

.ring-track {
  stroke: var(--ring-track);
}

.ring-arc {
  stroke: var(--color-primary);
  stroke-linecap: round;
  stroke-dasharray: 190 578;
  opacity: 0.35;
  transition: opacity var(--transition-normal), stroke-dasharray var(--transition-normal);
}

.orb.live .ring-arc {
  opacity: 0.9;
  stroke-dasharray: 420 578;
  animation: ring-rotate 9s linear infinite;
}

@keyframes ring-rotate {
  from { stroke-dashoffset: 0; }
  to { stroke-dashoffset: -578; }
}

.orb-btn {
  position: relative;
  width: 132px;
  height: 132px;
  border-radius: 50%;
  border: 1px solid var(--panel-border);
  background: linear-gradient(160deg, var(--bg-card) 0%, var(--color-primary-bg) 100%);
  color: var(--text-secondary);
  box-shadow: 0 12px 40px var(--glow-primary), inset 0 0 0 8px var(--bg-main);
  display: grid;
  place-items: center;
  cursor: pointer;
  transition: transform var(--transition-fast), box-shadow var(--transition-fast), color var(--transition-fast);
}

.orb-btn.live {
  color: var(--color-primary);
}

.orb-btn:hover {
  transform: translateY(-3px) scale(1.03);
  box-shadow: 0 18px 52px var(--glow-primary), inset 0 0 0 8px var(--bg-main);
}

.orb-btn:active {
  transform: scale(0.97);
}

.stage-title {
  font-size: 20px;
  font-weight: 700;
  letter-spacing: 0.3px;
  color: var(--text-primary);
}

.stage-sub {
  margin-top: 6px;
  font-size: 12.5px;
  color: var(--text-secondary);
}

/* ── 服务器条 ── */
.server-bar-wrap {
  position: relative;
  display: flex;
  align-items: stretch;
  gap: 8px;
  width: min(380px, 100%);
  margin-top: 28px;
}

.server-bar {
  flex: 1;
  min-width: 0;
  height: 64px;
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 0 14px;
  border: var(--card-border);
  border-radius: 14px;
  background: var(--bg-card);
  box-shadow: var(--card-shadow);
  cursor: pointer;
  text-align: left;
  transition: border-color var(--transition-fast), box-shadow var(--transition-fast);
}

.server-bar:hover {
  border-color: var(--color-primary);
  box-shadow: var(--card-shadow-hover);
}

.srv-ico {
  flex: none;
  width: 36px;
  height: 36px;
  border-radius: 10px;
  display: grid;
  place-items: center;
  background: var(--color-primary-bg);
  color: var(--color-primary);
}

.srv-text {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 3px;
}

.srv-name {
  font-size: 14px;
  font-weight: 650;
  color: var(--text-primary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.mono {
  font-family: ui-monospace, "SF Mono", Menlo, monospace;
}

.srv-addr {
  font-size: 11.5px;
  color: var(--text-secondary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.srv-chevron {
  flex: none;
  color: var(--text-secondary);
  transition: transform var(--transition-fast);
}

.srv-chevron.up {
  transform: rotate(180deg);
}

.srv-add {
  flex: none;
  width: 44px;
  border: var(--card-border);
  border-radius: 12px;
  background: var(--bg-card);
  color: var(--text-regular);
  display: grid;
  place-items: center;
  cursor: pointer;
  transition: color var(--transition-fast), border-color var(--transition-fast);
}

.srv-add:hover {
  color: var(--color-primary);
  border-color: var(--color-primary);
}

.server-menu {
  position: absolute;
  top: calc(100% + 8px);
  left: 0;
  right: 52px;
  z-index: 20;
  padding: 8px;
  border: var(--card-border);
  border-radius: 14px;
  background: var(--bg-card);
  box-shadow: 0 12px 36px rgba(0, 0, 0, 0.16);
  max-height: 280px;
  overflow-y: auto;
}

.menu-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 6px 10px 10px;
  font-size: 12px;
  font-weight: 600;
  color: var(--text-secondary);
  border-bottom: 1px solid var(--border-color-light);
  margin-bottom: 6px;
}

.menu-head button {
  border: none;
  border-radius: 6px;
  padding: 3px 9px;
  background: var(--color-primary-bg);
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
  padding: 9px 10px;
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
  background: var(--color-primary-bg);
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
  padding: 18px 10px;
  text-align: center;
  font-size: 12px;
  color: var(--text-secondary);
}

/* ── 信息胶囊 ── */
.meta-chips {
  display: flex;
  flex-wrap: wrap;
  justify-content: center;
  gap: 8px;
  margin-top: 20px;
}

.mchip {
  padding: 5px 11px;
  border: var(--tile-border);
  border-radius: 999px;
  background: var(--bg-tile);
  color: var(--text-secondary);
  font-size: 11.5px;
  font-weight: 500;
}

.other-account {
  margin-top: 16px;
  border: none;
  background: transparent;
  color: var(--text-secondary);
  font-size: 12px;
  cursor: pointer;
  padding: 2px 6px;
  text-decoration: underline;
  text-underline-offset: 3px;
}

.other-account:hover {
  color: var(--color-primary);
}

.err-alert {
  width: min(380px, 100%);
  margin-top: 16px;
  border-radius: 8px !important;
}

.field-label {
  display: block;
  font-size: 13px;
  font-weight: 600;
  color: var(--text-regular);
  margin-bottom: 10px;
}

.modal-actions {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
  margin-top: 20px;
}
</style>
