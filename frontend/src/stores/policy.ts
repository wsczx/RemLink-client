import { defineStore } from "pinia";
import { ref } from "vue";
import { ClientService, cleanError } from "../api/client";
import type { PolicyInfo } from "../wailsjs/go/ClientService/models";

export const usePolicyStore = defineStore("policy", () => {
  const policy = ref<PolicyInfo | null>(null);

  async function load() {
    try {
      policy.value = await ClientService.GetPolicy();
    } catch (e) {
      policy.value = null;
      console.warn("[remlink] GetPolicy:", cleanError(e));
    }
  }

  function clear() {
    policy.value = null;
  }

  return { policy, load, clear };
});
