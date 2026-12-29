<template>
  <section class="view panel-scroll">
    <div class="page-head">
      <div>
        <h2>账户</h2>
        <p>个人资料、分组权限与安全设置</p>
      </div>
      <RefreshButton :loading="portal.loading" @refresh="portal.load" />
    </div>

    <template v-if="me">
      <div v-if="portal.announcement" class="announcement" :class="portal.announcement.level">
        {{ portal.announcement.text }}
      </div>

      <div v-if="portal.cardVisible('base')" class="rl-panel acct-panel">
        <div class="rl-panel-head">
          <div class="rl-panel-title">
            <span class="rl-panel-ico"><svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor"
                stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round">
                <circle cx="12" cy="8" r="3.5" />
                <path d="M5 20a7 7 0 0 1 14 0" />
              </svg></span>
            基本资料
          </div>
        </div>
        <div v-if="me" class="acct-grid">
          <div class="acct-item"><span class="k">用户名</span><span class="v">{{ me.username || "—" }}</span></div>
          <div class="acct-item"><span class="k">姓名</span><span class="v">{{ me.name || "—" }}</span></div>
          <div class="acct-item"><span class="k">邮箱</span><span class="v">{{ me.email || "—" }}</span></div>
          <div class="acct-item"><span class="k">账号类型</span><span class="v">{{ accountType }}</span></div>
          <div class="acct-item"><span class="k">账号状态</span><span class="v">{{ me.status === 1 ? "正常" : "异常" }}</span></div>
          <div class="acct-item"><span class="k">有效期</span><span class="v">{{ expireText }}</span></div>
          <div class="acct-item"><span class="k">二次验证</span><span class="v">{{ otpText }}</span></div>
          <div class="acct-item"><span class="k">已用流量</span><span class="v">{{ formatTraffic(me.traffic_used) }}</span>
          </div>
          <div class="acct-item"><span class="k">MTU</span><span class="v">{{ me.mtu || "—" }}</span></div>
          <div class="acct-item"><span class="k">签发者</span><span class="v">{{ me.issuer || "—" }}</span></div>
        </div>
        <div v-else class="acct-empty">
          {{ conn.connected ? (portal.loading ? "正在加载账户资料…" : "未获取到账户资料，请重新连接后重试") : "连接后显示账户资料" }}
        </div>
      </div>

      <div v-if="portal.cardVisible('groups')" class="rl-panel acct-panel">
        <div class="rl-panel-head">
          <div class="rl-panel-title">
            <span class="rl-panel-ico"><svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor"
                stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round">
                <rect x="3" y="3" width="7" height="7" rx="1.2" />
                <rect x="14" y="3" width="7" height="7" rx="1.2" />
                <rect x="3" y="14" width="7" height="7" rx="1.2" />
                <rect x="14" y="14" width="7" height="7" rx="1.2" />
              </svg></span>
            分组权限详情
          </div>
          <span v-if="groupDetails.length" class="rl-count ok">{{ groupDetails.length }} 个</span>
        </div>
        <div v-if="groupDetails.length" class="grp-grid">
          <div v-for="g in groupDetails" :key="g.name" class="grp-card"
            :title="g.dns?.length ? '拆分 DNS：' + g.dns.join('、') : undefined">
            <div class="grp-card-head">
              <span class="grp-name">{{ g.name }}<span v-if="g.note" class="grp-note">· {{ g.note }}</span></span>
              <n-tag size="small" :type="g.status === 1 ? 'success' : 'default'" :bordered="false">{{ g.status === 1 ?
                "启用" : "停用" }}</n-tag>
            </div>
            <div class="grp-card-meta">
              <span>认证：<b>{{ (g.auth_types || []).join(" / ") || "—" }}</b></span>
              <span>策略：<b>{{ g.policy ? (g.policy.name || "已关联") : "—" }}</b></span>
            </div>
          </div>
        </div>
        <div v-else class="acct-empty">暂无组信息</div>
      </div>

      <div v-if="portal.cardVisible('personal_policy') && me?.user_policy" class="rl-panel acct-panel">
        <div class="rl-panel-head">
          <div class="rl-panel-title">
            <span class="rl-panel-ico"><svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor"
                stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round">
                <path d="M13 2 4 6v6c0 5 3.5 8 9 10 5.5-2 9-5 9-10V6l-9-4Z" />
                <path d="m9 12 2.5 2.5L15 10" />
              </svg></span>
            个人策略
          </div>
        </div>
        <div class="acct-grid">
          <div class="acct-item"><span class="k">策略名</span><span class="v">{{ me.user_policy.name || "—" }}</span></div>
          <div class="acct-item"><span class="k">备注</span><span class="v">{{ me.user_policy.note || "—" }}</span></div>
          <div class="acct-item"><span class="k">允许访问 LAN</span><span class="v">{{ me.user_policy.allow_lan ? "是" : "否"
              }}</span></div>
          <div class="acct-item"><span class="k">下行带宽</span><span class="v">{{ me.user_policy.bandwidth ?
            formatBandwidth(me.user_policy.bandwidth) : "不限" }}</span></div>
          <div class="acct-item"><span class="k">上行带宽</span><span class="v">{{ me.user_policy.bandwidth_up ?
            formatBandwidth(me.user_policy.bandwidth_up) : "不限" }}</span></div>
          <div class="acct-item"><span class="k">流量配额</span><span class="v">{{ me.user_policy.traffic_quota ?
            formatTraffic(me.user_policy.traffic_quota) + resetLabel(me.user_policy.traffic_reset) : "不限" }}</span></div>
          <div class="acct-item"><span class="k">路由 / ACL</span><span class="v">包含 {{ me.user_policy.route_include || 0
              }} · 排除 {{ me.user_policy.route_exclude || 0 }} · ACL {{ me.user_policy.acl_count || 0 }}</span></div>
        </div>
      </div>

      <div v-if="portal.cardVisible('password') && me?.can_change_password" class="rl-panel acct-panel">
        <div class="rl-panel-head">
          <div class="rl-panel-title">
            <span class="rl-panel-ico"><svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor"
                stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round">
                <rect x="4" y="10" width="16" height="11" rx="2" />
                <path d="M8 10V7a4 4 0 0 1 8 0v3" />
              </svg></span>
            修改密码
          </div>
        </div>
        <n-form class="pwd-form" label-placement="top">
          <n-form-item label="当前密码">
            <n-input v-model:value="oldPwd" type="password" show-password-on="click" placeholder="请输入当前密码" />
          </n-form-item>
          <n-form-item label="新密码">
            <n-input v-model:value="newPwd" type="password" show-password-on="click" placeholder="至少 8 位，含字母与数字" />
          </n-form-item>
          <div class="strength-bar"><span :class="'lv-' + strength">{{ strengthText }}</span></div>
          <n-form-item label="确认新密码">
            <n-input v-model:value="confirmPwd" type="password" show-password-on="click" placeholder="再次输入新密码" />
          </n-form-item>
          <n-button type="primary" :loading="pwdBusy" @click="changePwd">确认修改</n-button>
        </n-form>
      </div>

      <div v-if="portal.cardVisible('otp')" class="rl-panel acct-panel">
        <div class="rl-panel-head">
          <div class="rl-panel-title">
            <span class="rl-panel-ico"><svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor"
                stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round">
                <rect x="5" y="2" width="14" height="20" rx="2" />
                <path d="M9 7h6M12 15v.01" />
              </svg></span>
            二次验证 (OTP)
            <span class="rl-count" :class="otpText === '已启用' ? 'ok' : ''">{{ otpText }}</span>
          </div>
        </div>
        <p class="otp-hint">查看或重置需要验证当前密码；重置后旧密钥立即失效。</p>
        <div class="otp-form">
          <n-input v-model:value="otpPwd" type="password" show-password-on="click" placeholder="当前密码" />
          <n-button size="small" secondary :loading="otpBusy" @click="revealOTP">查看密钥</n-button>
          <n-button size="small" secondary :loading="otpBusy" @click="regenOTP">重置 OTP 密钥</n-button>
        </div>
        <div v-if="otpResult?.secret" class="otp-result">
          <div>{{ otpMode === "reveal" ? "当前密钥" : "新密钥" }}：<code>{{ otpResult.secret }}</code></div>
          <img v-if="otpResult.qr_base64" :src="'data:image/png;base64,' + otpResult.qr_base64" alt="OTP 二维码"
            class="otp-qr" />
        </div>
      </div>
    </template>

    <div class="rl-panel acct-panel">
      <div class="rl-panel-head">
        <div class="rl-panel-title">
          <span class="rl-panel-ico"><svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor"
              stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round">
              <path d="M3 8l9-5 9 5v8l-9 5-9-5V8Z" />
              <path d="M3 8l9 5 9-5M12 13v8" />
            </svg></span>
          找回密码
        </div>
      </div>
      <p class="otp-hint">忘记密码时填写用户名与绑定邮箱，重置链接将发送到邮箱，请在浏览器中打开链接完成重置。</p>
      <n-form class="pwd-form" label-placement="top">
        <n-form-item label="用户名">
          <n-input v-model:value="forgotUser" placeholder="请输入用户名" />
        </n-form-item>
        <n-form-item label="绑定邮箱">
          <n-input v-model:value="forgotEmail" placeholder="请输入绑定邮箱" />
        </n-form-item>
        <n-button type="primary" secondary :loading="forgotBusy" @click="sendForgot">发送重置邮件</n-button>
      </n-form>
      <div v-if="forgotMsg" class="otp-hint">{{ forgotMsg }}</div>
    </div>

  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from "vue";
