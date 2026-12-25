<template>
  <div class="connect-view">
    <div class="connect-card">
      <div class="card-head">
        <span class="card-title">安全接入</span>
        <span class="card-status"><i class="status-dot"></i>未连接</span>
      </div>

      <div class="power-zone">
        <div class="power-halo" :class="{ live: !!selected }"></div>
        <button class="power-btn" :class="{ live: !!selected }" :title="selected ? '连接 ' + selected : '新增服务器'"
          @click="onPower">
          <svg viewBox="0 0 24 24" width="30" height="30" fill="none" stroke="currentColor" stroke-width="2.2"
            stroke-linecap="round" stroke-linejoin="round">
            <path d="M12 2.5v8" />
            <path d="M6.4 6.6a8 8 0 1 0 11.2 0" />
          </svg>
          <span class="power-text">{{ selected ? "点击连接" : "新增服务器" }}</span>
        </button>
      </div>

      <div class="server-picker">
        <div class="picker-label">
          <svg viewBox="0 0 20 20" width="14" height="14" fill="none" stroke="currentColor" stroke-width="1.8"
            stroke-linecap="round" stroke-linejoin="round">
            <rect x="2.5" y="3.5" width="15" height="6" rx="1.5" />
            <rect x="2.5" y="11.5" width="15" height="5" rx="1.5" />
            <path d="M5.5 6.5h.01M5.5 14h.01" />
          </svg>
          当前服务器
        </div>
        <div class="picker-row">
          <n-select v-model:value="selected" class="picker-select" size="medium" :options="options" :bordered="false"
            placeholder="选择或新增服务器" />
          <button class="picker-add" title="新增服务器" @click="openAdd">
            <svg viewBox="0 0 20 20" width="14" height="14" fill="none" stroke="currentColor" stroke-width="2"
              stroke-linecap="round">
              <path d="M10 4v12M4 10h12" />
            </svg>
          </button>
        </div>
      </div>

      <button v-if="hasSavedForSelected" class="other-account" @click="onOtherAccount">
        用其他账号登录
      </button>

      <n-alert v-if="conn.error" class="err-alert" type="error" :title="conn.error" closable @close="conn.error = ''" />
    </div>

    <n-modal v-model:show="addOpen" preset="card" title="新增服务器" class="add-modal"
      :style="{ width: 'min(400px, 92vw)' }">
      <label class="field-label">网关地址</label>
      <n-input v-model:value="newAddr" size="large" placeholder="vpn.example.com:443" @keyup.enter="submitAdd" />
      <div class="modal-actions">
        <n-button @click="addOpen = false">取消</n-button>
        <n-button type="primary" :disabled="!newAddr.trim()" :loading="adding" @click="submitAdd">
          连接并保存
        </n-button>
      </div>
    </n-modal>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref, computed, watch } from "vue";
import { NSelect, NInput, NButton, NAlert, NModal } from "naive-ui";
import { ClientService } from "../api/client";
import { useConnectionStore } from "../stores/connection";
import { useServersStore } from "../stores/servers";

const conn = useConnectionStore();
const servers = useServersStore();
const selected = ref("");
const addOpen = ref(false);
const newAddr = ref("");
const adding = ref(false);
const savedServers = ref<string[]>([]);

async function loadSaved() {
  try {
    const list = await ClientService.GetSavedCredentials();
    savedServers.value = (list || []).map((c) => c.server);
  } catch {
    savedServers.value = [];
  }
}

const hasSavedForSelected = computed(() => !!selected.value && savedServers.value.includes(selected.value));

