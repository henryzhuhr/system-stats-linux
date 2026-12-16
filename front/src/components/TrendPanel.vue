<script setup lang="ts">
import {
  computed,
  nextTick,
  onBeforeUnmount,
  onMounted,
  ref,
  watch,
  watchEffect,
} from "vue";
import { useDashboardContext } from "../composables/useDashboard";
import { useReveal } from "../composables/useReveal";
import {
  deriveChart,
  deriveLegend,
  deriveTooltip,
  paintChart,
} from "../lib/charts";
import { specs } from "../specs";
import type { TimeRange } from "../types";

const {
  selected,
  minutes,
  setMinutes,
  inspecting,
  s,
  history,
  historyRevision,
  theme,
} = useDashboardContext();

const ranges: { value: TimeRange; label: string }[] = [
  { value: 5, label: "5 分钟" },
  { value: 15, label: "15 分钟" },
  { value: 60, label: "1 小时" },
];
const canvas = ref<HTMLCanvasElement | null>(null);
const tooltipEl = ref<HTMLOutputElement | null>(null);
const width = ref(0);
const height = ref(0);
const hoverX = ref<number | null>(null);
const tooltipLeft = ref(0);
let observer: ResizeObserver | undefined;

const chartContext = computed(() => {
  historyRevision.value;
  return deriveChart({
    key: selected.value,
    large: true,
    width: width.value,
    height: height.value,
    snapshot: s.value,
    history: history[selected.value],
    minutes: minutes.value,
    inspecting: inspecting.value,
    theme,
  });
});
const ready = computed(() => {
  historyRevision.value;
  return history[selected.value].length > 0;
});
const reveal = useReveal(() => ready.value, 1100, () => selected.value);
const legendKey = computed(
  () => (s.value?.sampled_at ?? "initial") + (ready.value ? "-ready" : "-loading"),
);
const legend = computed(() =>
  s.value
    ? deriveLegend(chartContext.value)
    : { items: [], dashed: false },
);
const tooltip = computed(() =>
  s.value ? deriveTooltip(chartContext.value, hoverX.value) : null,
);

watch(
  tooltip,
  async (value) => {
    await nextTick();
    if (!value || !tooltipEl.value) return;
    const chartWidth = width.value;
    tooltipLeft.value = Math.max(
      0,
      Math.min(value.x + 8, chartWidth - tooltipEl.value.offsetWidth),
    );
  },
  { flush: "post", immediate: true },
);

function updateSize(): void {
  const el = canvas.value;
  if (!el) return;
  width.value = el.clientWidth;
  height.value = el.clientHeight;
}
onMounted(() => {
  const el = canvas.value;
  if (!el) return;
  observer = new ResizeObserver(updateSize);
  observer.observe(el);
  updateSize();
});
onBeforeUnmount(() => observer?.disconnect());

watchEffect(() => {
  const context = chartContext.value;
  const el = canvas.value;
  const hover = hoverX.value;
  if (s.value && el && context.width && context.height) {
    paintChart(el, context, hover, reveal.value);
  }
});
watch([selected, inspecting, minutes], () => {
  hoverX.value = null;
});

function onPointerMove(event: PointerEvent): void {
  if (reveal.value >= 1) hoverX.value = event.offsetX;
}
function onPointerLeave(): void {
  hoverX.value = null;
}
</script>

<template>
  <section class="panel trend">
    <div class="line">
      <h2 id="title">{{ specs[selected].trendTitle }}</h2>
      <div id="ranges">
        <button
          v-for="range in ranges"
          :key="range.value"
          type="button"
          :data-min="range.value"
          :aria-pressed="minutes === range.value"
          @click="setMinutes(range.value)"
        >
          {{ range.label }}
        </button>
      </div>
    </div>
    <div id="legend" :class="{ dashed: legend.dashed }">
      <span
        v-for="(item, index) in legend.items"
        :key="legendKey + '-' + index"
        class="data-value"
        :style="{ '--dot': item.dot }"
        >{{ item.label }}  {{ item.value }}</span
      >
    </div>
    <div class="plot">
      <canvas
        id="chart"
        ref="canvas"
        class="chart-canvas"
        :class="{ 'chart-ready': ready }"
        aria-label="历史趋势"
        @pointermove="onPointerMove"
        @pointerleave="onPointerLeave"
      ></canvas>
      <output
        v-if="tooltip"
        ref="tooltipEl"
        :style="{ left: tooltipLeft + 'px' }"
        >{{ tooltip.text }}</output
      >
    </div>
  </section>
</template>
