<template>
  <div class="mobile-shell">
    <div v-if="auth.visible" class="mobile-auth">
      <AuthCard />
    </div>

    <template v-else>
      <MobileConnectView v-if="!conn.connected && page === 'overview'" :version="version" :theme-mode="themeMode"
        @toggle-theme="$emit('toggle-theme')" />

      <template v-else>
        <MobileHeader :title="subTitle" :show-back="!!sub" :notice-count="notices.alertCount" :theme-mode="themeMode"
          @back="sub = ''" @notice="sub = 'notice'" @toggle-theme="$emit('toggle-theme')" />

        <main class="mobile-main">
          <MobileOverview v-if="conn.connected && !sub && page === 'overview'" />
          <WebAppsView v-else-if="!sub && page === 'webapps'" />
          <PolicyView v-else-if="!sub && page === 'policy'" />
          <MobileMoreView v-else-if="!sub && page === 'more'" :version="version" @open="openSub" />
          <AccountView v-else-if="sub === 'account'" />
          <DevicesView v-else-if="sub === 'devices'" />
          <NoticesView v-else-if="sub === 'notice'" />
          <CertsView v-else-if="sub === 'certs'" />
          <ToolsView v-else-if="sub === 'tools'" />
          <SettingsView v-else-if="sub === 'settings'" :theme-mode="themeMode" :mobile="true"
            @toggle-theme="$emit('toggle-theme')" @open-certs="sub = 'certs'" />
        </main>
      </template>

      <MobileTabBar :active="page" @select="selectTab" />
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from "vue";
import type { ThemeMode } from "./theme/tokens";
import { ClientService } from "./api/client";
import { useAuthStore } from "./stores/auth";
import { useConnectionStore } from "./stores/connection";
import { useNoticesStore } from "./stores/notices";
import { useBackClose } from "./utils/backClose";
import MobileHeader from "./components/MobileHeader.vue";
import MobileTabBar from "./components/MobileTabBar.vue";
import AuthCard from "./components/AuthCard.vue";
import MobileConnectView from "./views/MobileConnectView.vue";
import MobileOverview from "./views/MobileOverview.vue";
import MobileMoreView from "./views/MobileMoreView.vue";
import WebAppsView from "./views/WebAppsView.vue";
import PolicyView from "./views/PolicyView.vue";
import AccountView from "./views/AccountView.vue";
import DevicesView from "./views/DevicesView.vue";
import NoticesView from "./views/NoticesView.vue";
import CertsView from "./views/CertsView.vue";
import ToolsView from "./views/ToolsView.vue";
import SettingsView from "./views/SettingsView.vue";

const props = defineProps<{ themeMode: ThemeMode }>();
defineEmits<{ (e: "toggle-theme"): void }>();

const auth = useAuthStore();
const conn = useConnectionStore();
const notices = useNoticesStore();
const page = ref<"overview" | "webapps" | "policy" | "more">("overview");
const sub = ref("");
const version = ref("");

useBackClose(computed(() => !!sub.value), () => { sub.value = ""; });

const subTitles: Record<string, string> = {
  account: "账户", devices: "设备", notice: "通知", certs: "证书", tools: "工具", settings: "设置",
};
const subTitle = computed(() => subTitles[sub.value] || "RemLink");

function selectTab(key: string) {
  sub.value = "";
  page.value = key as typeof page.value;
}

function openSub(key: string) {
  sub.value = key;
}

watch(() => conn.connected, (connected) => {
  if (!connected) {
    sub.value = "";
    page.value = "overview";
  }
});

onMounted(async () => {
  try {
    version.value = String((await ClientService.Brand()).version || "");
  } catch {
    version.value = "";
  }
});
</script>

<style scoped>
.mobile-shell {
  display: flex;
  flex-direction: column;
  height: 100%;
  height: 100dvh;
  overflow: hidden;
}

.mobile-auth {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  padding: 24px 18px;
  background: var(--overview-bg);
  display: flex;
  align-items: center;
  justify-content: center;
}

.mobile-auth :deep(.auth-card) {
  width: 100%;
  max-width: 400px;
}

.mobile-main {
  flex: 1;
  min-height: 0;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}
</style>
