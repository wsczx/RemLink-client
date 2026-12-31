<template>
  <section class="view devices">
    <div class="rl-panel">
      <header class="rl-panel-head">
        <div class="rl-panel-title">
          <span class="rl-panel-ico"><svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor"
              stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round">
              <rect x="2.5" y="4" width="14" height="11" rx="1.5" />
              <path d="M7 19h6M9 15v4" />
              <rect x="18" y="8" width="4" height="9" rx="1" />
            </svg></span>
          我的在线设备
          <span v-if="devices.length" class="rl-count ok">{{ devices.length }} 台在线</span>
        </div>
        <RefreshButton :loading="loading" @refresh="load" />
      </header>

      <div v-if="devices.length" class="dev-list">
        <article v-for="d in devices" :key="d.token" class="dev-card">
          <div class="dev-ico" :class="d.transport === 'UDP' ? 'icon-udp' : 'icon-tcp'">
            <svg viewBox="0 0 24 24" width="21" height="21" fill="none" stroke="currentColor" stroke-width="1.7"
              stroke-linecap="round" stroke-linejoin="round">
              <path d="M6.5 18a4.5 4.5 0 0 1-.5-8.97 6 6 0 0 1 11.6-1.4A4 4 0 0 1 18 18H6.5z" />
            </svg>
          </div>
          <div class="dev-meta">
            <div class="dev-name">
              {{ deviceLabel(d) }}
              <svg class="dev-platform" viewBox="0 0 24 24" width="14" height="14" fill="currentColor">
                <rect x="3" y="4" width="18" height="12" rx="1.5" />
                <path d="M2 18h20v2H2z" />
              </svg>
            </div>
            <div class="dev-sub">
              <span class="dev-item" :title="'IP: ' + (d.ip || '')">{{ d.ip || "—" }}</span>
              <span v-if="d.mac_addr" class="dev-sep">·</span>
              <span v-if="d.mac_addr" class="dev-item mono" title="MAC 地址">{{ d.mac_addr }}</span>
              <span class="dev-sep">·</span>
              <span class="dev-item" :title="'远端地址: ' + (d.remote_addr || '')">{{ d.remote_addr || "—" }}</span>
              <span class="dev-sep">·</span>
              <span class="dev-transport" :class="{ udp: d.transport === 'UDP' }">{{ d.transport || "—" }}</span>
            </div>
            <div class="dev-traffic">
              <span class="tf-item" title="实时上行速率">↑ {{ d.bandwidth_up || "0 B/s" }}</span>
              <span class="tf-item" title="实时下行速率">↓ {{ d.bandwidth_down || "0 B/s" }}</span>
              <span class="tf-sep">·</span>
              <span class="tf-item total" title="累计上行">累计 ↑ {{ d.bandwidth_up_all || "0 B" }}</span>
              <span class="tf-item total" title="累计下行">↓ {{ d.bandwidth_down_all || "0 B" }}</span>
            </div>
          </div>
          <div class="dev-actions">
            <div class="dev-duration">{{ deviceDuration(d.last_login) }}</div>
            <n-button size="small" tertiary type="error" :loading="busy === d.token" @click="unbind(d)">
              断开
            </n-button>
          </div>
        </article>
      </div>

      <div v-else class="rl-empty">
        <div class="rl-empty-ico"><svg viewBox="0 0 24 24" width="38" height="38" fill="none" stroke="currentColor"
            stroke-width="1.4" stroke-linecap="round" stroke-linejoin="round">
            <rect x="2.5" y="4" width="14" height="11" rx="1.5" />
            <path d="M7 19h6M9 15v4" />
            <rect x="18" y="8" width="4" height="9" rx="1" />
          </svg></div>
        {{ conn.connected ? (loading ? "正在加载设备…" : "暂无在线设备") : "未连接网关" }}
        <span class="rl-empty-hint">{{ conn.connected ? "本账号的在线会话会在此列出" : "连接成功后显示本账号的在线会话" }}</span>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { onMounted, onUnmounted, ref, watch } from "vue";
import { NButton, useMessage } from "naive-ui";
import { ClientService, cleanError } from "../api/client";
import { useConnectionStore } from "../stores/connection";
import RefreshButton from "../components/RefreshButton.vue";

