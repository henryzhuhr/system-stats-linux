<script setup lang="ts">
import { provide } from "vue";
import AppHeader from "./components/AppHeader.vue";
import FilesystemPanel from "./components/FilesystemPanel.vue";
import InspectorPanel from "./components/InspectorPanel.vue";
import ModuleCards from "./components/ModuleCards.vue";
import PagesNav from "./components/PagesNav.vue";
import SummaryHeader from "./components/SummaryHeader.vue";
import ThemePanel from "./components/ThemePanel.vue";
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
    <PagesNav v-if="page" />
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
    <InspectorPanel v-if="isOverview || metricPage" />
    <UtilityPanel />
    <FilesystemPanel v-if="isOverview || page === 'disk'" />
    <footer>System Stats <span id="rate">{{ rate }}</span></footer>
  </main>
</template>
