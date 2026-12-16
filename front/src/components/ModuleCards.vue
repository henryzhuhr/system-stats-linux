<script setup lang="ts">
import { computed } from "vue";
import { useDashboardContext } from "../composables/useDashboard";
import { hardware, primary, values } from "../lib/metrics";
import { bytes, pct, speed, unitValue } from "../lib/format";
import { metricKeys, specs } from "../specs";
import type { MetricKey } from "../types";
import MiniChart from "./MiniChart.vue";

const {
  s,
  selected,
  accent,
  overviewMode,
  selectMetric,
  showOverview,
} = useDashboardContext();

interface CardView {
  key: MetricKey;
  label: string;
  icon: string;
  number: string;
  unit: string;
  sub: string;
  accent: string;
  featured: boolean;
  valueKey: string;
}

const cards = computed<CardView[]>(() => {
  const snapshot = s.value;
  // Keep the key stable across samples so the entrance animation only runs
  // when data first arrives, not on every refresh.
  const valueKey = snapshot ? "ready" : "initial";
  return metricKeys.map((key) => {
    const spec = specs[key];
    if (!snapshot) {
      return {
        key,
        label: spec.label,
        icon: spec.icon,
        number: "—",
        unit: "",
        sub: "等待采样",
        accent: accent(key),
        featured: !overviewMode.value && key === selected.value,
        valueKey,
      };
    }
    const data = snapshot?.[key] as Record<string, any> | undefined;
    const [first, second] = values(key, data);
    let number = "—";
    let unit = "";
    let sub = "";
    if (hardware(key)) {
      const id = primary(key, data);
      const reading = data?.[id];
      const parts = unitValue(first, reading?.unit)
        .replace("%", " %")
        .split(" ");
      number = parts[0] ?? "—";
      unit = parts[1] ?? "";
      sub = reading
        ? reading.label || id + (reading.state ? " · " + reading.state : "")
        : snapshot?.modules?.[key]
          ? "未提供"
          : "未启用";
    } else {
      const parts = (
        spec.secondaryLabel ? speed(first) : pct(first).replace("%", " %")
      ).split(" ");
      number = parts[0] ?? "—";
      unit = parts[1] ?? "";
      sub = !data
        ? snapshot?.modules?.[key]
          ? "采集异常"
          : "未启用"
        : key === "cpu"
          ? "平均负载  " +
            (snapshot?.host?.load_average
              ?.map((value) => value.toFixed(2))
              .join("   ") || "—")
          : key === "memory"
            ? bytes(snapshot?.memory?.used_bytes) +
              " / " +
              bytes(snapshot?.memory?.total_bytes)
            : spec.primaryLabel +
              "  ·  " +
              spec.secondaryLabel +
              " " +
              speed(second);
    }
    return {
      key,
      label: spec.label,
      icon: spec.icon,
      number,
      unit,
      sub,
      accent: accent(key),
      featured: !overviewMode.value && key === selected.value,
      valueKey,
    };
  });
});

function onCardClick(event: MouseEvent, key: MetricKey): void {
  if (
    event.button !== 0 ||
    event.metaKey ||
    event.ctrlKey ||
    event.shiftKey ||
    event.altKey
  ) {
    return;
  }
  event.preventDefault();
  selectMetric(key);
}

function onOverviewClick(event: MouseEvent): void {
  if (
    event.button !== 0 ||
    event.metaKey ||
    event.ctrlKey ||
    event.shiftKey ||
    event.altKey
  ) {
    return;
  }
  event.preventDefault();
  showOverview();
}
</script>

<template>
  <div id="cards" aria-label="选择监控指标">
    <a
      class="card overview-card"
      :class="{ featured: overviewMode }"
      :style="{ '--accent': accent('cpu') }"
      href="/"
      title="查看系统总览"
      @click="onOverviewClick"
    >
      <span class="line">
        <svg
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
          stroke-width="1.8"
          stroke-linecap="round"
          stroke-linejoin="round"
          aria-hidden="true"
        >
          <rect x="3" y="3" width="7" height="7" rx="1.5" />
          <rect x="14" y="3" width="7" height="7" rx="1.5" />
          <rect x="3" y="14" width="7" height="7" rx="1.5" />
          <rect x="14" y="14" width="7" height="7" rx="1.5" />
        </svg>
        总览
      </span>
      <strong>主机</strong>
      <em>概览</em>
      <span class="sub">{{
        overviewMode ? "当前总览" : "返回系统总览"
      }}</span>
      <div class="overview-bars" aria-hidden="true">
        <span
          v-for="key in metricKeys"
          :key="key"
          class="overview-bar"
          :style="{ background: accent(key) }"
        ></span>
      </div>
    </a>
    <a
      v-for="card in cards"
      :key="card.key"
      class="card"
      :class="{ featured: card.featured }"
      :style="{ '--accent': card.accent }"
      :href="'/stats/' + card.key + '/'"
      :title="'查看' + card.label + '详情'"
      @click="onCardClick($event, card.key)"
    >
      <span class="line">
        <svg
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
          stroke-width="1.8"
          stroke-linecap="round"
          stroke-linejoin="round"
        >
          <path :d="card.icon" /></svg
        >{{ card.label }}
      </span>
      <strong
        ><span :key="card.valueKey" class="data-value">{{
          card.number
        }}</span></strong
      >
      <em
        ><span :key="card.valueKey" class="data-value">{{
          card.unit
        }}</span></em
      >
      <span class="sub"
        ><span :key="card.valueKey" class="data-value">{{
          card.sub
        }}</span></span
      >
      <MiniChart :metric="card.key" />
    </a>
  </div>
</template>
