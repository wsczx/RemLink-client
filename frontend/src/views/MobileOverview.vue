<template>
  <div class="mobile-dash">
    <!-- ── 欢迎卡片（与桌面端 identity-bar 同风格） ── -->
    <section class="welcome-card">
      <div class="wc-greeting">
        <span class="wc-wave">👋</span>
        你好，{{ portal.me?.name || portal.me?.username || "用户" }}
        <span class="wc-live"><i></i>已连接</span>
      </div>
      <div v-if="portal.me" class="wc-meta">
        <span class="wc-status" :class="statusOk ? 'ok' : 'bad'">
          <svg viewBox="0 0 24 24" width="12" height="12" fill="none" stroke="currentColor" stroke-width="2.2"
            stroke-linecap="round" stroke-linejoin="round">
            <circle cx="12" cy="12" r="9" />
            <path d="M8 12.5l2.5 2.5L16 9.5" />
          </svg>
          {{ statusOk ? "账号正常" : "账号异常" }}
        </span>
        <span class="wc-dot">·</span>
        <span>{{ expiryText }}</span>
        <span class="wc-dot">·</span>
        <span>{{ authLabel }}</span>
      </div>
      <div v-else class="wc-meta">
        <span>{{ portal.loading ? "正在获取账户资料…" : "未获取到账户资料，请重新连接后重试" }}</span>
      </div>
      <div class="wc-stats">
        <div class="wc-stat"><span>累计流量</span><strong>{{ fmtTraffic(totalBytes) }}</strong></div>
        <div class="wc-stat"><span>连接时长</span><strong>{{ fmtDuration(conn.duration) }}</strong></div>
      </div>
      <svg class="wc-wave-deco" viewBox="0 0 180 70" preserveAspectRatio="none" aria-hidden="true">
        <path d="M0 60 C50 56 70 30 110 34 S155 12 180 4 L180 70 L0 70Z" fill="var(--deco-wave-soft)" />
      </svg>
    </section>

    <!-- ── 实时流量 ── -->
    <section class="glass-card traffic-card">
      <div class="card-head">
        <span class="head-title">实时流量</span>
        <span class="live-tag">实时更新</span>
        <button class="detail-link" @click="showDetail = true">
          详细信息
          <svg viewBox="0 0 20 20" width="13" height="13" fill="none" stroke="currentColor" stroke-width="2"
            stroke-linecap="round" stroke-linejoin="round">
            <path d="M7 4l6 6-6 6" />
          </svg>
        </button>
      </div>
      <div class="legend">
        <span><i class="leg-dot up"></i>上行</span>
        <span><i class="leg-dot down"></i>下行</span>
      </div>
      <RateChart :history="conn.rateHistory" />
      <div class="rate-cards">
        <div class="rate-card">
          <span class="rc-ico up">
            <svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="2.2"
              stroke-linecap="round" stroke-linejoin="round">
              <path d="M12 19V5M6 11l6-6 6 6" />
            </svg>
          </span>
          <span class="rc-text"><strong>{{ fmtRate(conn.txRate) }}</strong><small>上行速度</small></span>
        </div>
        <div class="rate-card">
          <span class="rc-ico down">
            <svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="2.2"
              stroke-linecap="round" stroke-linejoin="round">
              <path d="M12 5v14M6 13l6 6 6-6" />
            </svg>
          </span>
          <span class="rc-text"><strong>{{ fmtRate(conn.rxRate) }}</strong><small>下行速度</small></span>
        </div>
      </div>
    </section>

    <!-- ── 断开连接 ── -->
    <button class="disconnect-btn" @click="conn.disconnect()">
      <svg viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="currentColor" stroke-width="2.1"
        stroke-linecap="round" stroke-linejoin="round">
        <path d="M12 3v8" />
        <path d="M6.3 6.3a8 8 0 1 0 11.4 0" />
      </svg>
      断开连接
    </button>

    <!-- ── 连接详情弹窗 ── -->
    <n-modal v-model:show="showDetail" preset="card" title="连接详情" :style="{ width: 'min(420px, 92vw)' }">
      <div class="detail-list">
        <div class="detail-row" v-if="tunnel?.ipv4">
          <span class="detail-k">IPv4 地址</span>
          <span class="detail-v">{{ tunnel.ipv4 }}</span>
        </div>
        <div class="detail-row" v-if="tunnel?.ipv6">
          <span class="detail-k">IPv6 地址</span>
          <span class="detail-v">{{ tunnel.ipv6 }}</span>
        </div>
        <div class="detail-row" v-if="dnsList.length">
          <span class="detail-k">DNS</span>
          <span class="detail-v dns-list">
            <span v-for="d in dnsList" :key="d" class="dns-item">{{ d }}</span>
          </span>
        </div>
        <div class="detail-row" v-if="conn.server">
          <span class="detail-k">网关</span>
          <span class="detail-v">{{ conn.server }}</span>
        </div>
        <div class="detail-row" v-if="stats?.channel">
          <span class="detail-k">数据通道</span>
          <span class="detail-v">{{ stats.channel }}<template v-if="stats.cipher"> · {{ stats.cipher }}</template></span>
        </div>
        <div class="detail-row">
          <span class="detail-k">当前策略</span>
          <span class="detail-v">{{ policyName || "—" }}</span>
        </div>
        <div class="detail-row">
          <span class="detail-k">当前连接的组</span>
          <span class="detail-v">{{ conn.group || "—" }}</span>
        </div>
      </div>
    </n-modal>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from "vue";
