import { defineStore } from "pinia";
import { ref, computed } from "vue";
import { ClientService, cleanError } from "../api/client";
import { applyBrand } from "../theme/brand";
import { useConnectionStore } from "./connection";

export interface QuickLink {
  label: string;
  url: string;
  icon?: string;
}

export const usePortalStore = defineStore("portal", () => {
  const conn = useConnectionStore();
  const me = ref<Record<string, any> | null>(null);
  const groups = ref<Array<Record<string, any>>>([]);
  const dashboard = ref<Record<string, any>>({});
  const loading = ref(false);
  let loadSeq = 0;
  const retryTimers = new Set<ReturnType<typeof setTimeout>>();

  const announcement = computed(() =>
    dashboard.value?.announcement_enabled !== 2 && dashboard.value?.announcement
      ? { text: stripHtml(String(dashboard.value.announcement)), level: String(dashboard.value.announcement_level || "info") }
      : null,
  );
  function parseJSON<T>(raw: unknown, fallback: T): T {
    if (Array.isArray(raw) || (raw && typeof raw === "object")) return raw as T;
    if (typeof raw !== "string" || !raw) return fallback;
    try {
      return JSON.parse(raw) as T;
    } catch {
      return fallback;
    }
  }

  const quickLinks = computed<QuickLink[]>(() =>
    dashboard.value?.quick_links_enabled !== 2
      ? parseJSON<QuickLink[]>(dashboard.value?.quick_links, [])
          .filter((l: QuickLink) => /^https?:\/\/|^mailto:|^tel:/i.test(l?.url || ""))
      : [],
  );
  const currentGroup = computed(() => {
    if (conn.group) return conn.group;
    const details = me.value?.groups_detail || groups.value || [];
    return details.length === 1 ? details[0].name || "" : "";
  });

  const currentPolicyName = computed(() => {
    if (!me.value) return "";
    if (me.value.user_policy?.name) return me.value.user_policy.name;
    const details = me.value.groups_detail || groups.value || [];
    if (!details.length) return "";
    if (currentGroup.value) {
      const g = details.find((x: Record<string, any>) => x.name === currentGroup.value);
      if (g?.policy?.name) return g.policy.name;
    }
    return details.length === 1 ? details[0].policy?.name || "" : "";
  });

  function cardVisible(name: string): boolean {
    const vis = parseJSON<Record<string, boolean>>(dashboard.value?.cards_visible, {});
    if (!vis || typeof vis !== "object") return true;
    return vis[name] !== false;
  }

  function stripHtml(s: string): string {
    return s.replace(/<[^>]*>/g, " ").replace(/\s+/g, " ").trim();
  }

  function scheduleRetry(retries: number) {
    const timer = setTimeout(() => {
      retryTimers.delete(timer);
      void load(retries);
    }, 600);
    retryTimers.add(timer);
  }

  function clear() {
    loadSeq++;
    retryTimers.forEach((t) => clearTimeout(t));
    retryTimers.clear();
    me.value = null;
    groups.value = [];
    dashboard.value = {};
  }

  async function loadLoginConfig() {
    try {
      const cfg = await ClientService.GetLoginConfig();
      if (cfg && typeof cfg === "object") {
        applyBrand({ ...cfg, name: cfg.title });
      }
    } catch {
      // 未连接或服务端未启用门户时不打断流程
    }
  }

  async function load(retries = 4) {
    if (!conn.connected) {
      clear();
      return;
    }
    const seq = ++loadSeq;
    loading.value = true;
    try {
      const [m, g] = await Promise.all([
        ClientService.GetMe(),
        ClientService.GetMyGroups(),
      ]);
      if (seq !== loadSeq || !conn.connected) return;
      if (!m && retries > 0) {
        scheduleRetry(retries - 1);
        return;
      }
      me.value = m || null;
      groups.value = g || [];
      dashboard.value = (m && typeof m.dashboard === "object" && m.dashboard) || {};
      if (dashboard.value.theme_color || dashboard.value.custom_css) {
        applyBrand({
          theme_color: dashboard.value.theme_color,
          custom_css: dashboard.value.custom_css,
        });
      }
    } catch (e) {
      if (seq !== loadSeq || !conn.connected) return;
      if (conn.connected) console.warn("[remlink] portal load:", cleanError(e));
      if (retries > 0) {
        scheduleRetry(retries - 1);
      } else {
        me.value = null;
        groups.value = [];
        dashboard.value = {};
      }
    } finally {
      if (seq === loadSeq) loading.value = false;
    }
  }

  return {
    me,
    groups,
    dashboard,
    loading,
    currentGroup,
    currentPolicyName,
    announcement,
    quickLinks,
    cardVisible,
    clear,
    load,
    loadLoginConfig,
  };
});
