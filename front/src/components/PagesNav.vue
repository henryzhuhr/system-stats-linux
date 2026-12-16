<script setup lang="ts">
import { nextTick, onMounted, ref, watch } from "vue";
import { useDashboardContext } from "../composables/useDashboard";
import { metricKeys } from "../specs";
import type { MetricKey } from "../types";

const {
  isOverview,
  selected,
  navItems,
  navAccent,
  selectMetric,
  showOverview,
} = useDashboardContext();
const nav = ref<HTMLElement | null>(null);

async function centerActive(): Promise<void> {
  await nextTick();
  const navEl = nav.value;
  const active = navEl?.querySelector<HTMLElement>('a[aria-current="page"]');
  if (navEl && active) {
    navEl.scrollLeft =
      active.offsetLeft - navEl.offsetLeft - navEl.clientWidth / 2 + active.offsetWidth / 2;
  }
}
onMounted(centerActive);
watch(selected, centerActive);

function onNavClick(event: MouseEvent, key: string): void {
  if (
    !isOverview ||
    event.button !== 0 ||
    event.metaKey ||
    event.ctrlKey ||
    event.shiftKey ||
    event.altKey
  ) {
    return;
  }
  if (key === "") {
    event.preventDefault();
    showOverview();
    return;
  }
  if (metricKeys.includes(key as MetricKey)) {
    event.preventDefault();
    selectMetric(key as MetricKey);
  }
}
</script>

<template>
  <nav
    id="pages"
    ref="nav"
    aria-label="监控模块"
    :style="{ '--accent': navAccent }"
  >
    <a
      v-for="item in navItems"
      :key="item.key"
      :href="item.href"
      :aria-current="item.current ? 'page' : undefined"
      @click="onNavClick($event, item.key)"
    >
      {{ item.label }}
    </a>
  </nav>
</template>
