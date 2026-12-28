<template>
  <div class="panel-scroll">
    <div class="page-head">
      <div>
        <h2>消息通知</h2>
        <p>服务端公告与需要处理的错误</p>
      </div>
      <n-space size="small">
        <RefreshButton @refresh="notices.load" />
        <n-button v-if="notices.count" size="small" tertiary type="error" @click="notices.clear()">清空</n-button>
      </n-space>
    </div>
    <div v-if="portal.announcement" class="announcement" :class="portal.announcement.level">
      <div class="ann-title">
        <span class="ann-ico"><svg viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor"
            stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
            <path d="M3 11l18-5v12L3 13v-2z" />
            <path d="M11.6 15.6a2 2 0 0 0 3.4-1.4V8" />
          </svg></span>
        服务端公告
      </div>
      <div class="ann-text">{{ portal.announcement.text }}</div>
    </div>
    <div v-if="!notices.count && !portal.announcement" class="rl-empty page-empty">
      <div class="rl-empty-ico"><svg viewBox="0 0 24 24" width="38" height="38" fill="none" stroke="currentColor"
          stroke-width="1.4" stroke-linecap="round" stroke-linejoin="round">
          <path d="M18 8a6 6 0 0 0-12 0c0 7-3 9-3 9h18s-3-2-3-9" />
          <path d="M13.7 21a2 2 0 0 1-3.4 0" />
        </svg></div>
      暂无消息
    </div>
    <div v-if="notices.count" class="notice-list">
      <NoticeItem v-for="n in notices.items" :key="`${n.time}-${n.level}-${n.text}`" :notice="n" />
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, onUnmounted } from "vue";
import { NButton, NSpace } from "naive-ui";
import { useNoticesStore } from "../stores/notices";
import { usePortalStore } from "../stores/portal";
import NoticeItem from "../components/NoticeItem.vue";
import RefreshButton from "../components/RefreshButton.vue";

const notices = useNoticesStore();
const portal = usePortalStore();

let timer: number | undefined;
onMounted(() => {
  timer = window.setInterval(() => {
    void notices.load();
    void portal.load();
  }, 60000);
});
onUnmounted(() => { if (timer) window.clearInterval(timer); });
</script>

<style scoped>
.page-empty {
  margin-top: 80px;
}

.notice-list {
  display: flex;
  flex-direction: column;
}

.announcement {
  padding: 16px 18px;
  border-radius: 10px;
  margin-bottom: 14px;
  border: 1px solid var(--panel-border);
  background: var(--panel-bg);
}

.ann-title {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 13.5px;
  font-weight: 650;
  margin-bottom: 8px;
  color: var(--text-primary);
}

.ann-ico {
  width: 24px;
  height: 24px;
  border-radius: 6px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  background: var(--color-primary-bg);
  color: var(--color-primary);
}

.announcement.warning .ann-ico {
  background: var(--warning-bg);
  color: var(--color-warning);
}

.announcement.error .ann-ico {
  background: var(--danger-bg);
  color: var(--color-danger);
}

.announcement.success .ann-ico {
  background: var(--success-bg);
  color: var(--color-success);
}

.ann-text {
  font-size: 12.5px;
  color: var(--text-regular);
  line-height: 1.6;
}
</style>
