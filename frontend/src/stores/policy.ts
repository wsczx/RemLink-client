import { defineStore } from "pinia";
import { ref } from "vue";
import { ClientService } from "../api/client";
import type { PolicyInfo } from "../wailsjs/go/ClientService/models";

export const usePolicyStore = defineStore("policy", () => {
  const policy = ref<PolicyInfo | null>(null);

  async function load() {
    policy.value = await ClientService.GetPolicy();
  }

  return { policy, load };
});
