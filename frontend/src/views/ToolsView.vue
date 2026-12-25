<template>
  <section class="view tools">
    <div class="rl-panel tools-panel">
      <header class="rl-panel-head">
        <div class="rl-panel-title">
          <span class="rl-panel-ico"><svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor"
              stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round">
              <path d="M14.7 6.3a4 4 0 0 0-5.4 5.4L4 17v3h3l5.3-5.3a4 4 0 0 0 5.4-5.4l-2.6 2.6-2-2 2.6-2.6Z" />
            </svg></span>
          工具箱
        </div>
        <RefreshButton :loading="infoLoading" title="刷新本机信息" @refresh="loadInfo" />
      </header>

      <div class="tool-grid">
        <div class="tool-section span-full">
          <div class="sec-head">
            <span class="sec-title">本机信息</span>
            <div class="sec-actions">
              <n-button size="tiny" tertiary :loading="dnsBusy" @click="flushDNS">刷新 DNS</n-button>
              <n-button v-if="isWindows" size="tiny" tertiary :loading="tunBusy" :disabled="conn.connected"
                @click="repairTun">修复网卡</n-button>
            </div>
          </div>
          <div v-if="localInfo" class="info-grid">
            <div class="kv"><span class="k">系统</span><span class="v">{{ localInfo.os_name || localInfo.os }} {{ localInfo.arch }}</span></div>
            <div class="kv"><span class="k">主机名</span><span class="v">{{ localInfo.hostname || "—" }}</span></div>
            <div class="kv"><span class="k">本机 IP</span><span class="v mono">{{ localInfo.local_ip || "—" }}</span></div>
            <div class="kv"><span class="k">默认网关</span><span class="v mono">{{ localInfo.gateway || "—" }}</span></div>
            <div class="kv"><span class="k">客户端版本</span><span class="v">v{{ localInfo.version || "0.1.1" }}</span></div>
          </div>
          <div v-if="localInfo?.interfaces?.length" class="iface-list">
            <div v-for="iface in localInfo.interfaces" :key="iface.name" class="iface-row">
              <span class="iface-name">{{ iface.name }}</span>
              <span class="iface-ips mono">{{ iface.ips?.join(", ") }}</span>
            </div>
          </div>
        </div>

        <div class="tool-section">
          <div class="sec-head">
            <span class="sec-title">网络诊断</span>
            <div class="sec-actions">
              <n-button size="tiny" type="primary" secondary :loading="diagLoading" @click="runDiag">运行诊断</n-button>
              <n-button size="tiny" tertiary :loading="exportBusy" @click="exportReport">导出报告</n-button>
            </div>
          </div>
          <p class="sec-desc">检查网关可达性、延迟、DNS 与分流路由，未连接时也可测本机网络。</p>
          <div v-if="diagResult" class="diag-list">
            <div class="diag-row"><span class="k">隧道状态</span><span class="v"
                :class="diagResult.tunnel ? 'ok' : 'muted'">{{ diagResult.tunnel ? "已建立" : "未连接" }}</span></div>
            <div v-if="diagResult.gw_addr" class="diag-row"><span class="k">网关</span><span
                class="v mono">{{ diagResult.gw_addr }}</span></div>
            <div class="diag-row"><span class="k">网关可达</span><span class="v"
                :class="diagResult.gw_ping ? 'ok' : 'bad'">{{ diagResult.gw_ping ? `正常 · ${diagResult.gw_latency_ms} ms` : "不可达" }}</span></div>
            <div v-if="diagResult.local_gateway" class="diag-row"><span class="k">本机网关</span><span
                class="v mono">{{ diagResult.local_gateway }}</span></div>
            <div v-if="diagResult.vpn_addr" class="diag-row"><span class="k">隧道 IP</span><span
                class="v mono">{{ diagResult.vpn_addr }}{{ diagResult.vpn_addr6 ? " / " + diagResult.vpn_addr6 : "" }}</span></div>
            <div v-if="diagResult.mtu" class="diag-row"><span class="k">MTU</span><span class="v">{{ diagResult.mtu }}</span></div>
            <div v-if="diagResult.dns_server" class="diag-row"><span class="k">DNS 服务器</span><span
                class="v mono">{{ diagResult.dns_server }}</span></div>
            <div class="diag-row"><span class="k">DNS 解析</span><span class="v"
                :class="diagResult.dns ? 'ok' : 'bad'">{{ diagResult.dns ? "正常" : "异常" }}</span></div>
            <div v-if="diagResult.tunnel" class="diag-row"><span class="k">分流路由</span><span class="v">包含 {{ diagResult.routes_include }} · 排除 {{ diagResult.routes_exclude }}</span></div>
          </div>
          <div v-else class="sec-tip">点击「运行诊断」开始检查</div>
          <n-alert v-if="diagError" type="error" :title="diagError" class="diag-alert" />
        </div>

        <div class="tool-section">
          <div class="sec-head">
            <span class="sec-title">接入点测速</span>
            <n-button size="tiny" tertiary :loading="speedBusy" :disabled="!speedTargets.length" @click="measure">
              开始测速
            </n-button>
          </div>
          <p class="sec-desc">对已保存的网关入口测 TCP 握手延迟，辅助挑选最快节点。</p>
          <div v-if="Object.keys(latencies).length" class="speed-list">
            <div v-for="(ms, host) in latencies" :key="host" class="speed-row">
              <span class="mono">{{ host }}</span>
              <span :class="ms < 0 ? 'bad' : ms < 150 ? 'ok' : 'warn'">{{ ms < 0 ? "不可达" : ms + " ms" }}</span>
            </div>
          </div>
          <div v-else class="sec-tip">暂无已保存入口，在概览页连接后自动保存</div>
        </div>

        <div v-if="portal.quickLinks.length" class="tool-section span-full">
          <div class="sec-head"><span class="sec-title">快捷链接</span></div>
          <div class="link-list">
            <a v-for="l in portal.quickLinks" :key="l.url" class="quick-link" :href="l.url" target="_blank"
              rel="noopener noreferrer">
              <span>{{ l.icon || "↗" }}</span><span>{{ l.label }}</span>
            </a>
          </div>
        </div>
      </div>

      <div v-if="portal.clientGuide.length" class="tool-section guide-section">
        <div class="sec-head"><span class="sec-title">客户端连接指引</span></div>
        <n-tabs type="line" animated size="small">
          <n-tab-pane v-for="g in portal.clientGuide" :key="g.name" :name="g.name" :tab="g.name">
            <div v-for="(step, i) in g.steps" :key="i" class="guide-step">{{ cleanHtml(step) }}</div>
          </n-tab-pane>
        </n-tabs>
        <div v-if="portal.clientDownloadHtml" class="sec-tip">{{ portal.clientDownloadHtml }}</div>
      </div>

      <KillSwitchCard :on="ksOn" :connected="conn.connected" @change="(v: boolean) => (ksOn = v)" />
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from "vue";
import { NAlert, NButton, NTabs, NTabPane, useMessage } from "naive-ui";
import { useConnectionStore } from "../stores/connection";
import { useServersStore } from "../stores/servers";
import { usePortalStore } from "../stores/portal";
import { ClientService, cleanError } from "../api/client";
import KillSwitchCard from "../components/KillSwitchCard.vue";
import RefreshButton from "../components/RefreshButton.vue";

