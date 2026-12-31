import { createApp } from "vue";
import { createPinia } from "pinia";
import { watch } from "vue";
import App from "./App.vue";
import { initEventBridge } from "./api/client";
import { useConnectionStore } from "./stores/connection";
import { usePortalStore } from "./stores/portal";
import { usePolicyStore } from "./stores/policy";
import { useNoticesStore } from "./stores/notices";
import { useServersStore } from "./stores/servers";
import { initialTheme } from "./theme/tokens";
import { applyBrand } from "./theme/brand";
import { ClientService } from "./api/client";
import "./theme/remlink.css";
import "./theme/mobile.css";

initialTheme();
void ClientService.Brand().then(applyBrand).catch(() => { });

const app = createApp(App);
app.use(createPinia());
initEventBridge();
app.mount("#app");
const conn = useConnectionStore();
const portal = usePortalStore();
const policyStore = usePolicyStore();
watch(() => conn.status, (s) => {
  if (s === "connected") { void portal.load(); void policyStore.load(); }
  else if (s === "disconnected" || s === "error") { portal.clear(); policyStore.clear(); }
});
void portal.loadLoginConfig();
void conn.load();
void policyStore.load();
void useNoticesStore().load().catch(() => { });
void useServersStore().load().catch(() => { });
