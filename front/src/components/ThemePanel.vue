<script setup lang="ts">
import { useDashboardContext } from "../composables/useDashboard";
import { defaultReferences } from "../specs";
import type { ThemeColorKey } from "../types";

const {
  theme,
  savedHint,
  pickerEntries,
  setThemeMode,
  setThemeColor,
  resetTheme,
} = useDashboardContext();

const references = defaultReferences();

function onPickerInput(key: ThemeColorKey, event: Event): void {
  setThemeColor(key, (event.target as HTMLInputElement).value);
}

function isReferenceActive(color: string): boolean {
  return theme.mono.toLowerCase() === color.toLowerCase();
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
    <div v-if="theme.mode === 'mono'" id="references">
      <span class="refTitle">默认参考</span>
      <div class="refGrid" role="group" aria-label="默认参考色">
        <button
          v-for="reference in references"
          :key="reference.key"
          type="button"
          class="refColor"
          :style="{ '--swatch': reference.color }"
          :title="reference.label + ' · ' + reference.color.toUpperCase()"
          :aria-pressed="isReferenceActive(reference.color)"
          @click="setThemeColor('mono', reference.color)"
        >
          <span class="swatch" aria-hidden="true"></span>
          <span>{{ reference.label }}</span>
        </button>
      </div>
    </div>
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
