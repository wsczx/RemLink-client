import { defineStore } from "pinia";
import { ref, computed } from "vue";
import { ClientService, onEvent } from "../api/client";
import type { Notice, AppEvent } from "../wailsjs/go/ClientService/models";

export const useNoticesStore = defineStore("notices", () => {
  const items = ref<Notice[]>([]);
  const count = computed(() => items.value.length);
  const alertCount = computed(() => items.value.filter((n) => n.level !== "info").length);
  let loadSeq = 0;
  const itemKey = (n: Notice) => `${n.time}|${n.level}|${n.text}`;

  function applyEvent(e: AppEvent) {
    if (e.kind === "notice" && e.notice) {
      const key = itemKey(e.notice);
      items.value = [e.notice, ...items.value.filter((n) => itemKey(n) !== key)].slice(0, 50);
    }
  }

  async function load() {
    const seq = ++loadSeq;
    const fetched = await ClientService.GetNotices();
    if (seq !== loadSeq) return;
    const merged = new Map<string, Notice>();
    for (const n of items.value) merged.set(itemKey(n), n);
    for (const n of fetched || []) merged.set(itemKey(n), n);
    items.value = [...merged.values()].sort((a, b) => b.time - a.time).slice(0, 50);
  }

  async function clear() {
    loadSeq++;
    await ClientService.ClearNotices();
    items.value = [];
  }

  onEvent(applyEvent);
  return { items, count, alertCount, applyEvent, load, clear };
});
