<script setup lang="ts">
import { computed } from "vue";
import { useDashboardContext } from "../composables/useDashboard";
import { accentPresets } from "../specs";
import type { ThemeColorKey } from "../types";

const {
  theme,
  savedHint,
  pickerEntries,
  setThemeMode,
  setThemeColor,
  resetTheme,
} = useDashboardContext();

function onPickerInput(key: ThemeColorKey, event: Event): void {
  setThemeColor(key, (event.target as HTMLInputElement).value);
}

const activePreset = computed(() => {
  const current = theme.mono.toLowerCase();
  return (
    accentPresets.find((preset) => preset.color.toLowerCase() === current)?.key ??
    "custom"
  );
});

function onPresetChange(event: Event): void {
  const selected = accentPresets.find(
    (preset) => preset.key === (event.target as HTMLSelectElement).value,
  );
  if (selected) setThemeColor("mono", selected.color);
}
</script>

<template>
  <section id="theme" popover aria-label="配色设置">
    <div class="line">
      <h2>仪表盘配色</h2>
      <button id="reset" type="button" @click="resetTheme">恢复默认</button>
    </div>
    <div id="modes">
      <button
        type="button"
        :aria-pressed="theme.mode === 'mono'"
        @click="setThemeMode('mono')"
      >
        单色
      </button>
      <button
        type="button"
        :aria-pressed="theme.mode === 'mix'"
        @click="setThemeMode('mix')"
      >
        混色
      </button>
    </div>
    <div id="pickers">
      <label v-for="entry in pickerEntries" :key="entry.key" class="line">
        {{ entry.label }}
        <code>{{ entry.value.toUpperCase() }}</code>
        <input
          type="color"
          :value="entry.value"
          :aria-label="entry.label"
          @input="onPickerInput(entry.key, $event)"
        />
      </label>
    </div>
    <label v-if="theme.mode === 'mono'" class="presetField" for="monoPreset">
      <span>预设方案</span>
      <select id="monoPreset" :value="activePreset" @change="onPresetChange">
        <option value="custom" disabled>自定义</option>
        <option
          v-for="preset in accentPresets"
          :key="preset.key"
          :value="preset.key"
        >
          {{ preset.label }} · {{ preset.color.toUpperCase() }}
        </option>
      </select>
    </label>
    <div class="line">
      <span id="saved">{{ savedHint }}</span>
      <button
        type="button"
        popovertarget="theme"
        popovertargetaction="hide"
      >
        完成
      </button>
    </div>
  </section>
</template>
