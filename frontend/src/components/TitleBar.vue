<template>
  <header class="titlebar" @mousedown="onDrag">
    <div class="tb-dots" @mousedown.stop>
      <button class="tb-dot dot-theme" :title="mode === 'dark' ? '切换浅色模式' : '切换夜间模式'"
        @click="emit('toggle-theme')">
        <svg v-if="mode === 'dark'" viewBox="0 0 24 24" width="9" height="9" fill="none" stroke="currentColor"
          stroke-width="2.6" stroke-linecap="round">
          <circle cx="12" cy="12" r="4" />
          <path d="M12 2v2M12 20v2M4.9 4.9l1.4 1.4M17.7 17.7l1.4 1.4M2 12h2M20 12h2M4.9 19.1l1.4-1.4M17.7 6.3l1.4-1.4" />
        </svg>
        <svg v-else viewBox="0 0 24 24" width="9" height="9" fill="none" stroke="currentColor" stroke-width="2.6"
          stroke-linecap="round" stroke-linejoin="round">
          <path d="M21 12.8A9 9 0 1 1 11.2 3a7 7 0 0 0 9.8 9.8Z" />
        </svg>
      </button>
      <button class="tb-dot dot-min" title="最小化" @click="min">
        <svg viewBox="0 0 24 24" width="10" height="10" fill="none" stroke="currentColor" stroke-width="2.6"
          stroke-linecap="round">
          <path d="M5 12h14" />
        </svg>
      </button>
      <button class="tb-dot dot-close" title="关闭" @click="close">
        <svg viewBox="0 0 24 24" width="9" height="9" fill="none" stroke="currentColor" stroke-width="2.6"
          stroke-linecap="round">
          <path d="M6 6l12 12M18 6L6 18" />
        </svg>
      </button>
    </div>
  </header>
</template>

<script setup lang="ts">
import { ClientService } from "../api/client";
import type { ThemeMode } from "../theme/tokens";

defineProps<{ mode: ThemeMode }>();
const emit = defineEmits<{ (e: "toggle-theme"): void }>();

function onDrag() {
  try {
    const c = (window as any).chrome;
    if (c && c.webview && c.webview.postMessage) {
      c.webview.postMessage("wails:drag");
      return;
    }
  } catch { /* ignore */ }
  try {
    const w = (window as any).webkit;
    if (w && w.messageHandlers && w.messageHandlers.wails) {
      w.messageHandlers.wails.postMessage("wails:drag");
      return;
    }
  } catch { /* ignore */ }
}
function min() { void ClientService.Minimize(); }
function close() { void ClientService.CloseWindow(); }
</script>

<style scoped>
.titlebar {
  flex: none;
  height: 38px;
  display: flex;
  align-items: center;
  justify-content: flex-end;
  padding: 0 16px;
  background: transparent;
  border: none;
  user-select: none;
}

.tb-dots {
  display: flex;
  align-items: center;
  gap: 8px;
  flex: none;
}

.tb-dot {
  width: 12px;
  height: 12px;
  padding: 0;
  border: none;
  border-radius: 50%;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  color: transparent;
  cursor: pointer;
  transition: transform var(--transition-fast), color var(--transition-fast), filter var(--transition-fast);
}

.tb-dot:hover {
  transform: scale(1.25);
  color: #fff;
}

.dot-theme { background: #66b1ff; }
.dot-min { background: #e6c07a; }
.dot-close { background: #e88d8d; }

.dot-theme:hover { filter: brightness(0.92); }
.dot-min:hover { filter: brightness(0.92); }
.dot-close:hover { background: #f56c6c; }
</style>
