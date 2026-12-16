import {
  computed,
  inject,
  onBeforeUnmount,
  onMounted,
  reactive,
  ref,
  watch,
  watchEffect,
  type InjectionKey,
} from "vue";
import {
  accent as resolveAccent,
  colorKeys,
  defaults,
  metricKeys,
  specs,
  themeKey,
  themeLabels,
  tools,
} from "../specs";
import type {
  HistoryPoint,
  HistoryRow,
  MetricKey,
  PageKey,
  StatsSnapshot,
  ThemeColorKey,
  ThemeMode,
  ThemeState,
  TimeRange,
  ToolKey,
} from "../types";
import {
  breakdown as buildBreakdown,
  caption,
  channels,
  dataFor,
  detailRows,
  hardware,
  namesFor,
  point,
  primary,
} from "../lib/metrics";
import { historyState, missingHistory } from "../lib/history";
import { clock } from "../lib/format";

const refreshValues = ["0", "1", "2", "5", "10", "30", "60", "300"] as const;
const refreshKey = "stats.refreshSeconds";

function resolvePage(): PageKey | "" {
  const raw = window.location.pathname.split("/")[2] || "";
  if (metricKeys.includes(raw as MetricKey) || raw in tools) {
    return raw as PageKey;
  }
  return "";
}

function loadTheme(): ThemeState {
  const fallback = defaults();
  try {
    const raw = localStorage.getItem(themeKey);
    if (!raw) return fallback;
    const stored = { ...fallback, ...JSON.parse(raw) } as Partial<ThemeState>;
    const valid =
      stored &&
      (stored.mode === "mono" || stored.mode === "mix") &&
      Object.keys(fallback).every((key) => {
        if (key === "mode") return true;
        const value = stored[key as keyof ThemeState];
        return typeof value === "string" && /^#[a-f0-9]{6}$/i.test(value);
      });
    if (valid) return { ...fallback, ...stored } as ThemeState;
  } catch {
    // localStorage may be unavailable or contain invalid JSON.
  }
  return fallback;
}

async function getJson<T>(path: string): Promise<T> {
  const response = await fetch("/api/v1/" + path, {
    signal: AbortSignal.timeout(8000),
  });
  if (!response.ok) throw new Error("HTTP " + response.status);
  return (await response.json()) as T;
}