import {
  NButton, NForm, NFormItem, NInput, NTag, useMessage,
} from "naive-ui";
import { ClientService, cleanError } from "../api/client";
import { formatBandwidth, formatTraffic, resetLabel, usePortalStore } from "../stores/portal";
import { useConnectionStore } from "../stores/connection";
import RefreshButton from "../components/RefreshButton.vue";

const portal = usePortalStore();
const conn = useConnectionStore();
const message = useMessage();
const me = computed(() => portal.me);
const groupDetails = computed(() => me.value?.groups_detail || portal.groups);

const accountTypes: Record<string, string> = {
  local: "本地用户", ldap: "LDAP 用户", radius: "RADIUS 用户", wxwork: "企微用户",
  feishu: "飞书用户", dingtalk: "钉钉用户", oidc: "OIDC 用户", external: "外部用户",
};
const accountType = computed(() => accountTypes[String(me.value?.type || "local")] || String(me.value?.type));
const expireText = computed(() => {
  const raw = me.value?.limittime;
  if (!raw) return "永久有效";
  const ts = typeof raw === "number" ? raw * 1000 : Date.parse(String(raw));
  if (!Number.isFinite(ts)) return "永久有效";
  const days = Math.ceil((ts - Date.now()) / 86400000);
  if (days <= 0) return "已过期";
  return `${new Date(ts).toLocaleDateString("zh-CN")}（还有 ${days} 天）`;
});

