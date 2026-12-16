import { createApp } from "vue";
import App from "./App.vue";
import "./styles.css";

document.documentElement.dataset.version = import.meta.env.VITE_APP_VERSION || "dev";
createApp(App).mount("#app");
