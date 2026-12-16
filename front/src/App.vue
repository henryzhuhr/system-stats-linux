<script setup lang="ts">
import { provide } from "vue";
import AppHeader from "./components/AppHeader.vue";
import DetailsPanel from "./components/DetailsPanel.vue";
import FilesystemPanel from "./components/FilesystemPanel.vue";
import InspectorPanel from "./components/InspectorPanel.vue";
import ModuleCards from "./components/ModuleCards.vue";
import PagesNav from "./components/PagesNav.vue";
import SummaryHeader from "./components/SummaryHeader.vue";
import ThemePanel from "./components/ThemePanel.vue";
import TrendPanel from "./components/TrendPanel.vue";
import UtilityPanel from "./components/UtilityPanel.vue";
import {
  dashboardKey,
  useDashboard,
} from "./composables/useDashboard";

const dashboard = useDashboard();
provide(dashboardKey, dashboard);

const {
  page,
  metricPage,
  isOverview,
  overviewMode,
  showInspector,
  selected,
  accent,
  rate,
  bluetoothText,
  localTime,
  remoteText,
} = dashboard;
</script>

<template>
  <AppHeader />
  <ThemePanel />
  <main class="wrap">
    <SummaryHeader />
    <ModuleCards v-if="isOverview" />
    <nav v-if="isOverview" id="tools" aria-label="辅助模块">
      <a href="/stats/bluetooth/"
        >蓝牙 <span id="bt">{{ bluetoothText }}</span></a
      ><a href="/stats/clock/"
        >时钟 <span id="localTime">{{ localTime }}</span></a
      ><a href="/stats/remote/"
        >远程 <span id="remote">{{ remoteText }}</span></a
      >
    </nav>
    <PagesNav v-if="page || showInspector" />
    <InspectorPanel v-if="showInspector" />
    <div
      v-if="isOverview && overviewMode"
      id="overview"
      class="grid"
      :style="{ '--accent': accent(selected) }"
    >
      <TrendPanel />
      <DetailsPanel />
    </div>
    <UtilityPanel />
    <FilesystemPanel v-if="isOverview || page === 'disk'" />
    <footer>System Stats <span id="rate">{{ rate }}</span></footer>
  </main>
</template>
