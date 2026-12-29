<template>
  <div class="auth-stage-wrap">
    <!-- 品牌头（对齐服务端认证页） -->
    <div class="auth-brand">
      <div class="auth-logo">
        <svg viewBox="0 0 64 64" width="44" height="44" aria-label="RemLink">
          <defs>
            <linearGradient id="auth-logo-grad" x1="0" y1="0" x2="1" y2="1">
              <stop offset="0%" stop-color="#409EFF" />
              <stop offset="100%" stop-color="#2f7fe0" />
            </linearGradient>
          </defs>
          <rect x="2" y="2" width="60" height="60" rx="15" fill="url(#auth-logo-grad)" />
          <path d="M14 40 L30 24 L38 32" fill="none" stroke="#F0F9FF" stroke-width="5" stroke-linecap="round"
            stroke-linejoin="round" />
          <path d="M30 24 L50 24 L42 34" fill="none" stroke="#F0F9FF" stroke-width="5" stroke-linecap="round"
            stroke-linejoin="round" />
          <circle cx="14" cy="40" r="5" fill="#d6ebff" />
          <circle cx="50" cy="24" r="5" fill="#d6ebff" />
          <circle cx="30" cy="24" r="4" fill="#F0F9FF" />
        </svg>
      </div>
      <h1 class="auth-brand-name">RemLink</h1>
      <p class="auth-brand-desc">企业级安全远程接入网关认证</p>
    </div>

    <div class="auth-card">
      <div class="step-title">{{ title }}</div>
      <p class="step-desc">{{ form?.hint || stepDesc }}</p>

      <n-alert v-if="form?.error" type="error" :title="form.error" class="step-alert" />

      <template v-if="form?.status === 'select_group'">
        <div class="group-grid">
          <button v-for="(g, idx) in (form.groups || [])" :key="g" class="group-card"
            :class="[{ active: group === g }, 'ic-' + (idx % 5)]" @click="group = g">
            <span class="gc-ico">
              <svg viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="currentColor" stroke-width="1.8"
                stroke-linecap="round" stroke-linejoin="round">
                <rect x="3" y="3" width="7" height="7" rx="1.5" />
                <rect x="14" y="3" width="7" height="7" rx="1.5" />
                <rect x="3" y="14" width="7" height="7" rx="1.5" />
                <rect x="14" y="14" width="7" height="7" rx="1.5" />
              </svg>
            </span>
            <span class="gc-name">{{ g }}</span>
            <span class="gc-check" v-if="group === g">✓</span>
          </button>
        </div>
      </template>
      <template v-else-if="form?.status === 'identify'">
        <n-input v-model:value="identifyUser" size="large" placeholder="用户名" @keyup.enter="submit" />
      </template>
      <template v-else-if="form?.status === 'credentials'">
        <n-input v-if="form?.username" :value="form.username" size="large" placeholder="用户名" disabled />
        <n-input v-else v-model:value="username" size="large" placeholder="用户名" />
        <n-input v-model:value="password" type="password" size="large" placeholder="密码" show-password-on="click"
          @keyup.enter="submit" />
      </template>
      <template v-else-if="form?.status === 'sms_phone'">
        <n-input v-model:value="phone" size="large" placeholder="手机号" @keyup.enter="submit" />
      </template>
      <template v-else-if="['otp', 'sms', 'radius'].includes(form?.status || '')">
        <n-input v-model:value="code" size="large" :placeholder="codePlaceholder" @keyup.enter="submit" />
        <div class="hint" v-if="form?.phone_masked">已发送验证码至 {{ form.phone_masked }}</div>
        <div class="hint" v-if="form?.challenge_msg">{{ form.challenge_msg }}</div>
        <n-button v-if="form?.can_resend_sms" size="tiny" quaternary type="primary" @click="resendSMS">
          重新发送验证码
        </n-button>
      </template>
      <template v-else-if="form?.status === 'change_pwd'">
        <n-input v-model:value="newPwd" type="password" size="large" placeholder="新密码" show-password-on="click" />
        <n-input v-model:value="newPwd2" type="password" size="large" placeholder="确认新密码" show-password-on="click" />
      </template>

      <div class="auth-actions">
        <n-button type="primary" size="large" block :disabled="submitDisabled" :loading="submitting" @click="submit">
          {{ submitLabel }}
        </n-button>
        <button class="cancel-link" @click="cancel">取消连接</button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch } from "vue";
