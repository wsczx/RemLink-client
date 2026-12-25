<template>
  <n-config-provider :theme="theme" :theme-overrides="overrides">
    <n-message-provider>
      <n-dialog-provider>
        <div class="app-shell">
          <div class="app-body">
            <SideNav v-model:active="active" />
            <main class="app-main">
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
      </n-dialog-provider>
    </n-message-provider>
  </n-config-provider>
</template>

<script setup lang="ts">
import { computed, ref, onMounted, onUnmounted } from "vue";
import { NConfigProvider, NMessageProvider, NDialogProvider } from "naive-ui";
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
import {
  initialTheme, applyTheme, naiveThemeOf, themeOverridesOf,
  type ThemeMode,
} from "./theme/tokens";
import { useConnectionStore } from "./stores/connection";

const active = ref("overview");
const conn = useConnectionStore();
const themeMode = ref<ThemeMode>(initialTheme());
const theme = computed(() => naiveThemeOf(themeMode.value));
const overrides = computed(() => themeOverridesOf(themeMode.value));

function toggleTheme() {
  themeMode.value = themeMode.value === "dark" ? "light" : "dark";
  localStorage.setItem("dark-mode", themeMode.value);
  applyTheme(themeMode.value);
}

let timer: number | undefined;
onMounted(() => {
  timer = window.setInterval(() => {
    void conn.pollStats();
  }, 1000);
});
onUnmounted(() => {
  if (timer) window.clearInterval(timer);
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
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  padding: 22px 28px;
  scrollbar-width: thin;
  scrollbar-color: var(--border-base) transparent;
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
}

.app-main {
  position: relative;
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  background: var(--bg-main);
}
</style>