type Device = Record<string, any>;
const conn = useConnectionStore();
const message = useMessage();
const devices = ref<Device[]>([]);
const loading = ref(false);
const busy = ref("");
let timer: number | undefined;

function deviceLabel(d: Device): string {
  if (d.device_type) return d.platform_version ? `${d.device_type} ${d.platform_version}` : d.device_type;
  if (d.client === "mobile") return "移动设备";
  if (d.client === "pc") return "桌面设备";
  return d.transport === "UDP" ? "DTLS 设备" : "TCP 设备";
}

function deviceDuration(s: string): string {
  if (!s) return "";
  const t = new Date(s.replace(/-/g, "/")).getTime();
  if (isNaN(t)) return "";
  const mins = Math.floor((Date.now() - t) / 60000);
  if (mins < 1) return "刚刚上线";
  if (mins < 60) return `已连接 ${mins} 分钟`;
  const h = Math.floor(mins / 60), m = mins % 60;
  if (h < 24) return `已连接 ${h}h${m ? m + "m" : ""}`;
  const days = Math.floor(h / 24), rh = h % 24;
  return `已连接 ${days}d${rh ? rh + "h" : ""}`;
}

async function load() {
  if (!conn.connected) {
    devices.value = [];
    return;
  }
  loading.value = true;
  try {
    devices.value = (await ClientService.GetDevices()) || [];
  } catch (e) {
    devices.value = [];
    if (conn.connected) message.error(cleanError(e));
  } finally {
    loading.value = false;
  }
}

async function unbind(d: Device) {
  busy.value = d.token;
  try {
    await ClientService.OfflineDevice(d.token);
    message.success("会话已下线");
    await load();
  } catch (e) {
    message.error(cleanError(e));
  } finally {
    busy.value = "";
  }
}

function stopPoll() {
  if (timer) window.clearInterval(timer);
  timer = undefined;
}
function startPoll() {
  stopPoll();
  if (conn.connected) timer = window.setInterval(() => void load(), 30000);
}

onMounted(() => { if (conn.connected) { load(); startPoll(); } });
onUnmounted(stopPoll);
watch(() => conn.connected, (v) => {
  if (v) { load(); startPoll(); } else { devices.value = []; stopPoll(); }
});
</script>

<style scoped>
.view {
  height: 100%;
  overflow-y: auto;
  padding: 22px 28px;
}

.dev-list {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.dev-card {
  display: flex;
  align-items: center;
  gap: 14px;
  padding: 14px 16px;
  border-radius: 8px;
  background: var(--bg-card);
  border: var(--tile-border);
  transition: border-color var(--transition-fast);
}

.dev-card:hover {
  border-color: var(--panel-border);
}

.dev-ico {
  width: 40px;
  height: 40px;
  border-radius: 10px;
  flex: none;
  display: flex;
  align-items: center;
  justify-content: center;
  align-self: center;
}

.icon-udp {
  background: var(--success-bg);
  color: var(--color-success);
}

.icon-tcp {
  background: var(--color-primary-bg);
  color: var(--color-primary);
}

.dev-meta {
  flex: 1;
  min-width: 0;
}

.dev-name {
  font-size: 14px;
  font-weight: 600;
  color: var(--text-primary);
  display: flex;
  align-items: center;
  gap: 6px;
}

.dev-platform {
  color: var(--color-primary);
  flex: none;
}

.dev-sub {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 6px;
  font-size: 12px;
  color: var(--text-secondary);
  margin-top: 5px;
}

.dev-item.mono {
  font-family: ui-monospace, "SFMono-Regular", Menlo, monospace;
}

.dev-sep,
.tf-sep {
  color: var(--text-placeholder);
}

.dev-transport {
  font-size: 11px;
  font-weight: 500;
  padding: 0 6px;
  border-radius: 4px;
  background: var(--info-bg);
  color: var(--text-secondary);
}

.dev-transport.udp {
  background: var(--success-bg);
  color: var(--color-success);
}

.dev-traffic {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 6px;
  font-size: 11.5px;
  color: var(--text-secondary);
  margin-top: 5px;
}

.tf-item.total {
  color: var(--text-placeholder);
}

.dev-actions {
  flex: none;
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  gap: 8px;
}

.dev-duration {
  font-size: 11.5px;
  color: var(--text-secondary);
}
</style>
