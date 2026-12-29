<template>
  <nav class="sidebar">
    <!-- 品牌（原始官方 Logo） -->
    <div class="brand">
      <div class="brand-icon">
        <svg viewBox="0 0 64 64" width="32" height="32" aria-label="RemLink">
          <defs>
            <linearGradient id="logo-grad" x1="0" y1="0" x2="1" y2="1">
              <stop offset="0%" stop-color="#409EFF" />
              <stop offset="100%" stop-color="#2f7fe0" />
            </linearGradient>
          </defs>
          <rect x="2" y="2" width="60" height="60" rx="15" fill="url(#logo-grad)" />
          <path d="M14 40 L30 24 L38 32" fill="none" stroke="#F0F9FF" stroke-width="5" stroke-linecap="round"
            stroke-linejoin="round" />
          <path d="M30 24 L50 24 L42 34" fill="none" stroke="#F0F9FF" stroke-width="5" stroke-linecap="round"
            stroke-linejoin="round" />
          <circle cx="14" cy="40" r="5" fill="#d6ebff" />
          <circle cx="50" cy="24" r="5" fill="#d6ebff" />
          <circle cx="30" cy="24" r="4" fill="#F0F9FF" />
        </svg>
      </div>
      <div class="brand-name">RemLink</div>
    </div>
    <!-- 导航：固定区域，不随内容拉伸 -->
    <div class="nav-wrap">
      <div v-for="group in navGroups" :key="group.title" class="nav-group">
        <div v-if="group.title" class="nav-group-title">{{ group.title }}</div>
        <button v-for="item in group.items" :key="item.key" class="nav-item"
          :class="{ active: props.active === item.key }" @click="emit('update:active', item.key)">
          <span class="nav-ico" v-html="item.ico"></span>
          <span class="nav-label">{{ item.label }}</span>
          <span v-if="item.key === 'notice' && notices.alertCount" class="nav-badge">{{
            notices.alertCount > 99 ? '99+' : notices.alertCount
            }}</span>
        </button>
      </div>
    </div>

    <div class="side-foot">
      <button class="foot-btn" @click="openLog">
        <span class="nav-ico" v-html="I.log"></span>
        <span>查看日志</span>
      </button>
    </div>

    <n-modal v-model:show="showLog" preset="card" title="连接日志" style="width: min(760px, 90%)">
      <div class="log-toolbar">
        <n-button size="small" secondary @click="openLog">刷新</n-button>
        <n-button size="small" quaternary @click="openLogFile">打开日志文件</n-button>
      </div>
      <pre class="log-view">{{ logText || "暂无日志" }}</pre>
    </n-modal>
  </nav>
</template>

<script setup lang="ts">
import { ref } from "vue";
import { NButton, NModal, useMessage } from "naive-ui";
import { useNoticesStore } from "../stores/notices";
import { ClientService, cleanError } from "../api/client";

const props = defineProps<{ active: string }>();
const emit = defineEmits<{ (e: "update:active", v: string): void }>();

const notices = useNoticesStore();
const message = useMessage();
const showLog = ref(false);
const logText = ref("");

async function openLog() {
  showLog.value = true;
  try { logText.value = await ClientService.GetLogTail(300); }
  catch (e) { message.error(cleanError(e)); }
}
async function openLogFile() {
  try { await ClientService.OpenLog(); }
  catch (e) { message.error(cleanError(e)); }
}

// 精致 SVG 图标（内联，避免外部依赖）
const I = {
  overview:
    '<svg viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M12 21s-7-4.5-7-10a4 4 0 0 1 7-2.6A4 4 0 0 1 19 11c0 5.5-7 10-7 10Z"/><circle cx="12" cy="11" r="1.6" fill="currentColor" stroke="none"/></svg>',
  webapps:
    '<svg viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="3" width="7" height="7" rx="1.5"/><rect x="14" y="3" width="7" height="7" rx="1.5"/><rect x="3" y="14" width="7" height="7" rx="1.5"/><rect x="14" y="14" width="7" height="7" rx="1.5"/></svg>',
  devices:
    '<svg viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><rect x="2.5" y="4" width="14" height="11" rx="1.5"/><path d="M7 19h6M9 15v4"/><rect x="18" y="8" width="4" height="9" rx="1"/></svg>',
  policy:
    '<svg viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M13 2 4 6v6c0 5 3.5 8 9 10 5.5-2 9-5 9-10V6l-9-4Z"/><path d="m9 12 2.5 2.5L15 10"/></svg>',
  notice:
    '<svg viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M6 9a6 6 0 0 1 12 0c0 5 2 6 2 6H4s2-1 2-6Z"/><path d="M10 20a2 2 0 0 0 4 0"/></svg>',
  tools:
    '<svg viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M14.7 6.3a4 4 0 0 0-5.4 5.4L4 17v3h3l5.3-5.3a4 4 0 0 0 5.4-5.4l-2.6 2.6-2-2 2.6-2.6Z"/></svg>',
  account:
    '<svg viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="8" r="4"/><path d="M4 21a8 8 0 0 1 16 0"/></svg>',
  certs:
    '<svg viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="5" width="18" height="14" rx="2"/><path d="M7 10h5M7 14h10"/><circle cx="17" cy="10" r="2"/></svg>',
  settings:
    '<svg viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="3"/><path d="M19.4 15a1.6 1.6 0 0 0 .3 1.8l.1.1a2 2 0 1 1-2.8 2.8l-.1-.1a1.6 1.6 0 0 0-1.8-.3 1.6 1.6 0 0 0-1 1.5V21a2 2 0 1 1-4 0v-.1a1.6 1.6 0 0 0-1-1.5 1.6 1.6 0 0 0-1.8.3l-.1.1a2 2 0 1 1-2.8-2.8l.1-.1a1.6 1.6 0 0 0 .3-1.8 1.6 1.6 0 0 0-1.5-1H3a2 2 0 1 1 0-4h.1a1.6 1.6 0 0 0 1.5-1 1.6 1.6 0 0 0-.3-1.8l-.1-.1a2 2 0 1 1 2.8-2.8l.1.1a1.6 1.6 0 0 0 1.8.3H9a1.6 1.6 0 0 0 1-1.5V3a2 2 0 1 1 4 0v.1a1.6 1.6 0 0 0 1 1.5 1.6 1.6 0 0 0 1.8-.3l.1-.1a2 2 0 1 1 2.8 2.8l-.1.1a1.6 1.6 0 0 0-.3 1.8V9a1.6 1.6 0 0 0 1.5 1H21a2 2 0 1 1 0 4h-.1a1.6 1.6 0 0 0-1.5 1Z"/></svg>',
  log:
    '<svg viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M6 3h9l4 4v14H6z"/><path d="M14 3v5h5M9 12h6M9 16h6"/></svg>',
};

