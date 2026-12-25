<template>
  <div class="panel-scroll overview">
    <!-- ── 认证态：居中认证卡片 ── -->
    <div v-if="auth.visible" class="hero-center">
      <AuthCard />
    </div>

    <!-- ── 已连接：身份概览 + 环形仪表盘 + 详情 ── -->
    <div v-else-if="conn.connected" class="dash">
      <div v-if="portal.me" class="identity-bar">
        <div class="id-greeting">
          <span class="id-wave">👋</span>
          你好，{{ portal.me.name || portal.me.username }}<span v-if="portal.me.username" class="id-username">({{
            portal.me.username }})</span>
        </div>
        <div class="id-meta">
          <span class="id-status" :class="statusOk ? 'ok' : 'bad'">
            <svg viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="2.2"
              stroke-linecap="round" stroke-linejoin="round">
              <circle cx="12" cy="12" r="9" />
              <path d="M8 12.5l2.5 2.5L16 9.5" />
            </svg>
            {{ statusOk ? "账号正常" : "账号异常" }}
          </span>
          <span class="id-dot">·</span>
          <span class="id-meta-item">
            <svg viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="2"
              stroke-linecap="round" stroke-linejoin="round">
              <circle cx="12" cy="12" r="9" />
              <path d="M12 7v5l3 2" />
            </svg>
            {{ expiryText }}
          </span>
          <span class="id-dot">·</span>
          <span class="id-meta-item">
            <svg viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="2"
              stroke-linecap="round" stroke-linejoin="round">
              <circle cx="12" cy="8" r="3.5" />
              <path d="M5 20a7 7 0 0 1 14 0" />
            </svg>
            {{ authLabel }}
          </span>
        </div>
        <div v-if="(portal.me.groups || []).length" class="id-groups">
          <span v-for="g in portal.me.groups" :key="g" class="id-group">{{ g }}</span>
        </div>
      </div>

      <div class="dash-grid">
        <!-- 左：实时流量 -->
        <div class="gauge-card">
          <div class="gauge-head">
            <span class="gauge-title">实时流量</span>
            <span class="g-pill"><i class="g-dot"></i>已连接</span>
          </div>
          <div class="rate-hero">
            <div class="g-rate">{{ peakRate }}</div>
            <div class="g-rate-sub">实时总速率</div>
          </div>
          <div class="bars">
            <div class="bar-item">
              <div class="bar-top">
                <span class="bar-name"><i class="g-leg-dot down"></i>下行</span>
                <span class="bar-val">{{ fmtRate(downRate) }}</span>
              </div>
              <div class="bar-track">
                <div class="bar-fill down" :style="{ width: downPct + '%' }"></div>
              </div>
            </div>
            <div class="bar-item">
              <div class="bar-top">
                <span class="bar-name"><i class="g-leg-dot up"></i>上行</span>
                <span class="bar-val">{{ fmtRate(upRate) }}</span>
              </div>
              <div class="bar-track">
                <div class="bar-fill up" :style="{ width: upPct + '%' }"></div>
              </div>
            </div>
          </div>
          <div class="total-row">
            <div class="total-item">
              <div class="total-val">{{ fmtTraffic(stats?.rx_bytes) }}</div>
              <div class="total-label">累计下行</div>
            </div>
            <div class="total-item">
              <div class="total-val">{{ fmtTraffic(stats?.tx_bytes) }}</div>
              <div class="total-label">累计上行</div>
            </div>
            <div class="total-item">
              <div class="total-val">{{ fmtDuration(conn.duration) }}</div>
              <div class="total-label">已连接</div>
            </div>
          </div>
          <div class="chips" v-if="chips.length">
            <span v-for="c in chips" :key="c.label" class="chip">
              <span class="chip-k">{{ c.label }}</span>{{ c.value }}
            </span>
          </div>
        </div>

        <!-- 右：连接详情 -->
        <div class="detail-panel">
          <div class="rl-panel-head">
            <div class="rl-panel-title">
              <span class="rl-panel-ico"><svg viewBox="0 0 24 24" width="15" height="15" fill="none"
                  stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round">
                  <rect x="3" y="4" width="18" height="16" rx="2" />
                  <path d="M7 9h.01M7 13h.01M7 17h.01M12 9h5M12 13h5M12 17h5" />
                </svg></span>
              连接详情
            </div>
            <span v-if="currentPolicyName" class="rl-count">{{ currentPolicyName }}</span>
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
                <span v-if="stats.cipher" class="chan-cipher">{{ stats.cipher }}</span>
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

      <button class="disconnect-btn" @click="conn.disconnect()">
        <svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="2"
          stroke-linecap="round" stroke-linejoin="round">
          <path d="M12 3v8" />
          <path d="M6.3 6.3a8 8 0 1 0 11.4 0" />
        </svg>
        断开连接
      </button>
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

    <!-- ── 未连接：电源按钮主视觉 ── -->
    <ConnectCard v-else />
  </div>
