<template>
  <div class="panel-scroll overview">
    <!-- ── 认证态：居中认证卡片 ── -->
    <div v-if="auth.visible" class="hero-center">
      <AuthCard />
    </div>

    <!-- ── 已连接：欢迎卡片 + 流量/详情 ── -->
    <div v-else-if="conn.connected" class="dash">
      <div class="identity-bar">
        <div class="id-main">
          <div class="id-greeting">
            <span class="id-wave">👋</span>
            你好，{{ portal.me?.name || portal.me?.username || "用户" }}<span v-if="portal.me?.username"
              class="id-username">（{{ portal.me.username }}）</span>
            <span class="id-live"><i></i>已连接</span>
          </div>
          <div v-if="portal.me" class="id-meta">
            <span class="id-status" :class="statusOk ? 'ok' : 'bad'">
              <svg viewBox="0 0 24 24" width="13" height="13" fill="none" stroke="currentColor" stroke-width="2.2"
                stroke-linecap="round" stroke-linejoin="round">
                <circle cx="12" cy="12" r="9" />
                <path d="M8 12.5l2.5 2.5L16 9.5" />
              </svg>
              {{ statusOk ? "账号正常" : "账号异常" }}
            </span>
            <span class="id-dot">·</span>
            <span class="id-meta-item">
              <svg viewBox="0 0 24 24" width="13" height="13" fill="none" stroke="currentColor" stroke-width="2"
                stroke-linecap="round" stroke-linejoin="round">
                <circle cx="12" cy="12" r="9" />
                <path d="M12 7v5l3 2" />
              </svg>
              {{ expiryText }}
            </span>
            <span class="id-dot">·</span>
            <span class="id-meta-item">
              <svg viewBox="0 0 24 24" width="13" height="13" fill="none" stroke="currentColor" stroke-width="2"
                stroke-linecap="round" stroke-linejoin="round">
                <circle cx="12" cy="8" r="3.5" />
                <path d="M5 20a7 7 0 0 1 14 0" />
              </svg>
              {{ authLabel }}
            </span>
          </div>
          <div v-else class="id-meta">
            <span class="id-meta-item">{{ portal.loading ? "正在获取账户资料…" : "未获取到账户资料，请重新连接后重试" }}</span>
          </div>
        </div>
        <div class="id-stats">
          <div class="id-stat"
            :title="'累计下行 ' + fmtTraffic(stats?.rx_bytes) + ' · 累计上行 ' + fmtTraffic(stats?.tx_bytes)">
            <span>累计流量</span><strong>{{ fmtTraffic(totalBytes) }}</strong>
          </div>
          <div class="id-stat"><span>连接时长</span><strong>{{ fmtDuration(conn.duration) }}</strong></div>
        </div>
        <svg class="id-wave-deco" viewBox="0 0 180 70" preserveAspectRatio="none" aria-hidden="true">
          <path d="M0 60 C50 56 70 30 110 34 S155 12 180 4 L180 70 L0 70Z" fill="var(--deco-wave-soft)" />
        </svg>
      </div>

      <div class="dash-grid">
        <div class="gauge-card">
          <div class="card-head">
            <span class="card-title">实时流量</span>
            <span class="live-tag">实时更新</span>
            <span class="legend"><i class="leg-dot up"></i>上行<i class="leg-dot down"></i>下行</span>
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
        </div>

        <div class="detail-panel">
          <div class="card-head">
            <span class="card-title">
              <span class="dp-ico"><svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor"
                  stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round">
                  <rect x="3" y="4" width="18" height="16" rx="2" />
                  <path d="M7 9h.01M7 13h.01M7 17h.01M12 9h5M12 13h5M12 17h5" />
                </svg></span>
              连接详情
            </span>
            <span v-if="currentPolicyName" class="dp-tag">{{ currentPolicyName }}</span>
          </div>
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
            <div class="detail-row" v-if="stats?.channel">
              <span class="detail-k">数据通道</span>
              <span class="detail-v chan-v">
                <span class="chan-badge">{{ stats.channel }}</span>
                <span v-if="stats.cipher" class="chan-cipher" :title="stats.cipher">{{ stats.cipher }}</span>
              </span>
            </div>
            <div class="detail-row">
              <span class="detail-k">当前策略</span>
              <span class="detail-v">{{ currentPolicyName || "—" }}</span>
            </div>
            <div class="detail-row">
              <span class="detail-k">当前连接的组</span>
              <span class="detail-v">{{ currentGroup || "—" }}</span>
            </div>
          </div>
        </div>
      </div>

      <div class="status-bar">
        <button class="disconnect-btn" @click="conn.disconnect()">
          <svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="2"
            stroke-linecap="round" stroke-linejoin="round">
            <path d="M12 3v8" />
            <path d="M6.3 6.3a8 8 0 1 0 11.4 0" />
          </svg>
          断开连接
        </button>
      </div>
    </div>

    <!-- ── 连接中：旋转光环 ── -->
    <div v-else-if="conn.busy" class="hero-center">
      <div class="spin-ring">
        <div class="spin-track"></div>
        <svg class="spin-ico" viewBox="0 0 24 24" width="32" height="32">
          <path d="M12 3v8m5.66-6.16a8 8 0 1 1-11.32 0" fill="none" stroke="currentColor" stroke-width="2"
            stroke-linecap="round" />
        </svg>
      </div>
      <p class="spin-status">{{ connectingText }}</p>
      <p class="spin-sub">{{ conn.server || '' }}</p>
      <button class="cancel-btn" @click="conn.disconnect()">取消</button>
    </div>

    <!-- ── 未连接：连接主视觉 ── -->
    <ConnectCard v-else :version="version" />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from "vue";
