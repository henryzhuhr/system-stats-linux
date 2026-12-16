import type {
  MetricKey,
  ThemeColorKey,
  ThemeState,
  ToolKey,
} from "./types";

export interface ModuleSpec {
  label: string;
  trendTitle: string;
  detailTitle: string;
  color: string;
  primaryLabel: string;
  icon: string;
  secondaryLabel?: string;
}

export const specs: Record<MetricKey, ModuleSpec> = {
  cpu: {
    label: "CPU",
    trendTitle: "CPU 使用率",
    detailTitle: "逻辑核心",
    color: "#64eed1",
    primaryLabel: "使用率",
    icon: "M5 5h14v14H5z M9 9h6v6H9z M9 2v3m6-3v3M9 19v3m6-3v3M2 9h3m-3 6h3M19 9h3m-3 6h3",
  },
  gpu: {
    label: "GPU",
    trendTitle: "GPU 使用率",
    detailTitle: "图形设备",
    color: "#79d7ff",
    primaryLabel: "使用率",
    icon: "M2 5h20v14H2z M6 9h7v6H6z M17 9h2m-2 4h2",
  },
  memory: {
    label: "内存",
    trendTitle: "内存使用率",
    detailTitle: "内存分配",
    color: "#ad97ff",
    primaryLabel: "使用率",
    icon: "M2 6h20v11H2z M6 10v3m4-3v3m4-3v3m4-3v3M6 17v2m4-2v2m4-2v2m4-2v2",
  },
  disk: {
    label: "磁盘 I/O",
    trendTitle: "磁盘吞吐量",
    detailTitle: "块设备",
    color: "#ffb46b",
    primaryLabel: "读取",
    icon: "M2 13l3-9h14l3 9v6H2z M2 13h20M6 16h1m3 0h1",
    secondaryLabel: "写入",
  },
  sensors: {
    label: "传感器",
    trendTitle: "传感器趋势",
    detailTitle: "温度与转速",
    color: "#fc927e",
    primaryLabel: "读数",
    icon: "M9 14V5a3 3 0 0 1 6 0v9a5 5 0 1 1-6 0 M12 9v9 M18 6h3m-3 4h2",
  },
  network: {
    label: "网络",
    trendTitle: "网络吞吐量",
    detailTitle: "网络接口",
    color: "#69adff",
    primaryLabel: "下载",
    icon: "M7 3v17m-5-5 5 5 5-5M17 21V4m-5 5 5-5 5 5",
    secondaryLabel: "上传",
  },
  battery: {
    label: "电池",
    trendTitle: "剩余电量",
    detailTitle: "电池状态",
    color: "#aed87d",
    primaryLabel: "电量",
    icon: "M2 6h17v12H2z M22 10v4M6 10v4m4-4v4",
  },
};

export const metricKeys = Object.keys(specs) as MetricKey[];

export const tools: Record<ToolKey, string> = {
  bluetooth: "蓝牙",
  clock: "时钟",
  remote: "远程",
};

export const hardwareKeys: readonly MetricKey[] = ["gpu", "battery", "sensors"];

export const groups = {
  cpu: "CPU 温度",
  gpu: "GPU 温度",
  memory: "内存温度",
  disk: "磁盘温度",
  other: "其他热区",
  fan: "风扇转速",
} as const;

export const themeKey = "system-stats.palette.v1";

export function defaults(): ThemeState {
  return {
    mode: "mix",
    mono: "#64eed1",
    ...Object.fromEntries(metricKeys.map((key) => [key, specs[key].color])),
    write: "#f38fb7",
    upload: "#f38fb7",
    filesystem: "#64eed1",
  } as ThemeState;
}

export const themeLabels: Record<ThemeColorKey, string> = {
  mono: "统一强调色",
  cpu: "CPU",
  gpu: "GPU",
  memory: "内存",
  disk: "磁盘读取",
  sensors: "传感器",
  network: "网络下载",
  battery: "电池",
  write: "磁盘写入",
  upload: "网络上传",
  filesystem: "文件系统",
};

export function accent(theme: ThemeState, key: ThemeColorKey): string {
  return theme.mode === "mono" ? theme.mono : theme[key];
}

export function colorKeys(mode: ThemeState["mode"]): ThemeColorKey[] {
  return mode === "mono" ? ["mono"] : [
    "cpu",
    "gpu",
    "memory",
    "disk",
    "sensors",
    "network",
    "battery",
    "write",
    "upload",
    "filesystem",
  ];
}

export interface AccentPreset {
  key: string;
  label: string;
  color: string;
}

export const accentPresets: AccentPreset[] = [
  { key: "default", label: "默认（薄荷绿）", color: defaults().mono },
  { key: "sky", label: "晴空蓝", color: specs.gpu.color },
  { key: "violet", label: "紫罗兰", color: specs.memory.color },
  { key: "amber", label: "琥珀橙", color: specs.disk.color },
  { key: "coral", label: "珊瑚红", color: specs.sensors.color },
  { key: "ocean", label: "海洋蓝", color: specs.network.color },
  { key: "lime", label: "青柠绿", color: specs.battery.color },
  { key: "sakura", label: "樱花粉", color: defaults().write },
];
