<template>
  <div class="notice-item" :class="levelClass">
    <span class="ni-dot"></span>
    <div class="ni-body">
      <div class="ni-text">{{ notice.text }}</div>
      <div class="ni-time">{{ timeText }}</div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from "vue";
import type { Notice } from "../wailsjs/go/ClientService/models";

const props = defineProps<{ notice: Notice }>();

const levelClass = computed(() => {
  switch (props.notice.level) {
    case "error":
      return "lv-error";
    case "warn":
      return "lv-warn";
    default:
      return "lv-info";
  }
});

const timeText = computed(() => {
  const d = new Date(props.notice.time * 1000);
  if (isNaN(d.getTime())) return "";
  const p = (n: number) => String(n).padStart(2, "0");
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())} ${p(
    d.getHours(),
  )}:${p(d.getMinutes())}`;
});
</script>

<style scoped>
.notice-item {
  display: flex;
  gap: 10px;
  padding: 12px;
  border-radius: 10px;
  background: var(--bg-card);
  border-left: 3px solid transparent;
  margin-bottom: 8px;
}

.notice-item.lv-info {
  border-left-color: var(--color-primary);
}

.notice-item.lv-warn {
  border-left-color: var(--color-warning);
}

.notice-item.lv-error {
  border-left-color: var(--color-danger);
}

.ni-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  margin-top: 6px;
  flex: none;
  background: var(--color-primary);
}

.lv-warn .ni-dot {
  background: var(--color-warning);
}

.lv-error .ni-dot {
  background: var(--color-danger);
}

.ni-text {
  font-size: 13px;
  line-height: 1.5;
}

.ni-time {
  font-size: 11px;
  color: var(--text-secondary);
  margin-top: 4px;
}
</style>
