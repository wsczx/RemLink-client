<template>
  <div class="more-view">
    <div v-for="group in groups" :key="group.title" class="more-group">
      <p class="group-title">{{ group.title }}</p>
      <div class="group-card">
        <button v-for="item in group.items" :key="item.key" class="more-row" @click="$emit('open', item.key)">
          <span class="row-ico" :class="item.tint" v-html="item.ico"></span>
          <span class="row-label">{{ item.label }}</span>
          <i v-if="item.key === 'notice' && notices.alertCount" class="row-badge">{{
            notices.alertCount > 99 ? '99+' : notices.alertCount
          }}</i>
          <svg class="row-arrow" viewBox="0 0 20 20" width="16" height="16" fill="none" stroke="currentColor"
            stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
            <path d="M7 4l6 6-6 6" />
          </svg>
        </button>
      </div>
    </div>

    <button class="log-row" @click="openLog">
      <span class="row-ico" v-html="I.log"></span>
      <span class="row-label">查看日志</span>
      <svg class="row-arrow" viewBox="0 0 20 20" width="16" height="16" fill="none" stroke="currentColor"
        stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
        <path d="M7 4l6 6-6 6" />
      </svg>
    </button>

    <p v-if="version" class="more-version">RemLink v{{ version }}</p>

    <n-modal v-model:show="showLog" preset="card" title="连接日志" style="width: min(760px, 92vw)">
      <div class="log-toolbar">
        <n-button size="small" tertiary @click="copyLog">复制日志</n-button>
        <n-button size="small" secondary @click="openLog">刷新</n-button>
      </div>
      <pre class="log-view">{{ logText || "暂无日志" }}</pre>
    </n-modal>
  </div>
</template>

<script setup lang="ts">
import { ref } from "vue";
import { NButton, NModal, useMessage } from "naive-ui";
import { useNoticesStore } from "../stores/notices";
import { ClientService, cleanError } from "../api/client";
import { useBackClose } from "../utils/backClose";

defineProps<{ version?: string }>();
defineEmits<{ (e: "open", key: string): void }>();

const notices = useNoticesStore();
const message = useMessage();
const showLog = ref(false);
const logText = ref("");

useBackClose(showLog, () => { showLog.value = false; });

async function openLog() {
  showLog.value = true;
  try {
    logText.value = await ClientService.GetLogTail(300);
  } catch (e) {
    message.error(cleanError(e));
  }
}

async function copyLog() {
  try {
    const text = await ClientService.GetLogTail(300);
    logText.value = text;
    await navigator.clipboard.writeText(text);
    message.success("日志已复制");
  } catch (e) {
    message.error(cleanError(e));
  }
}

const I = {
  account: '<svg viewBox="0 0 24 24" width="19" height="19" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="8" r="4"/><path d="M4 21a8 8 0 0 1 16 0"/></svg>',
  devices: '<svg viewBox="0 0 24 24" width="19" height="19" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><rect x="2.5" y="4" width="14" height="11" rx="1.5"/><path d="M7 19h6M9 15v4"/><rect x="18" y="8" width="4" height="9" rx="1"/></svg>',
  certs: '<svg viewBox="0 0 24 24" width="19" height="19" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="5" width="18" height="14" rx="2"/><path d="M7 10h5M7 14h10"/><circle cx="17" cy="10" r="2"/></svg>',
  notice: '<svg viewBox="0 0 24 24" width="19" height="19" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M6 9a6 6 0 0 1 12 0c0 5 2 6 2 6H4s2-1 2-6Z"/><path d="M10 20a2 2 0 0 0 4 0"/></svg>',
  tools: '<svg viewBox="0 0 24 24" width="19" height="19" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M14.7 6.3a4 4 0 0 0-5.4 5.4L4 17v3h3l5.3-5.3a4 4 0 0 0 5.4-5.4l-2.6 2.6-2-2 2.6-2.6Z"/></svg>',
  settings: '<svg viewBox="0 0 24 24" width="19" height="19" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="3"/><path d="M19.4 15a1.6 1.6 0 0 0 .3 1.8l.1.1a2 2 0 1 1-2.8 2.8l-.1-.1a1.6 1.6 0 0 0-1.8-.3 1.6 1.6 0 0 0-1 1.5V21a2 2 0 1 1-4 0v-.1a1.6 1.6 0 0 0-1-1.5 1.6 1.6 0 0 0-1.8.3l-.1.1a2 2 0 1 1-2.8-2.8l.1-.1a1.6 1.6 0 0 0 .3-1.8 1.6 1.6 0 0 0-1.5-1H3a2 2 0 1 1 0-4h.1a1.6 1.6 0 0 0 1.5-1 1.6 1.6 0 0 0-.3-1.8l-.1-.1a2 2 0 1 1 2.8-2.8l.1.1a1.6 1.6 0 0 0 1.8.3H9a1.6 1.6 0 0 0 1-1.5V3a2 2 0 1 1 4 0v.1a1.6 1.6 0 0 0 1 1.5 1.6 1.6 0 0 0 1.8-.3l.1-.1a2 2 0 1 1 2.8 2.8l-.1.1a1.6 1.6 0 0 0-.3 1.8V9a1.6 1.6 0 0 0 1.5 1H21a2 2 0 1 1 0 4h-.1a1.6 1.6 0 0 0-1.5 1Z"/></svg>',
  log: '<svg viewBox="0 0 24 24" width="19" height="19" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M6 3h9l4 4v14H6z"/><path d="M14 3v5h5M9 12h6M9 16h6"/></svg>',
};

