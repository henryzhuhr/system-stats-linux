<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watchEffect } from "vue";
import { useDashboardContext } from "../composables/useDashboard";
import { useReveal } from "../composables/useReveal";
import { deriveChart, paintChart } from "../lib/charts";
import type { MetricKey } from "../types";

const props = defineProps<{ metric: MetricKey }>();
const dash = useDashboardContext();
const canvas = ref<HTMLCanvasElement | null>(null);
let observer: ResizeObserver | undefined;
const ready = computed(() => {
  dash.historyRevision.value;
  return dash.history[props.metric].length > 0;
});
const reveal = useReveal(() => ready.value);

function paint(): void {
  const el = canvas.value;
  if (!el || !dash.s.value) return;
  const width = el.clientWidth;
  const height = el.clientHeight;
  if (!width || !height) return;
  const context = deriveChart({
    key: props.metric,
    large: false,
    width,
    height,
    snapshot: dash.s.value,
    history: dash.history[props.metric],
    minutes: dash.minutes.value,
    inspecting: "",
    theme: dash.theme,
  });
  paintChart(el, context, null, reveal.value);
}

onMounted(() => {
  const el = canvas.value;
  if (!el) return;
  observer = new ResizeObserver(paint);
  observer.observe(el);
  paint();
});
onBeforeUnmount(() => observer?.disconnect());

watchEffect(() => {
  dash.historyRevision.value;
  dash.s.value;
  dash.minutes.value;
  dash.theme.mode;
  props.metric;
  reveal.value;
  paint();
});
</script>

<template>
  <canvas
    ref="canvas"
    class="chart-canvas"
    :class="{ 'chart-ready': ready }"
  ></canvas>
</template>
