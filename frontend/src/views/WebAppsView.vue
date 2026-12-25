<template>
  <section class="view webapps">
    <div class="rl-panel">
      <header class="rl-panel-head">
        <div class="rl-panel-title">
          <span class="rl-panel-ico"><svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor"
              stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round">
              <circle cx="5" cy="12" r="2" />
              <circle cx="19" cy="6" r="2" />
              <circle cx="19" cy="18" r="2" />
              <path d="M7 11l10-4M7 13l10 4" />
            </svg></span>
          WebVPN 应用
          <span v-if="store.apps.length" class="rl-count">{{ store.apps.length }} 个</span>
        </div>
        <RefreshButton :loading="store.loading" @refresh="store.refresh" />
      </header>

      <div v-if="store.apps.length" class="app-grid">
        <article v-for="(app, i) in store.apps" :key="`${app.name}-${app.note}-${i}`" class="app-card" @click="openApp(app)">
          <div class="app-logo" :style="logoStyle(app)">{{ initial(app) }}</div>
          <div class="app-info">
            <div class="app-name">{{ app.note || app.name }}</div>
            <div class="app-host">{{ hostOf(app.url) }}</div>
          </div>
          <svg class="app-go" viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor"
            stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
            <path d="M7 17L17 7M8 7h9v9" />
          </svg>
        </article>
      </div>

      <div v-else class="rl-empty">
        <div class="rl-empty-ico"><svg viewBox="0 0 24 24" width="38" height="38" fill="none" stroke="currentColor"
            stroke-width="1.4" stroke-linecap="round" stroke-linejoin="round">
            <rect x="3" y="3" width="7" height="7" rx="1.5" />
            <rect x="14" y="3" width="7" height="7" rx="1.5" />
            <rect x="3" y="14" width="7" height="7" rx="1.5" />
            <rect x="14" y="14" width="7" height="7" rx="1.5" />
          </svg></div>
        {{ store.loading ? "正在加载应用…" : (conn.connected ? "暂无可用应用" : "未连接网关") }}
        <span class="rl-empty-hint">{{ conn.connected ? "如需开通，请联系管理员分配 WebVPN 权限" : "连接成功后显示本账号已授权的内网应用" }}</span>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { onMounted, onUnmounted, watch } from "vue";
import { useMessage } from "naive-ui";
import { useWebAppsStore } from "../stores/webapps";
import { useConnectionStore } from "../stores/connection";
import { cleanError } from "../api/client";
import RefreshButton from "../components/RefreshButton.vue";

const store = useWebAppsStore();
const conn = useConnectionStore();
const message = useMessage();

function openApp(app: { name: string; note: string; url: string }) {
  if (!app.url) {
    message.warning("该应用未配置访问地址，请联系管理员设置 WebVPN 域名");
    return;
  }
  store.open(app).catch((e) => message.error(cleanError(e)));
}
const palette = ["#409EFF", "#67c23a", "#e6a23c", "#f56c6c", "#909399", "#8b5cf6", "#06b6d4", "#ec4899"];

function hostOf(url: string): string {
  try {
    return new URL(url).host;
  } catch {
    return url || "";
  }
}

function hashOf(app: { name: string; note: string; url: string }): number {
  const s = (app.note || app.name || app.url || "").toLowerCase();
  let h = 0;
  for (let i = 0; i < s.length; i++) h = (h * 31 + s.charCodeAt(i)) >>> 0;
  return h;
}

function initial(app: { name: string; note: string; url: string }): string {
  const s = (app.note || app.name || "?").trim();
  return s ? s[0].toUpperCase() : "?";
}

function logoStyle(app: { name: string; note: string; url: string }) {
  const c = palette[hashOf(app) % palette.length];
  return { background: c + "1f", color: c };
}

let timer: number | undefined;
function stopPoll() {
  if (timer) window.clearInterval(timer);
  timer = undefined;
}
function startPoll() {
  stopPoll();
  if (conn.connected) timer = window.setInterval(() => void store.refresh(), 60000);
}

onMounted(() => { if (conn.connected) { void store.refresh(); startPoll(); } });
onUnmounted(stopPoll);
watch(() => conn.connected, (v) => {
  if (v) startPoll(); else { store.clear(); stopPoll(); }
});
</script>

<style scoped>
.view {
  height: 100%;
  overflow-y: auto;
  padding: 22px 28px;
}

.app-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(186px, 1fr));
  gap: 10px;
}

.app-card {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 11px 12px;
  border: 1px solid var(--border-color-light);
  border-radius: 8px;
  background: var(--bg-card);
  cursor: pointer;
  transition: border-color var(--transition-fast), box-shadow var(--transition-fast), transform var(--transition-fast);
}

.app-card:hover {
  border-color: var(--color-primary);
  box-shadow: var(--card-shadow-hover);
  transform: translateY(-1px);
}

.app-logo {
  width: 34px;
  height: 34px;
  border-radius: 8px;
  flex: none;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 15px;
  font-weight: 700;
}

.app-info {
  flex: 1;
  min-width: 0;
}

.app-name {
  font-size: 13px;
  font-weight: 600;
  color: var(--text-primary);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.app-host {
  font-size: 11px;
  color: var(--text-secondary);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  margin-top: 2px;
}

.app-go {
  flex: none;
  color: var(--color-primary);
  opacity: 0;
  transition: opacity var(--transition-fast);
}

.app-card:hover .app-go {
  opacity: 1;
}
</style>