const options = computed(() =>
  servers.servers.map((s) => ({
    value: s.host,
    label: s.name || s.host.replace(/^https?:\/\//, ""),
  })),
);

watch(
  () => [servers.last, options.value] as const,
  () => {
    if (!selected.value || !options.value.some((o) => o.value === selected.value)) {
      selected.value = servers.last || options.value[0]?.value || "";
    }
  },
  { immediate: true },
);

function onPower() {
  if (selected.value) {
    void conn.connect(selected.value);
  } else {
    openAdd();
  }
}

function onOtherAccount() {
  if (selected.value) {
    void conn.connectWithOtherAccount(selected.value);
  }
}

function openAdd() {
  newAddr.value = "";
  addOpen.value = true;
}

async function submitAdd() {
  const raw = newAddr.value.trim();
  if (!raw) return;
  adding.value = true;
  try {
    await conn.connect(raw);
    addOpen.value = false;
    await servers.load();
  } finally {
    adding.value = false;
  }
}

onMounted(loadSaved);
</script>

<style scoped>
.connect-view {
  flex: 1;
  min-height: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 24px;
  background: radial-gradient(circle at 50% 48%, var(--color-primary-bg) 0%, transparent 62%);
}

.connect-card {
  width: min(400px, 100%);
  padding: 22px 24px 24px;
  border-radius: 16px;
  background: var(--bg-card);
  border: var(--card-border);
  box-shadow: var(--card-shadow-hover);
}

.card-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.card-title {
  font-size: 15px;
  font-weight: 650;
  color: var(--text-primary);
}

.card-status {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 3px 10px;
  border-radius: 999px;
  background: var(--info-bg);
  color: var(--text-secondary);
  font-size: 11px;
  font-weight: 600;
}

.status-dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: var(--text-placeholder);
}

.power-zone {
  position: relative;
  height: 172px;
  display: flex;
  align-items: center;
  justify-content: center;
}

.power-halo {
  position: absolute;
  width: 150px;
  height: 150px;
  border-radius: 50%;
  background: radial-gradient(circle, var(--glow-primary) 0%, transparent 68%);
  filter: blur(16px);
  opacity: 0.35;
  transition: opacity var(--transition-normal), transform var(--transition-normal);
}

.power-halo.live {
  opacity: 0.75;
  animation: breathe 3.4s ease-in-out infinite;
}

@keyframes breathe {

  0%,
  100% {
    transform: scale(1);
    opacity: 0.65;
  }

  50% {
    transform: scale(1.08);
    opacity: 0.95;
  }
}

.power-btn {
  position: relative;
  width: 108px;
  height: 108px;
  border-radius: 50%;
  border: 1px solid var(--panel-border);
  background: linear-gradient(160deg, #fff 0%, var(--color-primary-bg) 100%);
  color: var(--color-primary);
  box-shadow: 0 8px 28px var(--glow-primary), inset 0 0 0 5px var(--bg-card);
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 5px;
  cursor: pointer;
  transition: transform var(--transition-fast), box-shadow var(--transition-fast);
}

.power-btn:hover {
  transform: translateY(-2px) scale(1.03);
  box-shadow: 0 12px 36px var(--glow-primary), inset 0 0 0 5px var(--bg-card);
}

.power-btn:active {
  transform: scale(0.98);
}

.power-text {
  font-size: 12.5px;
  font-weight: 650;
  letter-spacing: 0.3px;
}

.server-picker {
  padding-top: 18px;
  border-top: 1px solid var(--border-color-light);
}

.picker-label {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 12px;
  font-weight: 600;
  color: var(--text-secondary);
  margin-bottom: 10px;
}

.picker-label svg {
  color: var(--color-primary);
}

.picker-row {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 4px;
  border-radius: 10px;
  background: var(--bg-tile);
  border: var(--tile-border);
}

.picker-select {
  flex: 1;
  min-width: 0;
  font-size: 13.5px;
  font-weight: 600;
  color: var(--text-primary);
}

.picker-add {
  flex: none;
  width: 32px;
  height: 32px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border: none;
  border-radius: 7px;
  background: var(--bg-card);
  color: var(--text-regular);
  box-shadow: var(--card-shadow);
  cursor: pointer;
  transition: all var(--transition-fast);
}

.picker-add:hover {
  color: var(--color-primary);
  border: 1px solid var(--color-primary);
}

.other-account {
  display: block;
  margin: 14px auto 0;
  border: none;
  background: transparent;
  color: var(--text-secondary);
  font-size: 12px;
  cursor: pointer;
  padding: 2px 6px;
  text-decoration: underline;
  text-underline-offset: 3px;
}

.other-account:hover {
  color: var(--color-primary);
}

.err-alert {
  margin-top: 14px;
  border-radius: 8px !important;
}

.field-label {
  display: block;
  font-size: 13px;
  font-weight: 600;
  color: var(--text-regular);
  margin-bottom: 10px;
}

.modal-actions {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
  margin-top: 20px;
}
</style>