const otpStatus = ref<Record<string, any> | null>(null);
const otpText = computed(() => {
  const disabled = otpStatus.value?.disabled || me.value?.disable_otp;
  if (disabled && (otpStatus.value?.enabled || me.value?.otp_enabled)) return "已配置（已停用）";
  return me.value?.otp_enabled ? "已启用" : "未启用";
});

const oldPwd = ref("");
const newPwd = ref("");
const confirmPwd = ref("");
const pwdBusy = ref(false);
const otpBusy = ref(false);
const otpPwd = ref("");
const otpResult = ref<Record<string, any> | null>(null);
const otpMode = ref("reveal");
const forgotUser = ref("");
const forgotEmail = ref("");
const forgotBusy = ref(false);
const forgotMsg = ref("");

const strength = computed(() => {
  const s = newPwd.value;
  if (!s) return 0;
  let score = 0;
  if (s.length >= 8) score++;
  if (/[a-zA-Z]/.test(s) && /\d/.test(s)) score++;
  if (s.length >= 12 || /[^a-zA-Z0-9]/.test(s)) score++;
  return score;
});
const strengthText = computed(() => ["", "弱", "中", "强"][strength.value] || "");

function validNewPwd(pwd: string, confirm: string): boolean {
  if (pwd.length < 8 || !/[a-zA-Z]/.test(pwd) || !/\d/.test(pwd)) {
    message.warning("新密码至少 8 位，且包含字母与数字");
    return false;
  }
  if (pwd !== confirm) {
    message.warning("两次输入的密码不一致");
    return false;
  }
  return true;
}

async function loadOtpStatus() {
  try {
    otpStatus.value = await ClientService.GetOTPStatus();
  } catch {
    otpStatus.value = null;
  }
}

async function changePwd() {
  if (!oldPwd.value || !newPwd.value) {
    message.warning("请填写当前密码与新密码");
    return;
  }
  if (!validNewPwd(newPwd.value, confirmPwd.value)) return;
  pwdBusy.value = true;
  try {
    await ClientService.ChangePassword(oldPwd.value, newPwd.value);
    oldPwd.value = "";
    newPwd.value = "";
    confirmPwd.value = "";
    message.success("密码已修改");
  } catch (e) {
    message.error(cleanError(e));
  } finally {
    pwdBusy.value = false;
  }
}

async function revealOTP() {
  if (!otpPwd.value) { message.warning("请输入当前密码"); return; }
  otpBusy.value = true;
  try {
    otpResult.value = await ClientService.RevealOTP(otpPwd.value);
    otpMode.value = "reveal";
    otpPwd.value = "";
  } catch (e) {
    message.error(cleanError(e));
  } finally {
    otpBusy.value = false;
  }
}