const conn = useConnectionStore();
const portal = usePortalStore();
const serversStore = useServersStore();
const speedTargets = computed(() => serversStore.servers.map((s) => s.host).filter(Boolean));
const message = useMessage();
const isWindows = navigator.userAgent.toLowerCase().includes("windows");
const ksOn = ref(false);

const localInfo = ref<Record<string, any> | null>(null);
const infoLoading = ref(false);
const dnsBusy = ref(false);
const tunBusy = ref(false);
const diagLoading = ref(false);
const exportBusy = ref(false);
const speedBusy = ref(false);
const diagResult = ref<Record<string, any> | null>(null);
const diagError = ref("");
const latencies = ref<Record<string, number>>({});

function cleanHtml(s: string): string {
  return String(s || "").replace(/<[^>]*>/g, " ").replace(/\s+/g, " ").trim();
}

async function loadInfo() {
  infoLoading.value = true;
  try {
    localInfo.value = await ClientService.LocalInfo();
  } catch (e) {
    message.error(cleanError(e));
  } finally {
    infoLoading.value = false;
  }
}

async function flushDNS() {
  dnsBusy.value = true;
  try {
    await ClientService.FlushDNS();
    message.success("DNS 缓存已刷新");
  } catch (e) {
    message.error(cleanError(e));
  } finally {
    dnsBusy.value = false;
  }
}

async function repairTun() {
  tunBusy.value = true;
  try {
    await ClientService.RepairTun();
    message.success("虚拟网卡已修复，重新连接时生效");
  } catch (e) {
    message.error(cleanError(e));
  } finally {
    tunBusy.value = false;
  }
}