import { ClientService } from "../api/client";
import { useConnectionStore } from "../stores/connection";
import { useAuthStore } from "../stores/auth";
import { usePortalStore } from "../stores/portal";
import { usePolicyStore } from "../stores/policy";
import ConnectCard from "../components/ConnectCard.vue";
import AuthCard from "../components/AuthCard.vue";
import RateChart from "../components/RateChart.vue";

const conn = useConnectionStore();
const auth = useAuthStore();
const portal = usePortalStore();
const policyStore = usePolicyStore();
const stats = computed(() => conn.stats);
const totalBytes = computed(() => (stats.value?.rx_bytes ?? 0) + (stats.value?.tx_bytes ?? 0));
const tunnel = computed(() => conn.tunnel);
const dnsList = computed(() => tunnel.value?.dns || []);
const currentPolicyName = computed(() => policyStore.policy?.policy_name || portal.currentPolicyName || "");
const currentGroup = computed(() => policyStore.policy?.group || portal.currentGroup || "");
const version = ref("");

async function loadStatus() {
  try { version.value = String((await ClientService.Brand()).version || ""); } catch { /* 忽略 */ }
}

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

const connectingText = computed(() => {
  switch (conn.status) {
    case "reconnecting": return "正在重连…";
    case "need_auth": return "等待身份认证…";
    default: return "正在建立安全隧道…";
  }
});