import { NAlert, NInput, NButton, useMessage } from "naive-ui";
import { useAuthStore } from "../stores/auth";
import { useConnectionStore } from "../stores/connection";
import { cleanError } from "../api/client";

const auth = useAuthStore();
const conn = useConnectionStore();
const message = useMessage();
const form = computed(() => auth.form);

const group = ref("");
const identifyUser = ref("");
const username = ref("");
const password = ref("");
const phone = ref("");
const code = ref("");
const newPwd = ref("");
const newPwd2 = ref("");
const submitting = ref(false);

const title = computed(() => {
  switch (form.value?.status) {
    case "select_group":
      return "选择用户组";
    case "identify":
      return "身份认证";
    case "credentials":
      return "账号登录";
    case "sms_phone":
    case "sms":
      return "短信验证";
    case "otp":
      return "动态验证码";
    case "radius":
      return "挑战认证";
    case "change_pwd":
      return "修改密码";
    default:
      return "身份认证";
  }
});

const stepDesc = computed(() => {
  switch (form.value?.status) {
    case "select_group": return "请选择您所属的用户组以继续身份认证";
    case "identify": return "请输入用户名以加载您可接入的用户组";
    case "credentials": return "请输入登录凭据";
    case "sms_phone": return "请输入手机号以接收短信验证码";
    case "otp": return "请输入 6 位动态验证码";
    case "change_pwd": return "首次登录或密码过期，请设置新密码";
    default: return "请按提示完成身份认证";
  }
});
const submitLabel = computed(() => {
  switch (form.value?.status) {
    case "select_group": return "下一步";
    case "sms_phone": return "获取验证码";
    case "otp": return "验证";
    case "change_pwd": return "确认修改";
    default: return "继 续";
  }
});

// 选组步骤未选组时禁用「下一步」
const submitDisabled = computed(
  () =>
    (form.value?.status === "select_group" && !group.value) ||
    (form.value?.status === "identify" && !identifyUser.value),
);

const codePlaceholder = computed(() => {
  switch (form.value?.status) {
    case "otp":
      return "动态验证码";
    case "sms":
      return "短信验证码";
    case "radius":
      return "挑战码";
    default:
      return "验证码";
  }
});

function buildAnswers(): Record<string, string> {
  const a: Record<string, string> = {};
  switch (form.value?.status) {
    case "select_group":
      a.group = group.value;
      break;
    case "identify":
      a.username = identifyUser.value;
      break;
    case "credentials":
      a.username = form.value?.username || username.value || "";
      a.password = password.value;
      break;
    case "sms_phone":
      a.phone = phone.value;
      break;
    case "otp":
      a.otp_code = code.value;
      break;
    case "sms":
      a.sms_code = code.value;
      break;
    case "radius":
      a.otp_code = code.value;
      break;
    case "change_pwd":
      a.new_password = newPwd.value;
      a.new_password_confirm = newPwd2.value;
      break;
  }
  return a;
}

watch(() => form.value?.status, (status) => {
  if (!status) return;
  group.value = "";
  identifyUser.value = "";
  password.value = "";
  phone.value = "";
  code.value = "";
  newPwd.value = "";
  newPwd2.value = "";
});

async function submit() {
  submitting.value = true;
  try {
    await auth.submit(buildAnswers());
  } catch (e) {
    message.error(cleanError(e));
  } finally {
    submitting.value = false;
  }
}

