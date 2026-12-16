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
const fullscreen = ref(false);
let observer: ResizeObserver | undefined;
let previousOverflow = "";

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
  () => selected.value + (ready.value ? "-ready" : "-loading"),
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
onBeforeUnmount(() => {
  observer?.disconnect();
  closeFullscreen();
});

function onFullscreenKey(event: KeyboardEvent): void {
  if (event.key === "Escape") closeFullscreen();
}
function openFullscreen(): void {
  if (fullscreen.value) return;
  previousOverflow = document.documentElement.style.overflow;
  document.documentElement.style.overflow = "hidden";
  fullscreen.value = true;
  window.addEventListener("keydown", onFullscreenKey);
}
function closeFullscreen(): void {
  if (!fullscreen.value) return;
  fullscreen.value = false;
  document.documentElement.style.overflow = previousOverflow;
  window.removeEventListener("keydown", onFullscreenKey);
}
function toggleFullscreen(): void {
  if (fullscreen.value) closeFullscreen();
  else openFullscreen();
}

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
  <section
    class="panel trend"
    :class="{ fullscreen }"
    :role="fullscreen ? 'dialog' : undefined"
    :aria-modal="fullscreen ? 'true' : undefined"
    :aria-labelledby="fullscreen ? 'title' : undefined"
  >
    <div class="line">
      <h2 id="title">{{ specs[selected].trendTitle }}</h2>
      <div class="trendTools">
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
        <button
          class="trendExpand"
          type="button"
          :title="fullscreen ? '退出全屏（Esc）' : '全屏查看'"
          :aria-label="fullscreen ? '退出全屏' : '全屏查看趋势图'"
          :aria-pressed="fullscreen"
          @click="toggleFullscreen"
        >
          <svg
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            stroke-width="1.8"
            stroke-linecap="round"
            stroke-linejoin="round"
            aria-hidden="true"
          >
            <path
              v-if="fullscreen"
              d="M8 3v5H3M21 3v5h-5M3 21v-5h5M21 21v-5h-5"
            />
            <path v-else d="M8 3H3v5M21 8V3h-5M3 16v5h5M16 21h5v-5" />
          </svg>
          <span>{{ fullscreen ? "退出全屏" : "全屏" }}</span>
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
