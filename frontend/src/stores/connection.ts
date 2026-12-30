import { defineStore } from "pinia";
import { ref, computed } from "vue";
import { ClientService, cleanError, onEvent } from "../api/client";
import { useWebAppsStore } from "./webapps";
import type {
  TunnelInfo,
  TunnelStats,
  ConnStatus,
  AppEvent,
  CertMismatch,
} from "../wailsjs/go/ClientService/models";

export const useConnectionStore = defineStore("connection", () => {
  const status = ref<ConnStatus>("idle");
  const server = ref("");
  const group = ref("");
  const tunnel = ref<TunnelInfo | null>(null);
  const stats = ref<TunnelStats | null>(null);
  const error = ref("");
  const certMismatch = ref<CertMismatch | null>(null);
  const rxRate = ref(0); // 实时下行速率（字节/秒，由两次采样差计算）
  const txRate = ref(0); // 实时上行速率
  const rateHistory = ref<Array<{ rx: number; tx: number }>>([]);

  const connectedAt = ref(0);
  const tick = ref(0); // 每秒自增，驱动时长重算
  let loadSeq = 0;
  let lastStatsAt = 0;
  let polling = false;

  const connected = computed(() => status.value === "connected");
  const busy = computed(() =>
    ["connecting", "reconnecting", "need_auth"].includes(status.value),
  );
  const duration = computed(() => {
    tick.value; // 依赖 tick 触发重算
    return connectedAt.value
      ? Math.floor((Date.now() - connectedAt.value) / 1000)
      : 0;
  });

  function applyEvent(e: AppEvent) {
    if (e.kind === "status" && e.status) {
      status.value = e.status;
      if (e.status === "connected") {
        connectedAt.value = Date.now();
        error.value = "";
        certMismatch.value = null;
        void load();
        useWebAppsStore().refresh();
      }
      if (e.status === "disconnected" || e.status === "error") {
        loadSeq++;
        connectedAt.value = 0;
        lastStatsAt = 0;
        group.value = "";
        tunnel.value = null;
        stats.value = null;
        rxRate.value = 0;
        txRate.value = 0;
        rateHistory.value = [];
        useWebAppsStore().clear();
      }
    }
    if (e.kind === "tunnel" && e.tunnel) tunnel.value = e.tunnel;
    if (e.kind === "error") error.value = e.message || "连接错误";
    if (e.kind === "cert_mismatch") {
      certMismatch.value = e.cert_mismatch || null;
      error.value = "";
    }
  }

  async function load() {
    const seq = ++loadSeq;
    try {
      const st = (await ClientService.GetStatus()) as Record<string, any>;
      if (seq !== loadSeq) return;
      if (st.status) status.value = st.status as ConnStatus;
      server.value = (st.server as string) || "";
      group.value = (st.group as string) || "";
      tunnel.value = (st.tunnel as TunnelInfo) || null;
      error.value = (st.error as string) || "";
      if (
        st.status === "connected" &&
        typeof st.duration_secs === "number" &&
        st.duration_secs > 0
      ) {
        connectedAt.value = Date.now() - (st.duration_secs as number) * 1000;
      }
    } catch (e) {
      console.warn("[remlink] GetStatus:", cleanError(e));
    }
  }

  async function call(action: () => Promise<unknown>): Promise<boolean> {
    try {
      await action();
      return true;
    } catch (e) {
      error.value = cleanError(e);
      console.warn("[remlink] 操作失败:", cleanError(e));
      return false;
    }
  }

  async function connect(raw: string) {
    error.value = "";
    return call(() => ClientService.Connect(raw));
  }

  async function connectWithOtherAccount(raw: string) {
    error.value = "";
    await call(() => ClientService.ConnectWithOtherAccount(raw));
  }

  async function disconnect() {
    certMismatch.value = null;
    await call(() => ClientService.Disconnect());
  }

  function cancelCertMismatch() {
    certMismatch.value = null;
    error.value = "";
  }

  async function acceptCertMismatch() {
    const m = certMismatch.value;
    if (!m) return;
    certMismatch.value = null;
    if (await call(() => ClientService.TrustServerCert(m.host, m.fingerprint))) {
      await connect(m.host);
    }
  }

  async function pollStats() {
    tick.value++;
    if (!connected.value) {
      stats.value = null;
      rxRate.value = 0;
      txRate.value = 0;
      rateHistory.value = [];
      lastStatsAt = 0;
      return;
    }
    if (polling) return;
    polling = true;
    try {
      const prev = stats.value;
      const prevAt = lastStatsAt;
      const now = Date.now();
      const next = await ClientService.GetStats();
      if (!connected.value) return;
      stats.value = next;
      lastStatsAt = now;
      if (prev && next && prevAt > 0) {
        const dt = Math.max((now - prevAt) / 1000, 0.1);
        const dr = (next.rx_bytes ?? 0) - (prev.rx_bytes ?? 0);
        const ur = (next.tx_bytes ?? 0) - (prev.tx_bytes ?? 0);
        rxRate.value = dr > 0 ? Math.round(dr / dt) : 0;
        txRate.value = ur > 0 ? Math.round(ur / dt) : 0;
      }
      rateHistory.value.push({ rx: rxRate.value, tx: txRate.value });
      if (rateHistory.value.length > 60) rateHistory.value.shift();
    } catch (e) {
      console.warn("[remlink] GetStats:", cleanError(e));
    } finally {
      polling = false;
    }
  }

  onEvent(applyEvent);
  return {
    status,
    server,
    group,
    tunnel,
    stats,
    error,
    certMismatch,
    rxRate,
    txRate,
    rateHistory,
    connected,
    busy,
    duration,
    applyEvent,
    load,
    connect,
    connectWithOtherAccount,
    disconnect,
    cancelCertMismatch,
    acceptCertMismatch,
    pollStats,
  };
});
