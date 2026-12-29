<template>
  <div class="panel-scroll">
    <div class="page-head">
      <div>
        <h2>访问策略</h2>
        <p>连接后由服务端下发，展示路由、DNS 与会话参数</p>
      </div>
    </div>
    <div v-if="!policy" class="rl-empty policy-empty">
      <div class="rl-empty-ico"><svg viewBox="0 0 24 24" width="38" height="38" fill="none" stroke="currentColor"
          stroke-width="1.4" stroke-linecap="round" stroke-linejoin="round">
          <path d="M12 3l8 4v5c0 5-3.5 8-8 9-4.5-1-8-4-8-9V7l8-4z" />
          <path d="M9 12l2 2 4-4" />
        </svg></div>
      暂无策略信息
      <span class="rl-empty-hint">连接网关后由服务端下发</span>
    </div>
    <template v-else>
      <div class="rl-panel policy-panel">
        <div class="rl-panel-head">
          <div class="rl-panel-title">
            <span class="rl-panel-ico"><svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor"
                stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round">
                <path d="M13 2 4 6v6c0 5 3.5 8 9 10 5.5-2 9-5 9-10V6l-9-4Z" />
                <path d="m9 12 2.5 2.5L15 10" />
              </svg></span>
            策略概览
          </div>
          <span v-if="currentPolicyName" class="rl-count">{{ currentPolicyName }}</span>
        </div>
        <div class="policy-name">
          <span class="policy-group">当前连接的组：{{ currentGroup || "—" }}</span>
        </div>
        <PolicyBadges :policy="policy" />
        <div v-if="limits.length" class="dns-block">
          <div class="kv-head">配额与限速</div>
          <div v-for="l in limits" :key="l" class="kv-item">{{ l }}</div>
        </div>
      </div>
      <div class="rl-panel policy-panel">
        <div class="rl-panel-head">
          <div class="rl-panel-title">
            <span class="rl-panel-ico"><svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor"
                stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round">
                <path d="M4 6h16M4 12h16M4 18h16" />
                <circle cx="9" cy="6" r="2" fill="currentColor" stroke="none" />
                <circle cx="15" cy="12" r="2" fill="currentColor" stroke="none" />
                <circle cx="8" cy="18" r="2" fill="currentColor" stroke="none" />
              </svg></span>
            路由明细
          </div>
        </div>
        <RouteList :includes="policy.routes_include || []" :excludes="policy.routes_exclude || []" />
        <div class="dns-block" v-if="policy.dns && policy.dns.length">
          <div class="kv-head">DNS 服务器（{{ policy.tunnel_all_dns ? "全部走隧道" : "按域名分流" }}）</div>
          <div v-for="d in policy.dns" :key="d" class="kv-item">{{ d }}</div>
        </div>
        <div class="dns-block" v-if="policy.split_dns_domains && policy.split_dns_domains.length">
          <div class="kv-head">Split-DNS 域名</div>
          <div v-for="d in policy.split_dns_domains" :key="d" class="kv-item">{{ d }}</div>
        </div>
        <div class="dns-block" v-if="policy.dynamic_split_tunneling && (policy.dynamic_split_include_domains?.length || policy.dynamic_split_exclude_domains?.length)">
          <div class="kv-head">域名拆分隧道</div>
          <div v-if="policy.dynamic_split_include_domains?.length" class="kv-item">包含域名：{{ policy.dynamic_split_include_domains.join(",") }}</div>
          <div v-if="policy.dynamic_split_exclude_domains?.length" class="kv-item">排除域名：{{ policy.dynamic_split_exclude_domains.join(",") }}</div>
        </div>
        <div class="dns-block" v-if="policy.default_domain || policy.rekey_time || policy.idle_timeout">
          <div class="kv-head">会话参数</div>
          <div v-if="policy.default_domain" class="kv-item">默认搜索域：{{ policy.default_domain }}</div>
          <div v-if="policy.rekey_time" class="kv-item">重协商间隔：{{ policy.rekey_time }} 秒</div>
          <div v-if="policy.idle_timeout" class="kv-item">空闲超时：{{ policy.idle_timeout }} 秒</div>
          <div v-if="policy.session_timeout && policy.session_timeout !== 'none'" class="kv-item">会话超时：{{
            policy.session_timeout }} 秒</div>
        </div>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed } from "vue";
import { usePolicyStore } from "../stores/policy";
import { formatBandwidth, formatTraffic, resetLabel, usePortalStore } from "../stores/portal";
import PolicyBadges from "../components/PolicyBadges.vue";
import RouteList from "../components/RouteList.vue";

const policyStore = usePolicyStore();
const portal = usePortalStore();
const policy = computed(() => policyStore.policy);
const currentPolicyName = computed(() => policyStore.policy?.policy_name || portal.currentPolicyName || "");
const currentGroup = computed(() => policyStore.policy?.group || portal.currentGroup || "");

const limits = computed(() => {
  const p = portal.effectivePolicy;
  if (!p) return [];
  const out: string[] = [];
  if (p.bandwidth > 0) out.push("下行 " + formatBandwidth(p.bandwidth));
  if (p.bandwidth_up > 0) out.push("上行 " + formatBandwidth(p.bandwidth_up));
  if (p.traffic_quota > 0) out.push("配额 " + formatTraffic(p.traffic_quota) + resetLabel(p.traffic_reset));
  if (p.acl_count > 0) out.push("ACL " + p.acl_count + " 条");
  return out;
});
</script>

<style scoped>
.policy-empty {
  margin-top: 80px;
}

.policy-panel {
  max-width: 720px;
  margin-bottom: 12px;
}

.policy-name {
  margin-bottom: 10px;
}

.policy-group {
  font-size: 12.5px;
  color: var(--text-secondary);
}

.dns-block {
  margin-top: 12px;
  border-top: 1px solid var(--glass-line);
  padding-top: 10px;
}

.kv-head {
  font-size: 11.5px;
  font-weight: 600;
  color: var(--text-regular);
  margin-bottom: 7px;
}

.kv-item {
  display: inline-block;
  font-size: 11.5px;
  font-family: ui-monospace, "SFMono-Regular", Menlo, monospace;
  padding: 3px 9px;
  border-radius: 6px;
  background: var(--state-blue-bg);
  border: 1px solid var(--glass-line);
  color: var(--text-primary);
  margin: 0 6px 6px 0;
}
</style>
