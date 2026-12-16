import vue from "@vitejs/plugin-vue";
import { defineConfig } from "vitest/config";

export default defineConfig({
  plugins: [vue()],
  server: {
    proxy: {
      "/api": "http://127.0.0.1:9110",
      "/healthz": "http://127.0.0.1:9110",
    },
  },
  test: {
    environment: "node",
    include: ["src/**/*.test.ts"],
  },
});
