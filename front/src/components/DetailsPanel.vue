<script setup lang="ts">
import { useDashboardContext } from "../composables/useDashboard";
import { valid } from "../lib/format";
import { barWidth } from "../lib/metrics";
import { specs } from "../specs";

const { selected, detailsView, countText } = useDashboardContext();
</script>

<template>
  <section class="panel details">
    <div class="line">
      <h2 id="detailTitle">{{ specs[selected].detailTitle }}</h2>
      <span id="count">{{ countText }}</span>
    </div>
    <div id="rows">
      <template v-if="detailsView.length">
        <div
          v-for="(row, index) in detailsView"
          :key="index"
          class="row"
        >
          <span>{{ row.label }}</span>
          <i
            v-if="valid(row.percent)"
            :style="{ '--width': barWidth(row.percent) }"
          ></i>
          <span v-else></span>
          <b>{{ row.value }}</b>
        </div>
      </template>
      <p v-else>暂无可用数据</p>
    </div>
  </section>
</template>