import { NModal } from "naive-ui";
import { useConnectionStore } from "../stores/connection";
import { usePortalStore } from "../stores/portal";
import { usePolicyStore } from "../stores/policy";
import RateChart from "../components/RateChart.vue";
import { useBackClose } from "../utils/backClose";

const conn = useConnectionStore();
const portal = usePortalStore();
const policyStore = usePolicyStore();

const showDetail = ref(false);
useBackClose(showDetail, () => { showDetail.value = false; });

const tunnel = computed(() => conn.tunnel);
const stats = computed(() => conn.stats);
const totalBytes = computed(() => (stats.value?.rx_bytes ?? 0) + (stats.value?.tx_bytes ?? 0));
const dnsList = computed(() => tunnel.value?.dns || []);
const policyName = computed(() => policyStore.policy?.policy_name || portal.currentPolicyName || "");

const statusOk = computed(() => {
  const s = portal.me?.status;
  return s === 1 || s === "1";
});
const expiryText = computed(() => {
  const t = formatTime(portal.me?.limittime);
  return t === "永久" ? "永久有效" : `有效期至 ${t}`;
});
const authLabels: Record<string, string> = {
  local: "本地用户", ldap: "LDAP 用户", radius: "RADIUS 用户", wxwork: "企微用户",
  feishu: "飞书用户", dingtalk: "钉钉用户", oidc: "OIDC 用户", external: "外部用户",
};
const authLabel = computed(() => {
  const t = String(portal.me?.type || "local");
  return authLabels[t] || `${t} 用户`;
});

function fmtRate(n: number | undefined): string {
  const v = n ?? 0;
  if (v >= 1024 * 1024) return (v / 1024 / 1024).toFixed(1) + " MB/s";
  if (v >= 1024) return (v / 1024).toFixed(1) + " KB/s";
  return Math.round(v) + " B/s";
}
function fmtTraffic(n: number | undefined): string {
  const v = n ?? 0;
  if (v >= 1024 ** 3) return (v / 1024 ** 3).toFixed(2) + " GB";
  if (v >= 1024 ** 2) return (v / 1024 ** 2).toFixed(1) + " MB";
  if (v >= 1024) return (v / 1024).toFixed(1) + " KB";
  return Math.round(v) + " B";
}
function fmtDuration(s: number): string {
  if (!s) return "00:00:00";
  const h = Math.floor(s / 3600);
  const m = Math.floor((s % 3600) / 60);
  const sec = s % 60;
  return [h, m, sec].map((v) => String(v).padStart(2, "0")).join(":");
}
function formatTime(raw: unknown): string {
  if (!raw) return "永久";
  const ms = Date.parse(String(raw));
  return Number.isFinite(ms) ? new Date(ms).toLocaleDateString() : "永久";
}

let portalRetry: ReturnType<typeof setInterval> | null = null;
onMounted(() => {
  if (conn.connected && !portal.me && !portal.loading) void portal.load();
  portalRetry = window.setInterval(() => {
    if (conn.connected && !portal.me && !portal.loading) void portal.load();
  }, 60000);
});
onUnmounted(() => {
  if (portalRetry) window.clearInterval(portalRetry);
});
</script>

<style scoped>
.mobile-dash {
  height: 100%;
  overflow-y: auto;
  padding: 14px 14px 22px;
  display: flex;
  flex-direction: column;
  gap: 12px;
  background: var(--overview-bg);
}

/* ── 欢迎卡片 ── */
.welcome-card {
  position: relative;
  padding: 16px 18px;
  border-radius: 16px;
  border: 1px solid rgba(140, 180, 240, 0.18);
  background: var(--banner-bg);
  box-shadow: var(--glass-shadow);
  color: #fff;
  overflow: hidden;
}

.welcome-card::after {
  content: "";
  position: absolute;
  inset: 0;
  background: radial-gradient(ellipse 65% 130% at 100% 100%, var(--sidebar-glow) 0%, transparent 72%);
  opacity: 0.5;
  pointer-events: none;
}

.wc-greeting,
.wc-meta,
.wc-stats {
  position: relative;
  z-index: 1;
}

.wc-greeting {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 19px;
  font-weight: 700;
  line-height: 1.3;
  min-width: 0;
}

.wc-wave {
  margin-right: 2px;
}

