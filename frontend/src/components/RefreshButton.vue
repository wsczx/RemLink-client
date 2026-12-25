<template>
  <button class="rl-refresh" type="button" :disabled="loading" :title="title" @click="$emit('refresh')">
    <svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="2"
      stroke-linecap="round" stroke-linejoin="round" :class="{ spinning: loading }">
      <path d="M21 12a9 9 0 1 1-2.64-6.36" />
      <path d="M21 3v6h-6" />
    </svg>
  </button>
</template>

<script setup lang="ts">
withDefaults(defineProps<{ loading?: boolean; title?: string }>(), { loading: false, title: "刷新" });
defineEmits<{ (e: "refresh"): void }>();
</script>

<style scoped>
.rl-refresh {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 26px;
  height: 26px;
  padding: 0;
  border: none;
  border-radius: 6px;
  background: transparent;
  color: var(--text-secondary);
  cursor: pointer;
  transition: color var(--transition-fast), background var(--transition-fast);
}

.rl-refresh:hover:not(:disabled) {
  color: var(--color-primary);
  background: var(--bg-hover);
}

.rl-refresh:disabled {
  cursor: default;
  opacity: 0.6;
}

.spinning {
  animation: rl-spin 0.8s linear infinite;
}

@keyframes rl-spin {
  to { transform: rotate(360deg); }
}
</style>