function fmtRate(n: number | undefined): string {
  const v = n ?? 0;
  if (v >= 1024 * 1024) return (v / 1024 / 1024).toFixed(1) + " MB/s";
  if (v >= 1024) return (v / 1024).toFixed(1) + " KB/s";
  return Math.round(v) + " B/s";
}
function fmtTraffic(n: number | undefined): string {
  const v = n ?? 0;
  if (v >= 1024 * 1024 * 1024) return (v / 1024 / 1024 / 1024).toFixed(2) + " GB";
  if (v >= 1024 * 1024) return (v / 1024 / 1024).toFixed(1) + " MB";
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
function refreshPortal() {
  if (conn.connected && !portal.me && !portal.loading) void portal.load();
}
onMounted(() => {
  loadStatus();
  refreshPortal();
  portalRetry = window.setInterval(refreshPortal, 60000);
});
onUnmounted(() => {
  if (portalRetry) window.clearInterval(portalRetry);
});
watch(() => conn.status, loadStatus);
</script>

<style scoped>
.overview {
  display: flex;
  flex-direction: column;
  padding: 14px 24px;
}

.hero-center {
  position: relative;
  z-index: 1;
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 10px;
  min-height: 100%;
}

/* ── 已连接仪表盘 ── */
.dash {
  position: relative;
  z-index: 1;
  flex: 1;
  min-height: 0;
  width: 100%;
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.identity-bar {
  position: relative;
  display: flex;
  align-items: center;
  gap: 16px;
  padding: 14px 20px;
  border-radius: 14px;
  border: 1px solid rgba(140, 180, 240, 0.18);
  background: var(--banner-bg);
  box-shadow: var(--glass-shadow);
  color: #fff;
  overflow: hidden;
}

.identity-bar::after {
  content: "";
  position: absolute;
  inset: 0;
  background: radial-gradient(ellipse 65% 130% at 100% 100%, var(--sidebar-glow) 0%, transparent 72%);
  opacity: 0.5;
  pointer-events: none;
}

.id-main,
.id-stats {
  position: relative;
  z-index: 1;
}

.id-greeting {
  display: flex;
  align-items: center;
  gap: 5px;
  font-size: 19px;
  font-weight: 700;
  line-height: 1.3;
}

.id-wave {
  margin-right: 2px;
}

.id-username {
  font-size: 14px;
  font-weight: 500;
  opacity: 0.85;
}

.id-live {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  margin-left: 8px;
  padding: 2px 9px;
  border-radius: 999px;
  background: rgba(53, 214, 139, 0.16);
  color: #7ff0b4;
  font-size: 11px;
  font-weight: 600;
}

.id-live i {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: #35d68b;
}

.id-meta {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 7px;
  margin-top: 7px;
  font-size: 11.5px;
  color: rgba(255, 255, 255, 0.82);
}

.id-status,
.id-meta-item {
  display: inline-flex;
  align-items: center;
  gap: 4px;
}

.id-status.ok {
  color: #7ff0b4;
}

.id-status.bad {
  color: #ff9a9a;
}

.id-dot {
  opacity: 0.45;
}

.id-stats {
  display: flex;
  margin-left: auto;
}

.id-stat {
  display: flex;
  flex-direction: column;
  gap: 3px;
  padding: 0 12px;
  border-left: 1px solid rgba(255, 255, 255, 0.14);
}

.id-stat span {
  font-size: 10.5px;
  color: rgba(255, 255, 255, 0.7);
  white-space: nowrap;
}

.id-stat strong {
  font-size: 15px;
  font-weight: 700;
  font-variant-numeric: tabular-nums;
  white-space: nowrap;
}

.id-wave-deco {
  position: absolute;
  right: 0;
  bottom: 0;
  width: 180px;
  height: 60px;
  opacity: 0.3;
  pointer-events: none;
}

.dash-grid {
  flex: 1;
  min-height: 0;
  max-height: 360px;
  display: grid;
  grid-template-columns: 300px 1fr;
  gap: 12px;
  align-items: stretch;
}

.gauge-card,
.detail-panel {
  min-width: 0;
  padding: 12px;
  border-radius: 14px;
  border: var(--glass-border);
  background: var(--glass-card);
  backdrop-filter: var(--glass-blur);
  -webkit-backdrop-filter: var(--glass-blur);
  box-shadow: var(--glass-shadow);
}

.gauge-card {
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  gap: 10px;
}

.card-head {
  display: flex;
  align-items: center;
  gap: 8px;
}

.card-title {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  font-size: 14px;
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

.legend {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  margin-left: auto;
  font-size: 10.5px;
  color: var(--text-secondary);
}

.leg-dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
}

.leg-dot.up {
  background: #409EFF;
}

.leg-dot.down {
  background: #22c55e;
  margin-left: 5px;
}

.rate-cards {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 8px;
}

.rate-card {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 6px 8px;
  border-radius: 10px;
  background: var(--state-blue-bg);
}

.rc-ico {
  flex: none;
  width: 22px;
  height: 22px;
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
  font-size: 12.5px;
  font-weight: 750;
  color: var(--text-primary);
  font-variant-numeric: tabular-nums;
  white-space: nowrap;
}

.rc-text small {
  font-size: 10px;
  color: var(--text-secondary);
}

/* ── 连接详情 ── */
.detail-panel {
  display: flex;
  flex-direction: column;
}

.dp-ico {
  width: 26px;
  height: 26px;
  border-radius: 8px;
  display: inline-grid;
  place-items: center;
  background: linear-gradient(145deg, #4aa0ff, #2f74e6);
  color: #fff;
}

.dp-tag {
  margin-left: auto;
  padding: 2px 9px;
  border-radius: 999px;
  background: var(--state-blue-bg);
  color: var(--color-primary);
  font-size: 11px;
  font-weight: 600;
}

.detail-list {
  flex: 1;
  display: flex;
  flex-direction: column;
  justify-content: space-evenly;
  margin-top: 6px;
}

.detail-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 6px;
  padding: 8px 2px;
  border-bottom: 1px solid var(--glass-line);
}

.detail-row:last-child {
  border-bottom: none;
}

.detail-k {
  font-size: 11.5px;
  color: var(--text-secondary);
  flex: none;
}

.detail-v {
  font-size: 12px;
  color: var(--text-primary);
  font-weight: 500;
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

.chan-v {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 6px;
  flex-wrap: nowrap;
}

.chan-badge {
  flex: none;
  font-size: 10.5px;
  font-weight: 650;
  color: var(--color-primary);
}

.chan-cipher {
  flex: none;
  font-size: 10px;
  color: var(--text-secondary);
  white-space: nowrap;
}

/* ── 底部操作 ── */
.status-bar {
  display: flex;
  justify-content: center;
  padding: 2px;
}

.disconnect-btn {
  flex: none;
  padding: 9px 16px;
  border: none;
  border-radius: 10px;
  background: var(--danger-bg);
  color: var(--color-danger);
  font-size: 12.5px;
  font-weight: 650;
  cursor: pointer;
  display: inline-flex;
  align-items: center;
  gap: 6px;
  transition: filter var(--transition-fast);
}

.disconnect-btn:hover {
  filter: brightness(0.96);
}

/* ── 连接中动画 ── */
.spin-ring {
  position: relative;
  width: 112px;
  height: 112px;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  color: var(--color-primary);
}

.spin-track {
  position: absolute;
  inset: 0;
  border-radius: 50%;
  border: 3px solid var(--state-blue-bg);
  border-top-color: var(--color-primary);
  animation: spin 1s linear infinite;
}

@keyframes spin {
  to {
    transform: rotate(360deg);
  }
}

.spin-ico {
  position: relative;
  z-index: 1;
}

.spin-status {
  font-size: 17px;
  font-weight: 700;
  margin-top: 14px;
  color: var(--text-primary);
}

.spin-sub {
  font-size: 12.5px;
  color: var(--text-secondary);
}

.cancel-btn {
  margin-top: 18px;
  padding: 7px 20px;
  border: var(--glass-border);
  color: var(--text-regular);
  border-radius: 8px;
  background: var(--glass-card);
  font-size: 13px;
  font-weight: 500;
  cursor: pointer;
  transition: all var(--transition-fast);
}

.cancel-btn:hover {
  border-color: var(--color-primary);
  color: var(--color-primary);
}
</style>
