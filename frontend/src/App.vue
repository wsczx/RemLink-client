<template>
  <n-config-provider :theme="theme" :theme-overrides="overrides">
    <n-message-provider>
      <n-dialog-provider>
        <MobileLayout v-if="isMobile" :theme-mode="themeMode" @toggle-theme="toggleTheme" />
        <div v-else class="app-shell">
          <div class="app-body">
            <SideNav v-model:active="active" />
            <main class="app-main">
              <svg class="canvas-deco" viewBox="0 0 900 640" preserveAspectRatio="none" aria-hidden="true">
                <defs>
                  <pattern id="canvas-dots" width="8" height="8" patternUnits="userSpaceOnUse">
                    <circle cx="1.6" cy="1.6" r="0.9" fill="var(--deco-dot)" />
                  </pattern>
                  <radialGradient id="dot-fade" cx="50%" cy="50%" r="50%">
                    <stop offset="0%" stop-color="#fff" />
                    <stop offset="55%" stop-color="#fff" stop-opacity="0.65" />
                    <stop offset="100%" stop-color="#fff" stop-opacity="0" />
                  </radialGradient>
                  <mask id="dot-mask">
                    <ellipse cx="730" cy="110" rx="200" ry="145" fill="url(#dot-fade)" />
                  </mask>
                </defs>
                <rect x="530" y="0" width="370" height="260" fill="url(#canvas-dots)" opacity="0.55"
                  mask="url(#dot-mask)" />
                <path d="M0 250 C170 210 300 320 480 270 S740 180 900 220" stroke="var(--deco-wave)"
                  stroke-width="22" fill="none" opacity="0.5" />
                <path d="M0 600 C190 540 400 640 620 590 S810 550 900 570 L900 640 L0 640Z"
                  fill="var(--deco-wave)" opacity="0.55" />
                <path d="M0 620 C210 580 420 650 640 612 S820 585 900 600 L900 640 L0 640Z"
                  fill="var(--deco-wave-soft)" opacity="0.7" />
              </svg>
              <TitleBar :mode="themeMode" @toggle-theme="toggleTheme" />
              <OverviewView v-if="active === 'overview'" />
              <WebAppsView v-else-if="active === 'webapps'" />
              <DevicesView v-else-if="active === 'devices'" />
              <AccountView v-else-if="active === 'account'" />
              <PolicyView v-else-if="active === 'policy'" />
              <NoticesView v-else-if="active === 'notice'" />
              <CertsView v-else-if="active === 'certs'" />
              <ToolsView v-else-if="active === 'tools'" />
              <SettingsView v-else-if="active === 'settings'" :theme-mode="themeMode" @toggle-theme="toggleTheme"
                @open-certs="active = 'certs'" />
            </main>
          </div>
        </div>
        <n-modal :show="!!conn.certMismatch" preset="card" class="cert-modal"
          title="服务端证书与网关地址不一致" :style="{ width: 'min(470px, 92vw)' }"
          @update:show="onCertShow">
          <template v-if="conn.certMismatch">
            <p class="cert-lead">当前网关地址未包含在服务端证书 SAN 中，无法通过标准主机名校验。</p>
            <div class="cert-detail">
              <div><span>网关</span><strong class="mono">{{ conn.certMismatch.host }}</strong></div>
              <div><span>原因</span><strong>{{ conn.certMismatch.reason }}</strong></div>
              <div><span>证书指纹</span><strong class="mono">{{ conn.certMismatch.fingerprint }}</strong></div>
            </div>
            <p class="cert-warn">确认后仅对当前网关固定此证书指纹并继续连接；该网关后续更换证书需在「设置 → 安全 → 服务端证书指纹」重置信任。请核对服务端身份后再继续。</p>
          </template>
          <template #footer>
            <div class="modal-actions">
              <n-button @click="conn.cancelCertMismatch()">取消</n-button>
              <n-button type="primary" @click="conn.acceptCertMismatch()">仍要连接</n-button>
            </div>
          </template>
        </n-modal>
      </n-dialog-provider>
    </n-message-provider>
  </n-config-provider>
</template>

<script setup lang="ts">
import { computed, ref, onMounted, onUnmounted } from "vue";
import { NConfigProvider, NMessageProvider, NDialogProvider, NModal, NButton } from "naive-ui";
import TitleBar from "./components/TitleBar.vue";
import SideNav from "./components/SideNav.vue";
import OverviewView from "./views/OverviewView.vue";
import WebAppsView from "./views/WebAppsView.vue";
import DevicesView from "./views/DevicesView.vue";
import AccountView from "./views/AccountView.vue";
import PolicyView from "./views/PolicyView.vue";
import NoticesView from "./views/NoticesView.vue";
import CertsView from "./views/CertsView.vue";
import ToolsView from "./views/ToolsView.vue";
import SettingsView from "./views/SettingsView.vue";
import MobileLayout from "./MobileLayout.vue";
import { installAndroidBack } from "./utils/backClose";
import {
  initialTheme, applyTheme, naiveThemeOf, themeOverridesOf,
  type ThemeMode,
} from "./theme/tokens";
import { useConnectionStore } from "./stores/connection";
import { usePortalStore } from "./stores/portal";

const active = ref("overview");
const isMobile = ref(false);
const conn = useConnectionStore();
const portal = usePortalStore();

function syncViewport() {
  isMobile.value = window.innerWidth <= 768;
}
const themeMode = ref<ThemeMode>(initialTheme());
const theme = computed(() => naiveThemeOf(themeMode.value));
const overrides = computed(() => themeOverridesOf(themeMode.value));

