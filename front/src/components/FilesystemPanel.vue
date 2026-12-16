<script setup lang="ts">
import { computed } from "vue";
import { useDashboardContext } from "../composables/useDashboard";
import { bytes, pct, valid } from "../lib/format";
import { barWidth } from "../lib/metrics";

const { s, accent } = useDashboardContext();

const mounts = computed(() =>
  Object.entries(s.value?.filesystem || {}).map(([path, value]) => ({
    path,
    ...value,
  })),
);
const mountsText = computed(
  () => mounts.value.length + " 个挂载点",
);

function cellAccent(usage: unknown): string {
  return valid(usage) && usage >= 90 ? "#ff896e" : accent("filesystem");
}
</script>

<template>
  <section class="panel fs">
    <div class="line">
      <h2>文件系统</h2>
      <span id="mounts">{{ mountsText }}</span>
    </div>
    <div class="scroll">
      <table>
        <thead>
          <tr>
            <th>挂载点</th>
            <th>类型</th>
            <th>已用 / 总容量</th>
            <th>可用空间</th>
            <th>使用率</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="mount in mounts" :key="mount.path">
            <td>{{ mount.path }}</td>
            <td>{{ mount.type }}</td>
            <td>{{ bytes(mount.used_bytes) }} / {{ bytes(mount.total_bytes) }}</td>
            <td>{{ bytes(mount.available_bytes) }}</td>
            <td>
              <div
                class="line"
                :style="{ '--accent': cellAccent(mount.usage_percent) }"
              >
                <i
                  :style="{ '--width': barWidth(mount.usage_percent) }"
                ></i>
                <span>{{
                  mount.status === "denied"
                    ? "无权限"
                    : pct(mount.usage_percent)
                }}</span>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </section>
</template>
