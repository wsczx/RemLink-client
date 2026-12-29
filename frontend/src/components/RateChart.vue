<template>
  <div class="chart">
    <div class="y-axis">
      <span>{{ fmt(max) }}</span>
      <span>{{ fmt(max / 2) }}</span>
      <span>0 KB/s</span>
    </div>
    <svg class="plot" viewBox="0 0 300 120" preserveAspectRatio="none" aria-hidden="true">
      <defs>
        <linearGradient id="rc-up" x1="0" y1="0" x2="0" y2="1">
          <stop offset="0%" stop-color="#409EFF" stop-opacity="0.45" />
          <stop offset="100%" stop-color="#409EFF" stop-opacity="0.02" />
        </linearGradient>
        <linearGradient id="rc-down" x1="0" y1="0" x2="0" y2="1">
          <stop offset="0%" stop-color="#22c55e" stop-opacity="0.4" />
          <stop offset="100%" stop-color="#22c55e" stop-opacity="0.02" />
        </linearGradient>
      </defs>
      <line v-for="y in [0, 60, 119]" :key="y" x1="0" :y1="y" x2="300" :y2="y" class="grid" />
      <path :d="upArea" fill="url(#rc-up)" />
      <path :d="downArea" fill="url(#rc-down)" />
      <polyline :points="upPoints" class="up-line" />
      <polyline :points="downPoints" class="down-line" />
    </svg>
    <div class="x-axis">
      <span>1分钟前</span>
      <span>30秒前</span>
      <span>现在</span>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from "vue";

const props = defineProps<{ history: Array<{ rx: number; tx: number }> }>();

const W = 300;
const H = 120;
const max = computed(() => {
  const peak = Math.max(10 * 1024, ...props.history.flatMap((p) => [p.rx, p.tx]));
  return Math.ceil(peak / (10 * 1024)) * (10 * 1024);
});

function coords(key: "rx" | "tx"): string {
  const h = props.history;
  if (h.length < 2) return "";
  return h
    .map((p, i) => `${(i / (h.length - 1)) * W},${H - (p[key] / max.value) * H}`)
    .join(" ");
}

function area(pts: string): string {
  if (!pts) return "";
  return `M0 ${H} L${pts.split(" ").join(" L")} L${W} ${H} Z`;
}

const upPoints = computed(() => coords("tx"));
const downPoints = computed(() => coords("rx"));
const upArea = computed(() => area(upPoints.value));
const downArea = computed(() => area(downPoints.value));

function fmt(n: number): string {
  if (n >= 1024 * 1024) return (n / 1024 / 1024).toFixed(0) + " MB/s";
  return Math.round(n / 1024) + " KB/s";
}
</script>

<style scoped>
.chart {
  position: relative;
  height: 150px;
  padding: 4px 0 18px 42px;
}

.y-axis {
  position: absolute;
  left: 0;
  top: 0;
  bottom: 18px;
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  font-size: 10px;
  color: var(--text-secondary);
  white-space: nowrap;
}

.plot {
  width: 100%;
  height: 100%;
  overflow: visible;
}

.grid {
  stroke: var(--glass-line);
  stroke-width: 1;
}

.up-line,
.down-line {
  fill: none;
  stroke-width: 2;
  stroke-linejoin: round;
  stroke-linecap: round;
  vector-effect: non-scaling-stroke;
}

.up-line {
  stroke: #409EFF;
}

.down-line {
  stroke: #22c55e;
}

.x-axis {
  position: absolute;
  left: 42px;
  right: 0;
  bottom: 0;
  display: flex;
  justify-content: space-between;
  font-size: 10px;
  color: var(--text-secondary);
}
</style>
