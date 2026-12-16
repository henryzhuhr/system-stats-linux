<script setup lang="ts">
import { ref } from "vue";
import { useDashboardContext } from "../composables/useDashboard";
import { pct, valid } from "../lib/format";
import { barWidth } from "../lib/metrics";
import { specs } from "../specs";
import type { CoreRow, SensorItem } from "../lib/metrics";
import TrendPanel from "./TrendPanel.vue";

const {
  selected,
  inspecting,
  deviceOptions,
  showDevice,
  breakdownView,
  chooseDevice,
  stampText,
  accent,
} = useDashboardContext();
const deviceEl = ref<HTMLSelectElement | null>(null);

function focusDevice(): void {
  document.querySelector("#pages")?.scrollIntoView();
  deviceEl.value?.focus({ preventScroll: true });
}
function onSensorClick(item: SensorItem): void {
  chooseDevice(item.id);
  focusDevice();
}
function onCoreClick(core: CoreRow): void {
  chooseDevice(core.id === inspecting.value ? "" : core.id);
  focusDevice();
}
function onDeviceChange(event: Event): void {
  chooseDevice((event.target as HTMLSelectElement).value);
}
</script>

<template>
  <section
    id="inspector"
    aria-labelledby="inspectTitle"
    :style="{ '--accent': accent(selected) }"
  >
    <div class="line inspectHead">
      <div>
        <h2 id="inspectTitle">{{ specs[selected].label }} 详情</h2>
        <span id="stamp">{{ stampText }}</span>
      </div>
      <select
        v-if="showDevice"
        id="device"
        ref="deviceEl"
        aria-label="筛选核心或设备"
        :value="inspecting"
        @change="onDeviceChange"
      >
        <option
          v-for="option in deviceOptions"
          :key="option.value"
          :value="option.value"
        >
          {{ option.label }}
        </option>
      </select>
    </div>
    <div id="focusChart"><TrendPanel /></div>
    <div id="breakdown">
      <p v-if="breakdownView.message">{{ breakdownView.message }}</p>
      <template v-else>
        <section
          v-for="(section, index) in breakdownView.sections"
          :key="index"
        >
          <h3>{{ section.title }}</h3>
          <template v-if="section.kind === 'sensors'">
            <span v-if="!section.items.length" class="sub">未提供</span>
            <button
              v-for="item in section.items"
              :key="item.id"
              type="button"
              class="sensorLine line"
              :aria-pressed="item.id === inspecting"
              @click="onSensorClick(item)"
            >
              <span>{{ item.text }}</span>
              <b>{{ item.value }}</b>
            </button>
          </template>
          <template v-else-if="section.kind === 'cores'">
            <button
              v-for="core in section.items"
              :key="core.id"
              type="button"
              class="core"
              :aria-pressed="core.id === inspecting"
              @click="onCoreClick(core)"
            >
              <span>{{ core.label }}</span>
              <i :style="{ '--width': barWidth(core.percent) }"></i>
              <b>{{ pct(core.percent) }}</b>
            </button>
          </template>
          <template v-else>
            <div
              v-for="(row, rowIndex) in section.rows"
              :key="rowIndex"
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
        </section>
      </template>
    </div>
  </section>
</template>