async function runDiag() {
  diagLoading.value = true;
  diagError.value = "";
  try {
    diagResult.value = (await ClientService.RunDiagnostics()) as Record<string, any>;
  } catch (e) {
    diagError.value = cleanError(e);
  } finally {
    diagLoading.value = false;
  }
}

async function exportReport() {
  exportBusy.value = true;
  try {
    const text = await ClientService.ExportDiagnostics();
    const blob = new Blob([text], { type: "text/plain;charset=utf-8" });
    const url = URL.createObjectURL(blob);
    const a = document.createElement("a");
    a.href = url;
    a.download = `remlink-diag-${new Date().toISOString().slice(0, 19).replace(/[:T]/g, "-")}.txt`;
    a.click();
    URL.revokeObjectURL(url);
    message.success("诊断报告已导出");
  } catch (e) {
    message.error(cleanError(e));
  } finally {
    exportBusy.value = false;
  }
}

async function measure() {
  speedBusy.value = true;
  try {
    latencies.value = (await ClientService.MeasureLatency(speedTargets.value)) || {};
  } catch (e) {
    message.error(cleanError(e));
  } finally {
    speedBusy.value = false;
  }
}

onMounted(() => {
  loadInfo();
  void serversStore.load();
  ClientService.GetKillSwitch().then((v) => (ksOn.value = !!v)).catch(() => { });
});
watch(() => conn.connected, (connected) => {
  if (!connected) { ksOn.value = false; latencies.value = {}; }
});
</script>

<style scoped>
.view {
  height: 100%;
  overflow-y: auto;
  padding: 22px 28px;
}

.tools-panel {
  max-width: 760px;
}

.tool-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
}

.tool-section {
  padding: 14px 16px;
  border-radius: 8px;
  background: var(--bg-card);
  border: var(--tile-border);
}

.tool-section.span-full {
  grid-column: 1 / -1;
}

.tool-grid > .tool-section:nth-child(2),
.tool-grid > .tool-section:nth-child(3) {
  min-height: 180px;
}

.guide-section {
  margin-top: 12px;
}

.sec-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
}

.sec-title {
  font-size: 13px;
  font-weight: 600;
  color: var(--text-primary);
}

.sec-actions {
  display: flex;
  gap: 4px;
}

.sec-desc {
  font-size: 11.5px;
  color: var(--text-secondary);
  line-height: 1.6;
  margin: 8px 0 0;
}

.sec-tip {
  font-size: 11.5px;
  color: var(--text-placeholder);
  margin-top: 10px;
}

.info-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 6px 28px;
  margin-top: 12px;
}

.kv,
.diag-row {
  display: flex;
  justify-content: space-between;
  gap: 10px;
  font-size: 12px;
  line-height: 1.5;
}

.k {
  color: var(--text-secondary);
  flex: none;
}

.v {
  color: var(--text-primary);
  text-align: right;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.mono {
  font-family: ui-monospace, "SFMono-Regular", Menlo, monospace;
}

.iface-list {
  margin-top: 10px;
  padding-top: 8px;
  border-top: 1px solid var(--border-color-light);
}

.iface-row {
  display: flex;
  justify-content: space-between;
  gap: 10px;
  font-size: 11px;
  color: var(--text-secondary);
  padding: 3px 0;
}

.iface-name {
  flex: none;
  color: var(--text-regular);
}

.iface-ips {
  text-align: right;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.diag-list {
  margin-top: 10px;
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.diag-alert {
  margin-top: 10px;
}

.ok { color: var(--color-success); }
.bad { color: var(--color-danger); }
.warn { color: var(--color-warning); }
.muted { color: var(--text-placeholder); }

.speed-list {
  margin-top: 10px;
}

.speed-row {
  display: flex;
  justify-content: space-between;
  font-size: 12px;
  padding: 5px 0;
  border-bottom: 1px solid var(--border-color-light);
}

.link-list {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-top: 10px;
}

.quick-link {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 6px 11px;
  border-radius: 6px;
  background: var(--color-primary-bg);
  border: 1px solid var(--panel-border);
  color: var(--color-primary);
  font-size: 12px;
  font-weight: 500;
  text-decoration: none;
}

.quick-link:hover {
  border-color: var(--color-primary);
}

.guide-step {
  font-size: 12px;
  color: var(--text-regular);
  line-height: 1.7;
  padding: 4px 0;
}

:deep(.ks-card) {
  max-width: 760px;
  margin-top: 12px;
}
</style>
