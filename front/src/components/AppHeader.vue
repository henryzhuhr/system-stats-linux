<script setup lang="ts">
import { computed } from "vue";
import { useDashboardContext } from "../composables/useDashboard";

const {
  statusText,
  statusLive,
  busy,
  refresh,
  intervalSeconds,
  setIntervalValue,
} = useDashboardContext();

const intervalModel = computed({
  get: () => intervalSeconds.value,
  set: (value: string) => setIntervalValue(value),
});

const refreshOptions = [
  ["0", "关闭"],
  ["1", "1s"],
  ["2", "2s"],
  ["5", "5s"],
  ["10", "10s"],
  ["30", "30s"],
  ["60", "1m"],
  ["300", "5m"],
];
</script>

<template>
  <header>
    <div class="wrap line">
      <div class="brand">
        <svg width="34" height="34" viewBox="0 0 34 34" fill="none">
          <rect width="34" height="34" rx="10" fill="#64eed1" />
          <path
            d="M6 18h5l4-10 5 18 3-10h5"
            stroke="#071817"
            stroke-width="2.6"
            stroke-linejoin="round"
            stroke-linecap="round"
          /></svg
        >System Stats <small>LINUX</small>
      </div>
      <div class="line right">
        <span id="status" role="status" :class="{ live: statusLive }">{{
          statusText
        }}</span
        ><button
          id="palette"
          type="button"
          popovertarget="theme"
          aria-label="自定义配色"
          title="自定义配色"
        >
          <svg
            viewBox="0 0 24 24"
            width="18"
            height="18"
            fill="none"
            stroke="currentColor"
            stroke-width="1.6"
            aria-hidden="true"
          >
            <path
              d="M12 2a10 10 0 1 0 0 20c3 0 3-2 2-4s0-4 3-4h2c5 0 4-12-7-12Z"
            />
            <g fill="currentColor" stroke="none">
              <circle cx="7" cy="12" r="1.5" />
              <circle cx="10" cy="7" r="1.5" />
              <circle cx="16" cy="8" r="1.5" />
            </g>
          </svg>
          <span>配色</span>
        </button>
        <div class="refresh">
          <button
            id="refresh"
            type="button"
            title="立即刷新"
            aria-label="立即刷新"
            :disabled="busy"
            @click="refresh()"
          >
            <svg
              width="16"
              height="16"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              stroke-width="2"
              stroke-linecap="round"
              stroke-linejoin="round"
              aria-hidden="true"
            >
              <path d="M21 4v6h-6M21 10a9 9 0 1 0 0 4" />
            </svg>
          </button>
          <select
            id="interval"
            v-model="intervalModel"
            title="自动刷新间隔"
            aria-label="自动刷新间隔"
          >
            <option
              v-for="[value, label] in refreshOptions"
              :key="value"
              :value="value"
            >
              {{ label }}
            </option>
          </select>
        </div>
      </div>
    </div>
  </header>
</template>
