<template>
  <section class="view panel-scroll">
    <div class="page-head">
      <div>
        <h2>客户端证书</h2>
        <p>管理用于 TLS 认证的本地证书与服务端签发的证书</p>
      </div>
      <RefreshButton :loading="loading" @refresh="load" />
    </div>

    <div class="rl-panel cert-panel">
      <div class="rl-panel-head">
        <div class="rl-panel-title">
          <span class="rl-panel-ico"><svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor"
              stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round">
              <path d="M12 3l8 4v5c0 5-3.5 8-8 9-4.5-1-8-4-8-9V7l8-4z" />
              <path d="M9 12l2 2 4-4" />
            </svg></span>
          本地导入的客户端证书
        </div>
      </div>
      <div class="import-row">
        <div class="import-main">
          <div class="import-label">当前用于连接的证书</div>
          <div class="import-info">{{ certInfo || "未导入（使用账号密码 / SSO 认证）" }}</div>
        </div>
        <n-space size="small">
          <n-button size="small" type="primary" secondary @click="pickFile">导入 P12 / PEM</n-button>
          <n-button v-if="certInfo" size="small" tertiary type="error" @click="clearCert">移除</n-button>
        </n-space>
      </div>
      <p class="import-hint">导入后连接时自动用于 TLS 客户端证书认证；证书组可免密登录。</p>
      <div v-if="pendingFile" class="import-pwd-row">
        <n-input v-model:value="importPwd" type="password" show-password-on="click" placeholder="P12 加密密码" />
        <n-button size="small" type="primary" @click="confirmImport">确认导入</n-button>
        <n-button size="small" @click="pendingFile = null">取消</n-button>
      </div>
      <input ref="fileInput" type="file" accept=".p12,.pfx,.pem,.crt,.cer" hidden @change="onFile" />
    </div>

    <div class="rl-panel cert-panel">
      <div class="rl-panel-head">
        <div class="rl-panel-title">
          <span class="rl-panel-ico"><svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor"
              stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round">
              <rect x="4" y="3" width="16" height="18" rx="2" />
              <path d="M8 8h8M8 12h8M8 16h5" />
            </svg></span>
          服务端签发的客户端证书
        </div>
        <span v-if="certs.length" class="rl-count ok">{{ certs.length }} 张</span>
      </div>
      <div v-if="certs.length" class="cert-list">
        <div v-for="c in certs" :key="c.id" class="cert-item">
          <div class="cert-body">
            <div class="cert-head">
              <span class="cert-group">{{ c.groupname }}</span>
              <n-tag size="small" :type="c.status === 1 ? 'success' : 'error'" :bordered="false">{{ c.status_text
                }}</n-tag>
            </div>
            <div class="cert-sub">序列号 {{ c.serial_number || "—" }}</div>
            <div class="cert-meta">
              <span>到期：{{ formatTime(c.not_after) }}</span>
              <span>创建：{{ formatTime(c.created_at) }}</span>
              <span v-if="c.device_binding_enabled">设备绑定：{{ c.device_count }} / {{ c.max_devices }}</span>
              <span v-if="c.is_csr_based">CSR 模式</span>
            </div>
          </div>
          <n-button size="small" type="primary" secondary @click="openDownload(c)">下载</n-button>
        </div>
      </div>
      <div v-else class="rl-empty">
        <div class="rl-empty-ico"><svg viewBox="0 0 24 24" width="36" height="36" fill="none" stroke="currentColor"
            stroke-width="1.4" stroke-linecap="round" stroke-linejoin="round">
            <rect x="4" y="3" width="16" height="18" rx="2" />
            <path d="M8 9h8M8 13h8M8 17h5" />
          </svg></div>
        {{ conn.connected ? "暂无服务端签发的证书" : "连接网关后可查看服务端签发的证书" }}
        <span class="rl-empty-hint">{{ conn.connected ? "可在管理后台签发或联系管理员" : "" }}</span>
      </div>
    </div>

    <n-modal v-model:show="showDownload" preset="card" title="下载客户端证书" style="width: 400px">
      <div class="dl-info">用户组：<b>{{ target?.groupname }}</b></div>
      <p class="dl-hint">{{ target?.is_csr_based ? "CSR 模式将直接导出 PEM 证书。" : "P12 证书需设置加密密码。" }}</p>
      <n-form v-if="!target?.is_csr_based" label-placement="top">
        <n-form-item label="P12 加密密码">
          <n-input v-model:value="p12Pwd" type="password" show-password-on="click" placeholder="请输入加密密码" />
        </n-form-item>
      </n-form>
      <template #footer>
        <n-space justify="end">
          <n-button @click="showDownload = false">取消</n-button>
          <n-button type="primary" :loading="dlBusy" @click="download">下载</n-button>
        </n-space>
      </template>
    </n-modal>
  </section>
</template>

<script setup lang="ts">
import { onMounted, onUnmounted, ref, watch } from "vue";
import {
  NButton, NForm, NFormItem, NInput, NModal, NSpace, NTag, useDialog, useMessage,
} from "naive-ui";
import { ClientService, cleanError } from "../api/client";
import { useConnectionStore } from "../stores/connection";
import RefreshButton from "../components/RefreshButton.vue";

const conn = useConnectionStore();
const message = useMessage();
const dialog = useDialog();
const loading = ref(false);
const certs = ref<Array<Record<string, any>>>([]);
const certInfo = ref("");
const fileInput = ref<HTMLInputElement | null>(null);
const showDownload = ref(false);
const target = ref<Record<string, any> | null>(null);
const p12Pwd = ref("");
const dlBusy = ref(false);
const importPwd = ref("");
const pendingFile = ref<File | null>(null);