async function regenOTP() {
  if (!otpPwd.value) { message.warning("请输入当前密码"); return; }
  otpBusy.value = true;
  try {
    otpResult.value = await ClientService.RegenerateOTP(otpPwd.value);
    otpMode.value = "regenerate";
    otpPwd.value = "";
    message.success("OTP 密钥已重置");
    await portal.load();
  } catch (e) {
    message.error(cleanError(e));
  } finally {
    otpBusy.value = false;
  }
}

async function sendForgot() {
  if (!forgotUser.value || !forgotEmail.value) {
    message.warning("请填写用户名与绑定邮箱");
    return;
  }
  forgotBusy.value = true;
  forgotMsg.value = "";
  try {
    forgotMsg.value = await ClientService.ForgotPassword(forgotUser.value, forgotEmail.value);
    message.success("重置邮件已发送");
  } catch (e) {
    message.error(cleanError(e));
  } finally {
    forgotBusy.value = false;
  }
}

let timer: number | undefined;
function stopPoll() {
  if (timer) window.clearInterval(timer);
  timer = undefined;
}
function startPoll() {
  stopPoll();
  if (conn.connected) timer = window.setInterval(() => void portal.load(), 60000);
}

onMounted(() => { if (conn.connected) startPoll(); });
onUnmounted(stopPoll);
watch(() => conn.connected, (v) => { if (v) startPoll(); else stopPoll(); });
watch(() => conn.connected, (v) => { if (v) void loadOtpStatus(); }, { immediate: true });
</script>

<style scoped>
.announcement {
  padding: 12px 16px;
  border-radius: 8px;
  margin-bottom: 14px;
  font-size: 13px;
  line-height: 1.6;
  background: var(--color-primary-bg);
  color: var(--text-regular);
  border-left: 3px solid var(--color-primary);
}

.announcement.warning {
  background: var(--warning-bg);
  border-left-color: var(--color-warning);
}

.announcement.danger,
.announcement.error {
  background: var(--danger-bg);
  border-left-color: var(--color-danger);
}

.acct-panel {
  max-width: 720px;
  margin-bottom: 12px;
}

.acct-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px 28px;
}

.acct-item {
  display: flex;
  flex-direction: column;
  gap: 3px;
}

.acct-item .k {
  font-size: 12px;
  color: var(--text-secondary);
}

.acct-item .v {
  font-size: 13.5px;
  color: var(--text-regular);
  font-weight: 500;
  word-break: break-all;
}

.acct-empty {
  font-size: 13px;
  color: var(--text-secondary);
  padding: 20px 0;
  text-align: center;
}

.grp-grid {
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  gap: 10px;
}

.grp-card {
  padding: 12px 14px;
  border-radius: 10px;
  background: var(--bg-card);
  border: 1px solid var(--glass-line);
  transition: border-color var(--transition-fast);
}

.grp-card:hover {
  border-color: var(--panel-border);
}

.grp-card-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.grp-name {
  font-size: 14px;
  font-weight: 650;
  color: var(--text-primary);
}

.grp-note {
  font-size: 11.5px;
  font-weight: 400;
  color: var(--text-secondary);
  margin-left: 4px;
}

.grp-card-meta {
  display: flex;
  flex-direction: column;
  gap: 4px;
  margin-top: 10px;
  font-size: 12px;
  color: var(--text-secondary);
}

.grp-card-meta b {
  font-weight: 500;
  color: var(--text-regular);
}

.pwd-form {
  max-width: 340px;
}

.strength-bar {
  height: 4px;
  border-radius: 2px;
  background: var(--border-color-light);
  margin: -6px 0 12px;
}

.strength-bar span {
  display: block;
  font-size: 10px;
  margin-top: 3px;
}

.strength-bar .lv-1 {
  color: var(--color-danger);
}

.strength-bar .lv-2 {
  color: var(--color-warning);
}

.strength-bar .lv-3 {
  color: var(--color-success);
}

.otp-hint {
  font-size: 12px;
  color: var(--text-secondary);
  margin: 4px 0 0;
  line-height: 1.6;
}

.otp-form {
  display: flex;
  gap: 10px;
  margin-top: 12px;
  max-width: 480px;
  flex-wrap: wrap;
}

.otp-form .n-input {
  flex: 1;
  min-width: 120px;
}

.otp-result {
  margin-top: 12px;
  font-size: 12px;
  color: var(--text-primary);
}

.otp-result code {
  font-family: ui-monospace, monospace;
  background: var(--bg-tile);
  padding: 2px 6px;
  border-radius: 4px;
}

.otp-qr {
  display: block;
  margin-top: 10px;
  width: 140px;
  height: 140px;
}
</style>