function toggleTheme() {
  themeMode.value = themeMode.value === "dark" ? "light" : "dark";
  localStorage.setItem("dark-mode", themeMode.value);
  applyTheme(themeMode.value);
}

function onCertShow(show: boolean) {
  if (!show) conn.cancelCertMismatch();
}

let timer: number | undefined;
let portalTimer: number | undefined;
function onVisible() {
  // 冻结期间事件可能被丢弃，回到前台时与后端重新对齐状态
  if (document.visibilityState === "visible") {
    void conn.load();
    void conn.pollStats();
  }
}
onMounted(() => {
  syncViewport();
  installAndroidBack();
  document.addEventListener("visibilitychange", onVisible);
  window.addEventListener("resize", syncViewport);
  timer = window.setInterval(() => {
    void conn.pollStats();
  }, 1000);
  // 门户数据低频对账：令牌被吊销时 401 触发后端自动重建隧道刷新门户 cookie
  portalTimer = window.setInterval(() => {
    if (conn.connected) void portal.load();
  }, 60_000);
});
onUnmounted(() => {
  document.removeEventListener("visibilitychange", onVisible);
  window.removeEventListener("resize", syncViewport);
  if (timer) window.clearInterval(timer);
  if (portalTimer) window.clearInterval(portalTimer);
});
</script>

<style>
html,
body,
#app {
  height: 100%;
  margin: 0;
}

body {
  font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", "PingFang SC",
    "Hiragino Sans GB", "Microsoft YaHei", "Helvetica Neue", Arial, sans-serif;
  background: var(--bg-page);
  color: var(--text-primary);
  overflow: hidden;
  -webkit-font-smoothing: antialiased;
  -moz-osx-font-smoothing: grayscale;
}

/* ── 视图滚动容器（各页面共用） ── */
.panel-scroll {
  position: relative;
  z-index: 1;
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  padding: 18px 24px;
  scrollbar-width: thin;
  scrollbar-color: var(--border-base) transparent;
}

.titlebar {
  position: relative;
  z-index: 1;
}

.panel-scroll::-webkit-scrollbar {
  width: 6px;
}

.panel-scroll::-webkit-scrollbar-track {
  background: transparent;
}

.panel-scroll::-webkit-scrollbar-thumb {
  background: var(--border-base);
  border-radius: 999px;
}

.panel-scroll::-webkit-scrollbar-thumb:hover {
  background: var(--text-placeholder);
}

/* ── 页头（各内容页共用） ── */
.page-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 18px;
}

.page-head h2 {
  font-size: 20px;
  font-weight: 650;
  margin: 0;
  color: var(--text-primary);
}

.page-head p {
  font-size: 12.5px;
  color: var(--text-secondary);
  margin: 4px 0 0;
}

/* ── 卡片统一质感（RemLink 风格） ── */
.panel-scroll .n-card {
  border: var(--card-border);
  border-radius: var(--card-radius);
  box-shadow: var(--card-shadow);
  background: var(--bg-card);
  backdrop-filter: var(--glass-blur);
  -webkit-backdrop-filter: var(--glass-blur);
  transition: box-shadow var(--transition-normal), border-color var(--transition-fast);
}

.panel-scroll .n-card:hover {
  box-shadow: var(--card-shadow-hover);
}

.panel-scroll .n-card+.n-card {
  margin-top: 14px;
}

.panel-scroll .n-card .n-card-header {
  padding: 10px 16px;
  border-bottom: 1px solid var(--border-color-light);
  background: var(--bg-header);
  border-radius: var(--card-radius) var(--card-radius) 0 0;
}

.panel-scroll .n-card .n-card-header__main {
  font-size: 14px;
  font-weight: 650;
}

/* ── 弹窗统一质感（teleport 到 body，不受 .panel-scroll 规则影响） ── */
.n-modal.n-card {
  border: 1px solid var(--panel-border);
  border-radius: 14px;
  background: var(--panel-bg);
  backdrop-filter: var(--glass-blur);
  -webkit-backdrop-filter: var(--glass-blur);
  box-shadow: var(--modal-shadow);
}

.n-modal-mask {
  background-color: var(--modal-mask);
  backdrop-filter: blur(2px);
  -webkit-backdrop-filter: blur(2px);
}

.cert-lead,
.cert-warn {
  margin: 0;
  font-size: 13px;
  line-height: 1.6;
  color: var(--text-regular);
}

.cert-warn {
  margin-top: 12px;
  color: var(--text-secondary);
}

.cert-detail {
  margin-top: 12px;
  padding: 10px 12px;
  border-radius: 10px;
  background: var(--bg-hover);
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.cert-detail div {
  display: flex;
  flex-direction: column;
  gap: 2px;
  font-size: 12px;
}

.cert-detail span {
  color: var(--text-secondary);
}

.cert-detail strong {
  color: var(--text-primary);
  font-weight: 600;
  word-break: break-all;
}

.cert-detail .mono {
  font-family: ui-monospace, "SF Mono", Menlo, monospace;
}

.modal-actions {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
}

</style>

<style scoped>
.app-shell {
  display: flex;
  flex-direction: column;
  height: 100%;
  height: 100dvh;
}

.app-body {
  flex: 1;
  min-height: 0;
  display: flex;
  overflow: hidden;
  background: var(--shell-bg);
}

.app-main {
  position: relative;
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  background: var(--overview-bg);
}

.canvas-deco {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  z-index: 0;
  pointer-events: none;
}

</style>
