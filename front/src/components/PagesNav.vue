<script setup lang="ts">
import { nextTick, onMounted, ref } from "vue";
import { useDashboardContext } from "../composables/useDashboard";

const { page, navItems, navAccent } = useDashboardContext();
const nav = ref<HTMLElement | null>(null);

onMounted(async () => {
  await nextTick();
  const navEl = nav.value;
  const active = navEl?.querySelector<HTMLElement>('a[aria-current="page"]');
  if (navEl && active) {
    navEl.scrollLeft =
      active.offsetLeft - navEl.offsetLeft - navEl.clientWidth / 2 + active.offsetWidth / 2;
  }
});
</script>

<template>
  <nav
    v-if="page"
    id="pages"
    ref="nav"
    aria-label="监控模块"
    :style="{ '--accent': navAccent }"
  >
    <a
      v-for="item in navItems"
      :key="item.key"
      :href="item.href"
      :aria-current="item.current ? 'page' : undefined"
    >
      {{ item.label }}
    </a>
  </nav>
</template>
