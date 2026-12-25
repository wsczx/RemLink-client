<template>
  <n-card class="ks-card" title="断网保护">
    <div class="ks-row">
      <span class="ks-state" :class="{ on }">{{ on ? "已启用" : "未启用" }}</span>
      <n-switch :value="on" :disabled="!connected" @update:value="toggle" />
    </div>
    <p class="ks-desc">
      手动开启后，在隧道中断窗口阻断明文出网，防止流量泄露。需先建立连接，断开时自动关闭。
    </p>
  </n-card>
</template>

<script setup lang="ts">
import { NCard, NSwitch, useMessage } from "naive-ui";
import { ClientService, cleanError } from "../api/client";

defineProps<{ on: boolean; connected: boolean }>();
const emit = defineEmits<{ (e: "change", value: boolean): void }>();
const message = useMessage();

async function toggle(v: boolean) {
  try {
    await ClientService.SetKillSwitch(v);
    emit("change", v);
  } catch (e) {
    message.error(cleanError(e));
  }
}
</script>

<style scoped>
.ks-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.ks-state {
  font-size: 14px;
  font-weight: 600;
  color: var(--text-secondary);
}

.ks-state.on {
  color: var(--color-success);
}

.ks-desc {
  font-size: 12px;
  color: var(--text-secondary);
  line-height: 1.6;
  margin: 10px 0 0;
}
</style>