</template>

<script setup lang="ts">
import { computed } from "vue";
import { useConnectionStore } from "../stores/connection";
import { useAuthStore } from "../stores/auth";
import { usePortalStore } from "../stores/portal";
import { usePolicyStore } from "../stores/policy";
import ConnectCard from "../components/ConnectCard.vue";
import AuthCard from "../components/AuthCard.vue";

const conn = useConnectionStore();
const auth = useAuthStore();
const portal = usePortalStore();
const policyStore = usePolicyStore();
const stats = computed(() => conn.stats);
const tunnel = computed(() => conn.tunnel);
const dnsList = computed(() => tunnel.value?.dns || []);
const currentPolicyName = computed(() => policyStore.policy?.policy_name || portal.currentPolicyName || "");
const currentGroup = computed(() => policyStore.policy?.group || portal.currentGroup || "");

const statusOk = computed(() => {
  const s = portal.me?.status;
  return s === 1 || s === "1";
});
const expiryText = computed(() => {
  const t = formatTime(portal.me?.limittime);
  return t === "永久" ? "永久有效" : `有效期至 ${t}`;
});
const authLabel = computed(() => {
  const t = portal.me?.type;
  if (!t || t === "local") return "本地用户";
  return `${t} 用户`;
});

const chips = computed(() => {
  const out: Array<{ label: string; value: string }> = [];
  const p = policyStore.policy?.policy;
  if (p) out.push({ label: "模式", value: p.split_dns ? "分流模式" : "全局模式" });
  return out;
});

const connectingText = computed(() => {
  switch (conn.status) {
    case "reconnecting": return "正在重连…";
    case "need_auth": return "等待身份认证…";
    default: return "正在建立安全隧道…";
  }
});

const RATE_MAX = 25 * 1024 * 1024;
const downRate = computed(() => conn.rxRate);
const upRate = computed(() => conn.txRate);
const peakRate = computed(() => fmtRate(Math.max(downRate.value, upRate.value)));
const downPct = computed(() => Math.min(100, (downRate.value / RATE_MAX) * 100));
const upPct = computed(() => Math.min(100, (upRate.value / RATE_MAX) * 100));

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
  if (v >= 1024) return (v / 1024).toFixed(0) + " KB";
  return v + " B";
}
function fmtDuration(s: number): string {
  if (!s) return "0s";
  const h = Math.floor(s / 3600);
  const m = Math.floor((s % 3600) / 60);
  const sec = s % 60;
  if (h) return `${h}h ${m}m`;
  if (m) return `${m}m ${sec}s`;
  return `${sec}s`;
}
function formatTime(raw: unknown): string {
  if (!raw) return "永久";
  const ms = Date.parse(String(raw));
  return Number.isFinite(ms) ? new Date(ms).toLocaleDateString() : "永久";
}
</script>

<style scoped>
.overview {
  display: flex;
  flex-direction: column;
  padding: 16px 28px;
}

.hero-center {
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
  max-width: 900px;
  width: 100%;
  margin: 0 auto;
  display: flex;
  flex-direction: column;
  gap: 14px;
  padding: 4px 0;
}

.dash-grid {
  display: grid;
  grid-template-columns: 270px 1fr;
  gap: 16px;
  align-items: stretch;
}

.identity-bar {
  padding: 16px 22px;
  border-radius: 12px;
  background: var(--banner-bg);
  color: #fff;
  position: relative;
  overflow: hidden;
}

.identity-bar::after {
  content: "";
  position: absolute;
  width: 280px;
  height: 280px;
  border-radius: 50%;
  background: rgba(255, 255, 255, 0.03);
  right: -60px;
  top: -80px;
}

.id-greeting {
  font-size: 20px;
  font-weight: 650;
  line-height: 1.3;
  position: relative;
  z-index: 1;
}

.id-wave {
  margin-right: 4px;
}

.id-username {
  font-weight: 500;
  opacity: 0.9;
}

.id-meta {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
  margin-top: 8px;
  font-size: 12.5px;
  color: rgba(255, 255, 255, 0.88);
  position: relative;
  z-index: 1;
}

.id-status,
.id-meta-item {
  display: inline-flex;
  align-items: center;
  gap: 5px;
}

.id-status.ok {
  color: #95d475;
}

.id-status.bad {
  color: #f98989;
}

.id-dot {
  opacity: 0.45;
}

.id-groups {
  display: flex;
  flex-wrap: wrap;
  gap: 7px;
  margin-top: 10px;
  position: relative;
  z-index: 1;
}

.id-group {
  font-size: 11.5px;
  font-weight: 500;
  padding: 3px 10px;
  border-radius: 6px;
  background: rgba(255, 255, 255, 0.92);
  color: #1b3a6b;
}

/* ── 左：实时流量 ── */
.gauge-card {
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  gap: 10px;
  padding: 16px;
  border-radius: 12px;
  background: var(--panel-bg);
  border: 1px solid var(--panel-border);
}

