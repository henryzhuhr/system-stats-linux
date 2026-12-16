<script setup lang="ts">
import { computed } from "vue";
import { useDashboardContext } from "../composables/useDashboard";
import { specs, tools } from "../specs";
import type { MetricKey, ToolKey } from "../types";

const { page, toolPage, s, now, localTime, statusText } = useDashboardContext();

const title = computed(() =>
  toolPage ? tools[page as ToolKey] : "",
);
const rows = computed(() => {
  const snapshot = s.value;
  if (page === "bluetooth") {
    const adapters = Object.entries(snapshot?.bluetooth || {});
    if (!adapters.length) return [{ label: "蓝牙适配器", value: "未提供" }];
    return adapters.map(([name, value]) => ({
      label: name,
      value: value.state || "已检测",
    }));
  }
  if (page === "clock") {
    return [
      { label: "浏览器本地时间", value: localTime.value },
      {
        label: "UTC",
        value: new Date(now.value).toISOString().slice(11, 19),
      },
      {
        label: "最近采样 · UTC",
        value: snapshot?.sampled_at?.slice(11, 19) || "—",
      },
    ];
  }
  const list = [
    { label: "当前主机", value: snapshot?.host?.hostname || "—" },
    { label: "连接状态", value: statusText.value },
    {
      label: "采样间隔",
      value: snapshot?.interval_seconds
        ? snapshot.interval_seconds + " 秒"
        : "—",
    },
  ];
  for (const [name, module] of Object.entries(snapshot?.modules || {})) {
    list.push({
      label: specs[name as MetricKey]?.label || name,
      value: module.status,
    });
  }
  return list;
});
</script>

<template>
  <section v-if="toolPage" id="utility" aria-labelledby="utilityTitle">
    <div class="line">
      <h2 id="utilityTitle">{{ title }}</h2>
    </div>
    <div id="utilityRows">
      <div
        v-for="(row, index) in rows"
        :key="index"
        class="line"
      >
        <span>{{ row.label }}</span>
        <b>{{ row.value }}</b>
      </div>
    </div>
  </section>
</template>