async function resendSMS() {
  submitting.value = true;
  try {
    await auth.submit({ _resend_sms: "1" });
    code.value = "";
  } catch (e) {
    message.error(cleanError(e));
  } finally {
    submitting.value = false;
  }
}

function cancel() {
  auth.cancel();
  void conn.disconnect();
}
</script>

<style scoped>
.auth-stage-wrap {
  width: min(420px, 92%);
  display: flex;
  flex-direction: column;
  align-items: center;
}

.auth-brand {
  text-align: center;
  margin-bottom: 28px;
}

.auth-logo {
  width: 56px;
  height: 56px;
  margin: 0 auto 14px;
  display: flex;
  align-items: center;
  justify-content: center;
}

.auth-brand-name {
  font-size: 22px;
  font-weight: 700;
  margin: 0;
  color: var(--text-primary);
}

.auth-brand-desc {
  font-size: 13px;
  color: var(--text-secondary);
  margin: 6px 0 0;
}

.auth-card {
  width: 100%;
  padding: 28px 28px 26px;
  background: var(--bg-card);
  border: var(--card-border);
  border-radius: 12px;
  backdrop-filter: var(--glass-blur);
  -webkit-backdrop-filter: var(--glass-blur);
  box-shadow: var(--card-shadow);
  box-sizing: border-box;
}

.step-title {
  font-size: 18px;
  font-weight: 650;
  color: var(--text-primary);
  text-align: center;
}

.step-desc {
  text-align: center;
  font-size: 12.5px;
  color: var(--text-secondary);
  margin: 8px 0 22px;
  line-height: 1.5;
}

.step-alert {
  margin-bottom: 16px;
}

.hint {
  font-size: 12px;
  color: var(--text-secondary);
  margin: 10px 0 0;
  line-height: 1.6;
}

.auth-card :deep(.n-input) {
  margin-bottom: 12px;
}

/* ── 组选择网格（对齐服务端 WebAuth） ── */
.group-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 10px;
  max-height: 300px;
  overflow-y: auto;
}

.group-card {
  display: flex;
  align-items: center;
  gap: 10px;
  width: 100%;
  padding: 12px;
  border-radius: 10px;
  border: 1px solid var(--border-color);
  background: var(--bg-card);
  color: var(--text-regular);
  font-size: 13px;
  text-align: left;
  cursor: pointer;
  transition: border-color var(--transition-fast), background var(--transition-fast), transform var(--transition-fast);
}

.group-card:hover {
  border-color: var(--color-primary);
  background: var(--color-primary-bg);
  transform: translateY(-1px);
}

.group-card.active {
  border-color: var(--color-primary);
  background: var(--color-primary-bg);
  color: var(--text-primary);
  box-shadow: inset 0 0 0 1px var(--color-primary);
}

.gc-ico {
  width: 28px;
  height: 28px;
  border-radius: 7px;
  flex: none;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  background: var(--color-primary-bg);
  color: var(--color-primary);
}

.ic-1 .gc-ico {
  background: var(--success-bg);
  color: var(--color-success);
}

.ic-2 .gc-ico {
  background: var(--warning-bg);
  color: var(--color-warning);
}

.ic-3 .gc-ico {
  background: #f4f0fe;
  color: #9065ea;
}

.ic-4 .gc-ico {
  background: var(--danger-bg);
  color: var(--color-danger);
}

.gc-name {
  flex: 1;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-weight: 500;
}

.gc-check {
  color: var(--color-primary);
  font-size: 14px;
  font-weight: 700;
  flex: none;
}

.auth-actions {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 14px;
  margin-top: 22px;
}

.cancel-link {
  border: none;
  background: transparent;
  color: var(--text-secondary);
  font-size: 12.5px;
  cursor: pointer;
  padding: 2px 6px;
}

.cancel-link:hover {
  color: var(--color-danger);
}
</style>