.gauge-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.gauge-title {
  font-size: 14px;
  font-weight: 650;
  color: var(--text-primary);
}

.g-pill {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 3px 9px;
  border-radius: 999px;
  background: var(--success-bg);
  color: var(--color-success);
  font-size: 11px;
  font-weight: 600;
}

.g-dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: var(--color-success);
  box-shadow: 0 0 7px var(--glow-success);
  animation: pulse 1.8s ease-in-out infinite;
}

@keyframes pulse {

  0%,
  100% {
    opacity: 1
  }

  50% {
    opacity: 0.45
  }
}

.rate-hero {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 3px;
  padding: 14px 0 8px;
}

.g-rate {
  font-size: 28px;
  font-weight: 800;
  color: var(--text-primary);
  letter-spacing: -0.5px;
  font-variant-numeric: tabular-nums;
}

.g-rate-sub {
  font-size: 11px;
  color: var(--text-secondary);
}

.bars {
  display: flex;
  flex-direction: column;
  gap: 12px;
  width: 100%;
}

.bar-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 5px;
}

.bar-name {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  font-size: 12px;
  color: var(--text-secondary);
}

.bar-val {
  font-size: 12px;
  color: var(--text-primary);
  font-weight: 600;
  font-variant-numeric: tabular-nums;
}

.g-leg-dot {
  width: 8px;
  height: 8px;
  border-radius: 3px;
}

.g-leg-dot.down {
  background: #38bdf8;
}

.g-leg-dot.up {
  background: #a78bfa;
}

.bar-track {
  height: 7px;
  border-radius: 999px;
  background: var(--border-color-light);
  overflow: hidden;
}

.bar-fill {
  height: 100%;
  border-radius: 999px;
  transition: width 0.5s ease;
}

.bar-fill.down {
  background: linear-gradient(90deg, #38bdf8, #409EFF);
}

.bar-fill.up {
  background: linear-gradient(90deg, #a78bfa, #c084fc);
}

.total-row {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 6px;
  width: 100%;
}

.total-item {
  background: var(--bg-card);
  border: var(--tile-border);
  border-radius: 8px;
  padding: 9px 4px;
  text-align: center;
}

.total-val {
  font-size: 14px;
  font-weight: 700;
  color: var(--text-primary);
  font-variant-numeric: tabular-nums;
}

.total-label {
  font-size: 10.5px;
  color: var(--text-secondary);
  margin-top: 3px;
}

.chips {
  display: flex;
  flex-wrap: wrap;
  justify-content: center;
  gap: 8px;
}

.chip {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 5px 11px;
  border-radius: 8px;
  background: var(--color-primary-bg);
  color: var(--color-primary);
  font-size: 12px;
  font-weight: 500;
}

.chip-k {
  opacity: 0.75;
}

/* ── 右：连接详情 ── */
.detail-panel {
  display: flex;
  flex-direction: column;
  padding: 16px 20px 18px;
  border-radius: 12px;
  background: var(--panel-bg);
  border: 1px solid var(--panel-border);
}

.detail-panel .rl-panel-head {
  padding-bottom: 12px;
  margin-bottom: 0;
}

.detail-list {
  flex: 1;
  display: flex;
  flex-direction: column;
  justify-content: space-evenly;
}

.detail-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  padding: 11px 2px;
  border-bottom: 1px solid var(--panel-divider);
}

.detail-row:last-child {
  border-bottom: none;
}

.detail-k {
  font-size: 12.5px;
  color: var(--text-secondary);
  flex: none;
}

.detail-v {
  font-size: 13px;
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
  gap: 6px;
}

.dns-item {
  font-size: 12px;
  color: var(--text-primary);
  background: var(--bg-card);
  border: var(--tile-border);
  padding: 2px 8px;
  border-radius: 6px;
}

.chan-v {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 8px;
  flex-wrap: wrap;
}

.chan-badge {
  display: inline-block;
  font-size: 11px;
  font-weight: 600;
  color: var(--color-primary);
  background: var(--color-primary-bg);
  padding: 2px 8px;
  border-radius: 6px;
}

.chan-cipher {
  font-size: 11px;
  color: var(--text-secondary);
  overflow-wrap: anywhere;
}

.disconnect-btn {
  align-self: center;
  padding: 8px 22px;
  border: 1px solid transparent;
  border-radius: 8px;
  background: var(--danger-bg);
  color: var(--color-danger);
  font-size: 13px;
  font-weight: 600;
  cursor: pointer;
  transition: all var(--transition-fast);
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 7px;
}

.disconnect-btn:hover {
  border-color: var(--color-danger);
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
  color: var(--color-warning);
}

.spin-track {
  position: absolute;
  inset: 0;
  border-radius: 50%;
  border: 3px solid var(--warning-bg);
  border-top-color: var(--color-warning);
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
  border: var(--card-border);
  color: var(--text-regular);
  border-radius: 8px;
  background: var(--bg-card);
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
