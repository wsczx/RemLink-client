<template>
  <div class="badges">
    <n-tag v-for="b in badges" :key="b.label" :type="b.on ? (b.warn ? 'warning' : 'success') : 'default'"
      :bordered="b.on" round>
      {{ b.label }}
    </n-tag>
  </div>
</template>

<script setup lang="ts">
import { computed } from "vue";
import { NTag } from "naive-ui";
import type { PolicyInfo } from "../wailsjs/go/ClientService/models";

const props = defineProps<{ policy: PolicyInfo }>();

type Badge = { label: string; on: boolean; warn?: boolean };

const badges = computed<Badge[]>(() => {
  const p = props.policy.policy;
  return [
    { label: "IPv6 双栈", on: p.prefer_ipv6 },
    { label: "压缩", on: p.compression },
    { label: "FakeDNS", on: p.fakedns },
    { label: "Split DNS", on: p.split_dns },
    { label: "允许局域网", on: p.allow_lan },
    { label: "域名拆分隧道", on: p.dynamic_split_tunnel },
    { label: "禁用 DTLS", on: p.disable_dtls, warn: true },
  ];
});
</script>

<style scoped>
.badges {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}
</style>
