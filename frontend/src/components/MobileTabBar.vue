<template>
  <nav class="mobile-tabbar">
    <button v-for="t in tabs" :key="t.key" class="tab-item" :class="{ active: active === t.key }"
      @click="$emit('select', t.key)">
      <span class="tab-ico" v-html="t.ico"></span>
      <span>{{ t.label }}</span>
    </button>
  </nav>
</template>

<script setup lang="ts">
defineProps<{ active: string }>();
defineEmits<{ (e: "select", key: string): void }>();

const tabs = [
  {
    key: "overview", label: "连接",
    ico: '<svg viewBox="0 0 24 24" width="21" height="21" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round"><path d="M12 2.5v8"/><path d="M6.4 6.6a8 8 0 1 0 11.2 0"/></svg>',
  },
  {
    key: "webapps", label: "应用",
    ico: '<svg viewBox="0 0 24 24" width="21" height="21" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="3" width="7" height="7" rx="1.5"/><rect x="14" y="3" width="7" height="7" rx="1.5"/><rect x="3" y="14" width="7" height="7" rx="1.5"/><rect x="14" y="14" width="7" height="7" rx="1.5"/></svg>',
  },
  {
    key: "policy", label: "策略",
    ico: '<svg viewBox="0 0 24 24" width="21" height="21" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round"><path d="M13 2 4 6v6c0 5 3.5 8 9 10 5.5-2 9-5 9-10V6l-9-4Z"/><path d="m9 12 2.5 2.5L15 10"/></svg>',
  },
  {
    key: "more", label: "更多",
    ico: '<svg viewBox="0 0 24 24" width="21" height="21" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round"><path d="M4 7h16M4 12h16M4 17h16"/><circle cx="9" cy="7" r="1.6" fill="currentColor" stroke="none"/><circle cx="15" cy="12" r="1.6" fill="currentColor" stroke="none"/><circle cx="8" cy="17" r="1.6" fill="currentColor" stroke="none"/></svg>',
  },
];
</script>

<style scoped>
.mobile-tabbar {
  flex: none;
  display: flex;
  padding: 7px 8px calc(7px + env(safe-area-inset-bottom));
  background: var(--glass-card);
  border-top: 1px solid var(--panel-divider);
  backdrop-filter: var(--glass-blur);
  -webkit-backdrop-filter: var(--glass-blur);
}

.tab-item {
  flex: 1;
  min-height: 50px;
  position: relative;
  border: none;
  border-radius: 12px;
  background: transparent;
  color: var(--text-secondary);
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 3px;
  font-size: 11px;
  font-weight: 550;
  cursor: pointer;
  transition: color var(--transition-fast);
}

.tab-item.active {
  color: var(--color-primary, #409eff);
  font-weight: 650;
}

.tab-item.active::after {
  content: "";
  position: absolute;
  bottom: 3px;
  width: 18px;
  height: 3px;
  border-radius: 999px;
  background: var(--color-primary, #409eff);
}

.tab-ico {
  display: flex;
  align-items: center;
  justify-content: center;
}
</style>