const navGroups = [
  {
    title: "",
    items: [
      { key: "overview", ico: I.overview, label: "概览" },
      { key: "webapps", ico: I.webapps, label: "应用" },
      { key: "devices", ico: I.devices, label: "设备" },
      { key: "account", ico: I.account, label: "账户" },
    ],
  },
  {
    title: "控制台",
    items: [
      { key: "policy", ico: I.policy, label: "策略" },
      { key: "notice", ico: I.notice, label: "通知" },
      { key: "certs", ico: I.certs, label: "证书" },
      { key: "tools", ico: I.tools, label: "工具" },
      { key: "settings", ico: I.settings, label: "设置" },
    ],
  },
];
</script>

<style scoped>
.sidebar {
  position: relative;
  width: var(--sidebar-width);
  height: 100%;
  display: flex;
  flex-direction: column;
  background: var(--sidebar-grad);
  backdrop-filter: blur(12px);
  -webkit-backdrop-filter: blur(12px);
  border-right: 1px solid rgba(140, 180, 240, 0.12);
  flex: none;
  overflow: hidden;
}

.sidebar::after {
  content: "";
  position: absolute;
  left: -70px;
  bottom: -130px;
  width: 300px;
  height: 210px;
  border-radius: 50%;
  background: radial-gradient(ellipse at 50% 50%, var(--sidebar-glow) 0%, transparent 68%);
  pointer-events: none;
}

/* ── 品牌 ── */
.brand {
  display: flex;
  align-items: center;
  gap: 9px;
  height: 62px;
  padding: 0 16px;
  flex: none;
  user-select: none;
}

.brand-icon {
  width: 30px;
  height: 30px;
  flex: none;
}

.brand-name {
  font-size: 15px;
  font-weight: 600;
  letter-spacing: 0.4px;
  color: #fff;
  line-height: 1.2;
}

/* ── 导航区（顶部对齐，不随内容拉伸） ── */
.nav-wrap {
  position: relative;
  z-index: 1;
  flex: 1;
  display: flex;
  flex-direction: column;
  padding: 10px 8px;
  min-height: 0;
  overflow-y: auto;
}

.nav-item {
  display: flex;
  align-items: center;
  gap: 9px;
  width: 100%;
  padding: 0 10px;
  height: 44px;
  border: none;
  border-radius: 8px;
  background: transparent;
  color: var(--sidebar-text);
  font-size: 13.5px;
  font-weight: 500;
  cursor: pointer;
  transition: all var(--transition-fast);
  text-align: left;
  position: relative;
}

.nav-group {
  margin-bottom: 12px;
}

.nav-group-title {
  font-size: 10px;
  font-weight: 600;
  letter-spacing: 1.2px;
  text-transform: uppercase;
  color: var(--sidebar-text);
  opacity: 0.6;
  padding: 4px 10px 7px;
}

.nav-item:hover {
  background: rgba(255, 255, 255, 0.08);
  color: var(--sidebar-text-hover);
}

.nav-item.active {
  background: var(--sidebar-active);
  color: #fff;
  font-weight: 600;
  box-shadow: 0 4px 14px rgba(30, 90, 200, 0.35);
}

.nav-ico {
  width: 20px;
  text-align: center;
  font-size: 14px;
  flex: none;
  opacity: 0.9;
}

.nav-label {
  flex: 1;
}

.nav-badge {
  font-size: 10px;
  min-width: 17px;
  height: 17px;
  padding: 0 5px;
  border-radius: 999px;
  background: var(--color-danger);
  color: #fff;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  font-weight: 700;
}

.side-foot {
  position: relative;
  z-index: 1;
  flex: none;
  padding: 8px 8px 12px;
  border-top: 1px solid rgba(140, 180, 240, 0.12);
}

.foot-btn {
  display: flex;
  align-items: center;
  gap: 9px;
  width: 100%;
  padding: 0 10px;
  height: 38px;
  border: none;
  border-radius: 8px;
  background: transparent;
  color: var(--sidebar-text);
  font-size: 13px;
  cursor: pointer;
  transition: all var(--transition-fast);
}

.foot-btn:hover {
  background: var(--sidebar-bg-hover);
  color: var(--sidebar-text-hover);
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
