<template>
  <header class="mobile-header">
    <button v-if="showBack" class="header-back" @click="$emit('back')">
      <svg viewBox="0 0 24 24" width="20" height="20" fill="none" stroke="currentColor" stroke-width="2"
        stroke-linecap="round" stroke-linejoin="round">
        <path d="M15 18l-6-6 6-6" />
      </svg>
      <span>{{ title }}</span>
    </button>
    <div v-else class="header-brand">
      <svg viewBox="0 0 64 64" width="26" height="26" aria-label="RemLink">
        <rect x="2" y="2" width="60" height="60" rx="15" fill="url(#mobile-logo-grad)" />
        <defs>
          <linearGradient id="mobile-logo-grad" x1="0" y1="0" x2="1" y2="1">
            <stop offset="0%" stop-color="#409EFF" />
            <stop offset="100%" stop-color="#2f7fe0" />
          </linearGradient>
        </defs>
        <path d="M14 40 L30 24 L38 32" fill="none" stroke="#F0F9FF" stroke-width="5" stroke-linecap="round"
          stroke-linejoin="round" />
        <path d="M30 24 L50 24 L42 34" fill="none" stroke="#F0F9FF" stroke-width="5" stroke-linecap="round"
          stroke-linejoin="round" />
        <circle cx="14" cy="40" r="5" fill="#d6ebff" />
        <circle cx="50" cy="24" r="5" fill="#d6ebff" />
        <circle cx="30" cy="24" r="4" fill="#F0F9FF" />
      </svg>
      <span>RemLink</span>
    </div>
    <div v-if="!showBack" class="header-actions">
      <button class="header-btn" :title="themeMode === 'dark' ? '切换浅色模式' : '切换夜间模式'"
        @click="$emit('toggle-theme')">
        <svg v-if="themeMode === 'dark'" viewBox="0 0 24 24" width="19" height="19" fill="none" stroke="currentColor"
          stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round">
          <circle cx="12" cy="12" r="4" />
          <path
            d="M12 2v2M12 20v2M4.9 4.9l1.4 1.4M17.7 17.7l1.4 1.4M2 12h2M20 12h2M4.9 19.1l1.4-1.4M17.7 6.3l1.4-1.4" />
        </svg>
        <svg v-else viewBox="0 0 24 24" width="19" height="19" fill="none" stroke="currentColor" stroke-width="1.9"
          stroke-linecap="round" stroke-linejoin="round">
          <path d="M21 12.8A9 9 0 1 1 11.2 3a7 7 0 0 0 9.8 9.8Z" />
        </svg>
      </button>
      <button class="header-btn" title="通知" @click="$emit('notice')">
        <svg viewBox="0 0 24 24" width="19" height="19" fill="none" stroke="currentColor" stroke-width="1.9"
          stroke-linecap="round" stroke-linejoin="round">
          <path d="M6 9a6 6 0 0 1 12 0c0 5 2 6 2 6H4s2-1 2-6Z" />
          <path d="M10 20a2 2 0 0 0 4 0" />
        </svg>
        <i v-if="(noticeCount ?? 0) > 0" class="header-badge">{{ (noticeCount ?? 0) > 99 ? '99+' : noticeCount }}</i>
      </button>
    </div>
  </header>
</template>

<script setup lang="ts">
import type { ThemeMode } from "../theme/tokens";

defineProps<{ title?: string; showBack?: boolean; noticeCount?: number; themeMode: ThemeMode }>();
defineEmits<{ (e: "back"): void; (e: "notice"): void; (e: "toggle-theme"): void }>();
</script>

<style scoped>
.mobile-header {
  flex: none;
  height: calc(52px + env(safe-area-inset-top));
  padding: env(safe-area-inset-top) 14px 0;
  display: flex;
  align-items: center;
  justify-content: space-between;
  background: var(--panel-bg);
  border-bottom: 1px solid var(--panel-divider);
  backdrop-filter: var(--glass-blur);
  -webkit-backdrop-filter: var(--glass-blur);
}

.header-brand,
.header-back {
  display: flex;
  align-items: center;
  gap: 9px;
  font-size: 16px;
  font-weight: 700;
  color: var(--text-primary);
}

.header-back {
  border: none;
  background: transparent;
  padding: 6px 4px;
  cursor: pointer;
}

.header-actions {
  display: flex;
  align-items: center;
  gap: 4px;
}

.header-btn {
  position: relative;
  width: 38px;
  height: 38px;
  border: none;
  border-radius: 10px;
  background: transparent;
  color: var(--text-regular);
  display: grid;
  place-items: center;
  cursor: pointer;
}

.header-btn:active {
  background: var(--bg-hover);
}

.header-badge {
  position: absolute;
  top: 3px;
  right: 2px;
  min-width: 15px;
  height: 15px;
  padding: 0 3px;
  border-radius: 999px;
  background: #f56c6c;
  color: #fff;
  font-size: 10px;
  font-style: normal;
  line-height: 15px;
  text-align: center;
}
</style>