.wc-live {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  margin-left: auto;
  padding: 3px 10px;
  border-radius: 999px;
  background: rgba(53, 214, 139, 0.16);
  color: #7ff0b4;
  font-size: 11px;
  font-weight: 600;
  flex: none;
}

.wc-live i {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: #35d68b;
}

.wc-meta {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 7px;
  margin-top: 8px;
  font-size: 11.5px;
  color: rgba(255, 255, 255, 0.82);
}

.wc-status {
  display: inline-flex;
  align-items: center;
  gap: 4px;
}

.wc-status.ok { color: #7ff0b4; }
.wc-status.bad { color: #ff9a9a; }
.wc-dot { opacity: 0.45; }

.wc-stats {
  display: flex;
  margin-top: 12px;
}

.wc-stat {
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 3px;
  padding: 8px 12px;
  border-radius: 10px;
  background: rgba(255, 255, 255, 0.08);
}

.wc-stat + .wc-stat {
  margin-left: 10px;
}

.wc-stat span {
  font-size: 10.5px;
  color: rgba(255, 255, 255, 0.72);
  white-space: nowrap;
}

.wc-stat strong {
  font-size: 16px;
  font-weight: 700;
  font-variant-numeric: tabular-nums;
  white-space: nowrap;
}

.wc-wave-deco {
  position: absolute;
  right: 0;
  bottom: 0;
  width: 180px;
  height: 60px;
  opacity: 0.3;
  pointer-events: none;
}

/* ── 实时流量卡 ── */
.glass-card {
  padding: 14px 15px;
  border: var(--glass-border);
  border-radius: 16px;
  background: var(--glass-card);
  box-shadow: var(--glass-shadow);
}

.card-head {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 4px;
}

.head-title {
  font-size: 14.5px;
  font-weight: 700;
  color: var(--text-primary);
}

.live-tag {
  padding: 2px 8px;
  border-radius: 999px;
  background: var(--state-green-bg);
  color: var(--connected-green);
  font-size: 10.5px;
  font-weight: 600;
}

.detail-link {
  margin-left: auto;
  display: inline-flex;
  align-items: center;
  gap: 3px;
  padding: 5px 8px;
  border: none;
  border-radius: 8px;
  background: transparent;
  color: var(--color-primary);
  font-size: 12px;
  font-weight: 600;
  cursor: pointer;
}

.detail-link:active {
  background: var(--state-blue-bg);
}

.legend {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
  font-size: 11px;
  color: var(--text-secondary);
}

.legend span {
  display: inline-flex;
  align-items: center;
  gap: 5px;
}

.leg-dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
}

.leg-dot.up { background: #409eff; }
.leg-dot.down { background: #22c55e; }

.rate-cards {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 8px;
  margin-top: 6px;
}

.rate-card {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 9px 11px;
  border-radius: 11px;
  background: var(--bg-tile);
}

.rc-ico {
  flex: none;
  width: 26px;
  height: 26px;
  border-radius: 50%;
  display: grid;
  place-items: center;
  background: rgba(64, 158, 255, 0.18);
  color: var(--color-primary);
}

.rc-ico.down {
  background: rgba(34, 197, 94, 0.18);
  color: var(--connected-green);
}

.rc-text {
  display: flex;
  flex-direction: column;
  gap: 1px;
  min-width: 0;
}

.rc-text strong {
  font-size: 13.5px;
  font-weight: 750;
  color: var(--text-primary);
  font-variant-numeric: tabular-nums;
  white-space: nowrap;
}

.rc-text small {
  font-size: 10.5px;
  color: var(--text-secondary);
}

/* ── 断开按钮 ── */
.disconnect-btn {
  margin-top: 2px;
  width: 100%;
  height: 54px;
  border: none;
  border-radius: 16px;
  background: var(--danger-bg);
  border: 1px solid rgba(245, 108, 108, 0.3);
  color: var(--color-danger);
  font-size: 15.5px;
  font-weight: 700;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 9px;
  cursor: pointer;
  box-shadow: 0 6px 18px rgba(245, 108, 108, 0.14);
}

.disconnect-btn:active {
  transform: scale(0.98);
  opacity: 0.85;
}

/* ── 详情弹窗 ── */
.detail-list {
  display: flex;
  flex-direction: column;
}

.detail-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding: 10px 2px;
  border-bottom: 1px solid var(--glass-line);
  font-size: 12.5px;
}

.detail-row:last-child {
  border-bottom: none;
}

.detail-k {
  flex: none;
  color: var(--text-secondary);
}

.detail-v {
  font-weight: 550;
  color: var(--text-primary);
  font-family: ui-monospace, "SF Mono", Menlo, monospace;
  text-align: right;
  min-width: 0;
  overflow-wrap: anywhere;
}

.dns-list {
  display: flex;
  flex-wrap: wrap;
  justify-content: flex-end;
  gap: 5px;
}

.dns-item {
  font-size: 11px;
  color: var(--text-primary);
  background: var(--state-blue-bg);
  padding: 2px 7px;
  border-radius: 6px;
}
</style>
