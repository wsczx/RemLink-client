import { defineStore } from "pinia";
import { ref } from "vue";
import { ClientService } from "../api/client";

export interface WebApp {
  name: string;
  note: string;
  url: string;
}

export const useWebAppsStore = defineStore("webapps", () => {
  const apps = ref<WebApp[]>([]);
  const loading = ref(false);
  let seq = 0;

  async function refresh() {
    const cur = ++seq;
    loading.value = true;
    try {
      const list = (await ClientService.WebVPNMyApps()) as WebApp[];
      if (cur === seq) apps.value = Array.isArray(list) ? list : [];
    } catch {
      if (cur === seq) apps.value = [];
    } finally {
      if (cur === seq) loading.value = false;
    }
  }

  async function open(app: WebApp) {
    await ClientService.OpenApp(app.url);
  }

  function clear() {
    seq++;
    apps.value = [];
    loading.value = false;
  }

  return { apps, loading, refresh, open, clear };
});
