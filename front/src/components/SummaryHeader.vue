<script setup lang="ts">
import { useDashboardContext } from "../composables/useDashboard";

const { name, info, updated, uptime } = useDashboardContext();
</script>

<template>
  <section class="line intro">
    <div>
      <h1 id="name">{{ name }}</h1>
      <div id="info">{{ info }}</div>
    </div>
    <div class="time">
      <span id="updated">{{ updated }}</span>
      <div id="uptime">{{ uptime }}</div>
    </div>
  </section>
</template>