export function useDashboard() {
  const page = resolvePage();
  const metricPage = metricKeys.includes(page as MetricKey);
  const toolPage = page !== "" && page in tools;
  const isOverview = page === "";
  const selected = (metricPage ? page : "cpu") as MetricKey;
  const initialQuery = new URLSearchParams(window.location.search);
  const queryMinutes = Number(initialQuery.get("minutes"));
  const minutes = ref<TimeRange>(
    ([5, 15, 60] as number[]).includes(queryMinutes)
      ? (queryMinutes as TimeRange)
      : 15,
  );
  const inspecting = ref(
    metricPage ? initialQuery.get("device") || "" : "",
  );
  const s = ref<StatsSnapshot | null>(null);
  const busy = ref(false);
  const statusText = ref("正在连接");
  const statusLive = ref(false);
  const history = Object.fromEntries(
    metricKeys.map((key) => [key, [] as HistoryPoint[]]),
  ) as Record<MetricKey, HistoryPoint[]>;
  const historyRevision = ref(0);
  const now = ref(Date.now());
  const intervalSeconds = ref("5");
  try {
    const saved = localStorage.getItem(refreshKey);
    if (saved && (refreshValues as readonly string[]).includes(saved)) {
      intervalSeconds.value = saved;
    }
  } catch {
    // Keep the default interval if storage is unavailable.
  }

  const theme = reactive<ThemeState>(loadTheme());
  const savedHint = ref("自动保存到此浏览器");
  const pickerEntries = computed(() =>
    colorKeys(theme.mode).map((key) => ({
      key,
      label: themeLabels[key],
      value: theme[key],
    })),
  );
  watchEffect(() => {
    document.documentElement.style.setProperty(
      "--green",
      resolveAccent(theme, "cpu"),
    );
  });
  function accent(key: ThemeColorKey): string {
    return resolveAccent(theme, key);
  }
  function saveTheme(): void {
    try {
      localStorage.setItem(themeKey, JSON.stringify(theme));
      savedHint.value = "已保存到此浏览器";
    } catch {
      savedHint.value = "仅本次页面有效";
    }
  }
  function setThemeMode(mode: ThemeMode): void {
    theme.mode = mode;
    saveTheme();
  }
  function setThemeColor(key: ThemeColorKey, value: string): void {
    theme[key] = value;
    saveTheme();
  }
  function resetTheme(): void {
    Object.assign(theme, defaults());
    saveTheme();
  }

  const historyKeys: MetricKey[] = isOverview
    ? metricKeys
    : metricPage
      ? [selected]
      : [];

  function setStatus(text: string, live = false): void {
    statusText.value = text;
    statusLive.value = live;
  }
  function showRefreshStatus(): void {
    if (intervalSeconds.value === "0") setStatus("已暂停");
    else setStatus("实时监控", true);
  }
  function dataStatus(): void {
    if (!s.value) return;
    if (s.value.stale) setStatus("数据过期");
    else if (Object.values(s.value.modules).some((module) => module.status !== "ok"))
      setStatus("部分异常");
    else showRefreshStatus();
  }

  let timer: ReturnType<typeof setTimeout> | undefined;
  async function loadHistory(key: MetricKey, next: StatsSnapshot): Promise<void> {
    const state = historyState(key, next, history);
    if (!state) {
      if (history[key].length) {
        history[key] = [];
        historyRevision.value++;
      }
      return;
    }
    let changed = false;
    if (state.needs) {
      const rows = await getJson<HistoryRow[]>(
        "history?module=" +
          key +
          "&from=" +
          new Date(
            state.reset ? state.at - 3600000 : (state.prev ?? state.at),
          ).toISOString(),
      );
      const missing = missingHistory(key, state, rows);
      history[key] = state.reset
        ? missing
        : history[key].concat(missing);
      changed = true;
    }
    if (state.prev !== state.at) {
      history[key].push(point(key, state.at, dataFor(next, key)));
      changed = true;
    }
    history[key] = history[key].filter(
      (entry) => entry.t >= state.at - 3600000,
    );
    if (changed) historyRevision.value++;
  }

  async function refresh(): Promise<void> {
    if (busy.value) return;
    clearTimeout(timer);
    const started = performance.now();
    busy.value = true;
    try {
      const next = await getJson<StatsSnapshot>("stats");
      s.value = next;
      dataStatus();
      const pending: MetricKey[] = [];
      let showProgress = false;
      for (const key of historyKeys) {
        const state = historyState(key, next, history);
        if (state?.needs) {
          pending.push(key);
          if (state.reset) showProgress = true;
        }
      }
      const pendingSet = new Set(pending);
      let loaded = 0;
      let failed = false;
      for (const key of historyKeys) {
        if (showProgress && pendingSet.has(key))
          setStatus(`加载历史数据 ${loaded}/${pending.length}…`);
        try {
          await loadHistory(key, next);
        } catch {
          failed = true;
        }
        if (pendingSet.has(key)) {
          loaded++;
          if (showProgress)
            setStatus(`加载历史数据 ${loaded}/${pending.length}…`);
        }
      }
      if (failed) setStatus("部分历史加载失败");
      else dataStatus();
    } catch {
      setStatus("连接中断");
    } finally {
      busy.value = false;
      const period = Number(intervalSeconds.value) * 1000;
      if (period) {
        timer = setTimeout(
          () => void refresh(),
          Math.max(0, period - (performance.now() - started)),
        );
      }
    }
  }

  function syncURL(): void {
    const params = new URLSearchParams();
    if (inspecting.value) params.set("device", inspecting.value);
    if (minutes.value !== 15) params.set("minutes", String(minutes.value));
    window.history.replaceState(
      null,
      "",
      window.location.pathname + (params.size ? "?" + params : ""),
    );
  }
  function chooseDevice(id: string): void {
    inspecting.value = id;
    syncURL();
  }
  function setMinutes(value: TimeRange): void {
    minutes.value = value;
    syncURL();
  }
  function setIntervalValue(value: string): void {
    intervalSeconds.value = value;
    try {
      localStorage.setItem(refreshKey, value);
    } catch {
      // Keep the selection for this page.
    }
    clearTimeout(timer);
    if (value !== "0") void refresh();
    else if (statusLive.value) showRefreshStatus();
  }

  watch(
    [s, () => selected],
    () => {
      if (!metricPage || !s.value) return;
      const data = dataFor(s.value, selected);
      if (hardware(selected)) {
        if (!Object.prototype.hasOwnProperty.call(data || {}, inspecting.value)) {
          inspecting.value = primary(selected, data);
        }
      } else if (!namesFor(selected, data).includes(inspecting.value)) {
        inspecting.value = "";
      }
    },
    { immediate: true },
  );

  const deviceOptions = computed(() => {
    if (!metricPage) return [];
    const data = dataFor(s.value, selected);
    if (hardware(selected)) {
      return channels(selected, data).map(([id, value]) => ({
        value: id,
        label: caption(selected, id, value),
      }));
    }
    const names = namesFor(selected, data);
    return [
      {
        value: "",
        label: selected === "cpu" ? "全部核心" : "全部设备",
      },
      ...names.map((name) => ({ value: name, label: name })),
    ];
  });
  const showDevice = computed(() => {
    if (!metricPage) return false;
    const data = dataFor(s.value, selected);
    return hardware(selected)
      ? channels(selected, data).length > 0
      : namesFor(selected, data).length > 0;
  });
  const breakdownView = computed(() =>
    metricPage && s.value?.sampled_at
      ? buildBreakdown(selected, s.value, inspecting.value)
      : { sections: [] },
  );
  const detailsView = computed(() => detailRows(selected, s.value));
  const countText = computed(() =>
    selected === "cpu" ? detailsView.value.length + " 核" : "",
  );

  const name = computed(() => s.value?.host?.hostname || "主机概览");
  const info = computed(() => {
    if (!s.value) return "正在读取系统信息…";
    const host = s.value.host;
    if (!host) return "暂无主机信息";
    return [
      host.distribution,
      host.kernel,
      host.architecture,
      host.logical_cpus + " 逻辑核",
    ].join("   ·   ");
  });
  const updated = computed(() =>
    s.value?.sampled_at ? "更新于 " + clock(s.value.sampled_at) : "",
  );
  const uptime = computed(() => {
    const host = s.value?.host;
    if (!host) return "";
    const seconds = host.uptime_seconds ?? 0;
    return (
      "已运行 " +
      Math.floor(seconds / 86400) +
      " 天 " +
      Math.floor((seconds / 3600) % 24) +
      " 小时"
    );
  });
  const rate = computed(() =>
    s.value?.interval_seconds
      ? "每 " + s.value.interval_seconds + " 秒采样"
      : "",
  );
  const stampText = computed(() => statusText.value + " · " + updated.value);
  const localTime = computed(() => clock(now.value));
  const bluetoothText = computed(() => {
    const adapters = Object.entries(s.value?.bluetooth || {});
    return adapters.length ? adapters.length + " 个适配器" : "未提供";
  });
  const remoteText = computed(() => statusText.value);

  const navItems = computed(() => {
    const items = [
      {
        key: "",
        label: "← 总览",
        href: "/stats/",
        current: page === "",
      },
      ...metricKeys.map((key) => ({
        key,
        label: specs[key].label,
        href: "/stats/" + key + "/",
        current: page === key,
      })),
      ...(Object.keys(tools) as ToolKey[]).map((key) => ({
        key,
        label: tools[key],
        href: "/stats/" + key + "/",
        current: page === key,
      })),
    ];
    return items;
  });
  const navAccent = computed(() =>
    metricPage ? accent(selected) : "var(--green)",
  );

  watchEffect(() => {
    if (isOverview) document.title = "System Stats · 主机监控";
    else if (metricPage) document.title = specs[selected].label + " · System Stats";
    else document.title = tools[page as ToolKey] + " · System Stats";
  });

  let clockTimer: number | undefined;
  onMounted(() => {
    clockTimer = window.setInterval(() => {
      now.value = Date.now();
    }, 1000);
    void refresh();
  });
  onBeforeUnmount(() => {
    window.clearInterval(clockTimer);
    clearTimeout(timer);
  });

  return {
    page,
    metricPage,
    toolPage,
    isOverview,
    selected,
    historyKeys,
    minutes,
    inspecting,
    s,
    busy,
    statusText,
    statusLive,
    history,
    historyRevision,
    now,
    intervalSeconds,
    theme,
    savedHint,
    pickerEntries,
    accent,
    setThemeMode,
    setThemeColor,
    resetTheme,
    refresh,
    chooseDevice,
    setMinutes,
    setIntervalValue,
    deviceOptions,
    showDevice,
    breakdownView,
    detailsView,
    countText,
    name,
    info,
    updated,
    uptime,
    rate,
    stampText,
    localTime,
    bluetoothText,
    remoteText,
    navItems,
    navAccent,
  };
}

export type Dashboard = ReturnType<typeof useDashboard>;
export const dashboardKey: InjectionKey<Dashboard> = Symbol("dashboard");

export function useDashboardContext(): Dashboard {
  const dashboard = inject(dashboardKey);
  if (!dashboard) throw new Error("Dashboard context is missing");
  return dashboard;
}