const groups = [
  {
    title: "账户与设备",
    items: [
      { key: "account", label: "账户", ico: I.account, tint: "" },
      { key: "devices", label: "设备", ico: I.devices, tint: "ok" },
      { key: "certs", label: "证书", ico: I.certs, tint: "warn" },
    ],
  },
  {
    title: "控制台",
    items: [
      { key: "notice", label: "通知", ico: I.notice, tint: "danger" },
      { key: "tools", label: "工具", ico: I.tools, tint: "purple" },
      { key: "settings", label: "设置", ico: I.settings, tint: "" },
    ],
  },
];
</script>

<style scoped>
.more-view {
  height: 100%;
  overflow-y: auto;
  padding: 14px 14px 24px;
  background: var(--overview-bg);
}

.group-title {
  margin: 4px 4px 8px;
  font-size: 12px;
  font-weight: 600;
  color: var(--text-secondary);
}

.more-group { margin-bottom: 18px; }

.group-card,
.log-row {
  border: var(--glass-border);
  border-radius: 16px;
  background: var(--glass-card);
  box-shadow: var(--glass-shadow);
  overflow: hidden;
}

.more-row {
  width: 100%;
  min-height: 52px;
  padding: 0 14px;
  border: none;
  border-bottom: 1px solid var(--panel-divider);
  background: transparent;
  display: flex;
  align-items: center;
  gap: 12px;
  cursor: pointer;
  text-align: left;
}

.more-row:last-child { border-bottom: none; }
.more-row:active { background: var(--bg-hover); }

.row-ico {
  flex: none;
  width: 32px;
  height: 32px;
  border-radius: 9px;
  display: grid;
  place-items: center;
  background: var(--state-blue-bg);
  color: var(--color-primary-light, #409eff);
}

.row-ico.ok { background: var(--success-bg); color: var(--color-success); }
.row-ico.warn { background: var(--warning-bg); color: var(--color-warning); }
.row-ico.danger { background: var(--danger-bg); color: var(--color-danger); }
.row-ico.purple { background: rgba(148, 108, 230, 0.14); color: #946ce6; }
html.dark .row-ico.purple { background: rgba(148, 108, 230, 0.2); color: #b18cf2; }

.row-label {
  flex: 1;
  font-size: 14px;
  font-weight: 550;
  color: var(--text-primary);
}

.row-badge {
  min-width: 18px;
  height: 18px;
  padding: 0 5px;
  border-radius: 999px;
  background: #f56c6c;
  color: #fff;
  font-size: 11px;
  font-style: normal;
  line-height: 18px;
  text-align: center;
}

.row-arrow { flex: none; color: var(--text-placeholder); }

.log-row {
  width: 100%;
  min-height: 52px;
  padding: 0 14px;
  display: flex;
  align-items: center;
  gap: 12px;
  cursor: pointer;
  text-align: left;
}

.more-version {
  margin: 18px 0 0;
  text-align: center;
  font-size: 11.5px;
  color: var(--text-placeholder);
}

.log-toolbar { display: flex; justify-content: flex-end; gap: 8px; margin-bottom: 10px; }
.log-view {
  max-height: 60vh;
  overflow: auto;
  margin: 0;
  padding: 12px;
  border-radius: 8px;
  background: var(--bg-tile);
  font-size: 12px;
  line-height: 1.6;
  color: var(--text-regular);
  white-space: pre-wrap;
  word-break: break-all;
}
</style>