async function loadCertInfo() {
  try {
    certInfo.value = (await ClientService.ClientCertInfo()) || "";
  } catch {
    certInfo.value = "";
  }
}
function pickFile() {
  fileInput.value?.click();
}
function onFile(e: Event) {
  const input = e.target as HTMLInputElement;
  const file = input.files?.[0];
  input.value = "";
  if (!file) return;
  importPwd.value = "";
  if (/\.p12$|\.pfx$/i.test(file.name)) {
    pendingFile.value = file;
  } else {
    readAndImport(file, "");
  }
}
function confirmImport() {
  if (!pendingFile.value) return;
  readAndImport(pendingFile.value, importPwd.value);
  pendingFile.value = null;
  importPwd.value = "";
}
function readAndImport(file: File, password: string) {
  const reader = new FileReader();
  reader.onload = async () => {
    const result = String(reader.result || "");
    const b64 = result.includes(",") ? result.slice(result.indexOf(",") + 1) : result;
    try {
      const info = await ClientService.ImportClientCert(b64, password);
      certInfo.value = info;
      message.success("客户端证书已导入");
    } catch (err) {
      message.error(cleanError(err));
    }
  };
  reader.readAsDataURL(file);
}
function clearCert() {
  dialog.warning({
    title: "移除客户端证书",
    content: "移除后需使用账号密码或 SSO 认证。",
    positiveText: "移除",
    onPositiveClick: async () => {
      try {
        await ClientService.ClearClientCert();
        certInfo.value = "";
        message.success("已移除");
      } catch (e) {
        message.error(cleanError(e));
      }
    },
  });
}

async function load() {
  if (!conn.connected) {
    certs.value = [];
    return;
  }
  loading.value = true;
  try {
    certs.value = (await ClientService.GetCerts()) || [];
  } catch (e) {
    certs.value = [];
    if (conn.connected) message.warning(cleanError(e));
  } finally {
    loading.value = false;
  }
}

function openDownload(c: Record<string, any>) {
  target.value = c;
  p12Pwd.value = "";
  showDownload.value = true;
}

async function download() {
  if (!target.value) return;
  const csr = !!target.value.is_csr_based;
  if (!csr && !p12Pwd.value) {
    message.warning("请输入 P12 加密密码");
    return;
  }
  dlBusy.value = true;
  try {
    // 服务端在 CSR 判断前校验密码非空，CSR 模式传占位值
    const r = await ClientService.DownloadCert(target.value.groupname, csr ? "-" : p12Pwd.value);
    const bin = atob(r.data);
    const bytes = new Uint8Array(bin.length);
    for (let i = 0; i < bin.length; i++) bytes[i] = bin.charCodeAt(i);
    const blob = new Blob([bytes], { type: "application/octet-stream" });
    const url = URL.createObjectURL(blob);
    const a = document.createElement("a");
    a.href = url;
    a.download = r.filename || "remlink-cert.p12";
    a.click();
    URL.revokeObjectURL(url);
    showDownload.value = false;
    message.success("证书已下载");
  } catch (e) {
    message.error(cleanError(e));
  } finally {
    dlBusy.value = false;
  }
}

function formatTime(v: unknown) {
  if (!v) return "—";
  const d = new Date(v as string);
  return isNaN(d.getTime()) ? String(v) : d.toLocaleDateString();
}

let timer: number | undefined;
function stopPoll() {
  if (timer) window.clearInterval(timer);
  timer = undefined;
}
function startPoll() {
  stopPoll();
  if (conn.connected) timer = window.setInterval(() => void load(), 60000);
}

onMounted(() => { if (conn.connected) load(); loadCertInfo(); startPoll(); });
onUnmounted(stopPoll);
watch(() => conn.connected, (v) => {
  if (v) { load(); startPoll(); } else { certs.value = []; stopPoll(); }
});
</script>

<style scoped>
.cert-panel {
  max-width: 720px;
  margin-bottom: 12px;
}

.cert-list {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.cert-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 14px;
  padding: 10px 12px;
  border-radius: 10px;
  background: var(--bg-tile);
  border: var(--tile-border);
  transition: box-shadow var(--transition-fast);
}

.cert-item:hover {
  box-shadow: var(--card-shadow);
}

.cert-body {
  min-width: 0;
}

.cert-head {
  display: flex;
  align-items: center;
  gap: 10px;
}

.cert-group {
  font-size: 14px;
  font-weight: 600;
  color: var(--text-primary);
}

.cert-sub {
  font-size: 11.5px;
  color: var(--text-secondary);
  margin-top: 3px;
  font-family: ui-monospace, monospace;
}

.cert-meta {
  display: flex;
  flex-wrap: wrap;
  gap: 3px 12px;
  margin-top: 7px;
  font-size: 11.5px;
  color: var(--text-secondary);
}

.import-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
  padding: 12px 14px;
  border-radius: 10px;
  background: var(--bg-tile);
  border: var(--tile-border);
}

.import-main {
  min-width: 0;
}

.import-label {
  font-size: 12px;
  color: var(--text-secondary);
}

.import-info {
  font-size: 13.5px;
  font-weight: 500;
  color: var(--text-primary);
  margin-top: 3px;
  font-family: ui-monospace, monospace;
}

.import-hint {
  font-size: 11.5px;
  color: var(--text-secondary);
  margin: 8px 2px 0;
}

.import-pwd-row {
  display: flex;
  gap: 8px;
  margin-top: 12px;
  align-items: center;
}

.dl-info {
  font-size: 13px;
  color: var(--text-primary);
}

.dl-hint {
  font-size: 12px;
  color: var(--text-secondary);
  margin: 8px 0 12px;
}
</style>
