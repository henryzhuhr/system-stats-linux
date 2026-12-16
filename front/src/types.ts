export type MetricKey =
  | "cpu"
  | "gpu"
  | "memory"
  | "disk"
  | "sensors"
  | "network"
  | "battery";

export type ToolKey = "bluetooth" | "clock" | "remote";
export type PageKey = MetricKey | ToolKey;
export type TimeRange = 5 | 15 | 60;
export type MaybeNumber = number | null | undefined;

export interface HostInfo {
  hostname?: string;
  distribution?: string;
  kernel?: string;
  architecture?: string;
  logical_cpus?: number;
  uptime_seconds?: number;
  load_average?: number[];
}

export interface ModuleStatus {
  sampled_at: string;
  status: string;
}

export interface CpuTimes {
  [field: string]: number | undefined;
  usage_percent?: number;
  user_percent?: number;
  nice_percent?: number;
  system_percent?: number;
  idle_percent?: number;
  iowait_percent?: number;
  irq_percent?: number;
  softirq_percent?: number;
  steal_percent?: number;
}

export type CpuData = Record<string, CpuTimes>;

export interface MemoryData {
  total_bytes?: number;
  used_bytes?: number;
  available_bytes?: number;
  cached_bytes?: number;
  usage_percent?: number;
  swap_total_bytes?: number;
  swap_used_bytes?: number;
  swap_usage_percent?: number;
}

export interface IoReading {
  read_bytes_per_second?: number;
  write_bytes_per_second?: number;
  read_iops?: number;
  write_iops?: number;
  busy_percent?: number;
  state?: string;
  rx_bytes_per_second?: number;
  tx_bytes_per_second?: number;
  rx_bytes?: number;
  tx_bytes?: number;
  rx_errors?: number;
  tx_errors?: number;
  rx_dropped?: number;
  tx_dropped?: number;
}

export type IoData = Record<string, IoReading>;

export interface HardwareReading {
  group?: string;
  label?: string;
  unit?: string;
  value?: number | null;
  percent?: number | null;
  state?: string;
  status?: string;
}

export type HardwareData = Record<string, HardwareReading>;

export interface FilesystemReading {
  type?: string;
  available_bytes?: number;
  total_bytes?: number;
  used_bytes?: number;
  usage_percent?: number;
  status?: string;
}

export interface BluetoothReading {
  percent?: number | null;
  state?: string;
}

export interface StatsSnapshot {
  sampled_at?: string;
  interval_seconds: number;
  stale: boolean;
  host?: HostInfo;
  modules: Record<string, ModuleStatus>;
  cpu?: CpuData;
  gpu?: HardwareData;
  memory?: MemoryData;
  disk?: IoData;
  network?: IoData;
  sensors?: HardwareData;
  battery?: HardwareData;
  filesystem?: Record<string, FilesystemReading>;
  bluetooth?: Record<string, BluetoothReading>;
}

export interface HistoryRow {
  sampled_at: string;
  data: Record<string, unknown>;
}

export interface HistoryPoint {
  t: number;
  v: MaybeNumber[];
  byDevice: Record<string, MaybeNumber[]>;
}

export type ThemeMode = "mono" | "mix";

export interface ThemeState {
  mode: ThemeMode;
  mono: string;
  cpu: string;
  gpu: string;
  memory: string;
  disk: string;
  sensors: string;
  network: string;
  battery: string;
  write: string;
  upload: string;
  filesystem: string;
}

export type ThemeColorKey = Exclude<keyof ThemeState, "mode">;
