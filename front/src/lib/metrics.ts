import { groups, hardwareKeys, specs } from "../specs";
import type {
  CpuTimes,
  HardwareReading,
  HistoryPoint,
  IoReading,
  MetricKey,
  StatsSnapshot,
} from "../types";
import { bytes, pct, speed, unitValue, valid } from "./format";

export type DataRecord = Record<string, any>;

export interface StatRow {
  label: string;
  value: string;
  percent?: number | null;
}

export interface CoreRow {
  id: string;
  label: string;
  percent?: number;
}

export interface SensorItem {
  id: string;
  text: string;
  value: string;
}

export type BreakdownSection =
  | { kind: "stats"; title: string; rows: StatRow[] }
  | { kind: "sensors"; title: string; items: SensorItem[] }
  | { kind: "cores"; title: string; items: CoreRow[] };

export interface Breakdown {
  message?: string;
  sections: BreakdownSection[];
}

export function dataFor(
  snapshot: StatsSnapshot | null | undefined,
  key: MetricKey,
): DataRecord | undefined {
  return (snapshot?.[key] as DataRecord | undefined) ?? undefined;
}

export function hardware(key: MetricKey): boolean {
  return hardwareKeys.includes(key);
}

export function channels(
  key: MetricKey,
  data: DataRecord | undefined,
): [string, HardwareReading][] {
  return Object.entries((data || {}) as Record<string, HardwareReading>).sort(
    ([a, x], [b, y]) => {
      if (key === "sensors") {
        const order = Object.keys(groups);
        const diff =
          order.indexOf(x.group ?? "") - order.indexOf(y.group ?? "");
        if (diff) return diff;
      }
      return a.localeCompare(b, "en", { numeric: true });
    },
  );
}

export function primary(key: MetricKey, data: DataRecord | undefined): string {
  const entries = channels(key, data);
  return (
    (entries.find(([, value]) => valid(value.value ?? value.percent)) ||
      entries[0])?.[0] || ""
  );
}

export function caption(
  key: MetricKey,
  id: string,
  value: HardwareReading,
): string {
  if (key !== "sensors") return id;
  const hw = id.split(":").at(-2) ?? "";
  return (value.label || id) + " · " + hw;
}

export function values(key: MetricKey, data: DataRecord | undefined): (number | null | undefined)[] {
  if (hardware(key)) {
    const value = data?.[primary(key, data)];
    return [value?.value ?? value?.percent];
  }
  if (key === "cpu") return [data?.cpu?.usage_percent];
  if (key === "memory") return [data?.usage_percent];
  const fields = key === "disk" ? ["read", "write"] : ["rx", "tx"];
  return fields.map((field) => {
    const list = Object.values(data || {})
      .map((value) => value[field + "_bytes_per_second"])
      .filter(valid);
    return list.length ? list.reduce((a, b) => a + b, 0) : null;
  });
}

export function point(
  key: MetricKey,
  timestamp: number,
  data: DataRecord | undefined,
): HistoryPoint {
  const byDevice: Record<string, (number | null | undefined)[]> =
    Object.create(null);
  if (key !== "memory") {
    for (const [name, value] of Object.entries(data || {})) {
      if (name === "cpu" && key === "cpu") continue;
      byDevice[name] =
        key === "cpu"
          ? [value?.usage_percent]
          : values(key, { device: value });
    }
  }
  return { t: timestamp, v: values(key, data), byDevice };
}

export function namesFor(key: MetricKey, data: DataRecord | undefined): string[] {
  if (key === "memory") return [];
  return Object.keys(data || {})
    .filter((name) => key !== "cpu" || /^cpu\d+$/.test(name))
    .sort((a, b) => a.localeCompare(b, "en", { numeric: true }));
}

export function barWidth(value: unknown): string {
  return (valid(value) ? Math.min(100, Math.max(0, value)) : 0) + "%";
}

const cpuTimeLabels: [string, string][] = [
  ["user", "用户"],
  ["system", "系统"],
  ["idle", "空闲"],
  ["iowait", "I/O 等待"],
  ["nice", "低优先级"],
  ["irq", "硬中断"],
  ["softirq", "软中断"],
  ["steal", "虚拟化等待"],
];

const memoryFields: [string, string][] = [
  ["总容量", "total"],
  ["已使用", "used"],
  ["可用", "available"],
  ["缓存", "cached"],
  ["交换空间", "swap_total"],
  ["交换已用", "swap_used"],
];

function stat(
  label: string,
  value: string,
  percent?: number | null,
): StatRow {
  return { label, value, percent };
}

export function detailRows(
  key: MetricKey,
  snapshot: StatsSnapshot | null | undefined,
): StatRow[] {
  const data = dataFor(snapshot, key) || {};
  const rows: StatRow[] = [];
  if (key === "cpu") {
    for (const name of namesFor(key, data)) {
      rows.push(
        stat(
          "CPU " + name.slice(3),
          pct(data[name]?.usage_percent),
          data[name]?.usage_percent,
        ),
      );
    }
  } else if (key === "memory" && snapshot?.memory) {
    for (const [label, field] of memoryFields) {
      rows.push(stat(label, bytes(data[field + "_bytes"])));
    }
  } else if (key === "disk" || key === "network") {
    for (const [name, value] of Object.entries(data)) {
      const [a, b] = values(key, { device: value });
      rows.push(
        stat(
          name,
          key === "disk"
            ? "忙碌 " + pct(value.busy_percent)
            : value.state,
          value.busy_percent,
        ),
      );
      rows.push(
        stat(
          specs[key].primaryLabel + " / " + specs[key].secondaryLabel,
          speed(a) + " / " + speed(b),
        ),
      );
    }
  }
  return rows;
}

export function breakdown(
  key: MetricKey,
  snapshot: StatsSnapshot | null | undefined,
  inspecting: string,
): Breakdown {
  const data = dataFor(snapshot, key);
  if (!data || !Object.keys(data).length) {
    return {
      message: data
        ? "未检测到设备"
        : snapshot?.modules?.[key]
          ? "暂时无法采集"
          : "该模块未启用",
      sections: [],
    };
  }

  if (hardware(key)) {
    const entries = channels(key, data);
    const sectionDefs: [string, string][] =
      key === "sensors"
        ? Object.entries(groups)
        : [["", specs[key].detailTitle]];
    return {
      sections: sectionDefs.map(([kind, title]) => ({
        kind: "sensors" as const,
        title,
        items: entries
          .filter(([, value]) => !kind || value.group === kind)
          .map(([id, value]) => {
            const reading = value.value ?? value.percent;
            return {
              id,
              text: caption(key, id, value) + (value.state ? " · " + value.state : ""),
              value: valid(reading)
                ? unitValue(reading, value.unit)
                : value.status === "denied"
                  ? "无权限"
                  : "无读数",
            };
          }),
      })),
    };
  }

  if (key === "cpu") {
    const names = namesFor(key, data);
    const summary = (data[inspecting || "cpu"] || {}) as CpuTimes;
    return {
      sections: [
        {
          kind: "stats",
          title: "处理器时间分布",
          rows: cpuTimeLabels.map(([field, label]) =>
            stat(label, pct(summary[field + "_percent"]), summary[field + "_percent"]),
          ),
        },
        {
          kind: "cores",
          title: "逻辑核心 · " + names.length,
          items: names.map((name) => ({
            id: name,
            label: "CPU " + name.slice(3),
            percent: data[name]?.usage_percent,
          })),
        },
      ],
    };
  }

  if (key === "memory") {
    return {
      sections: [
        {
          kind: "stats",
          title: "物理内存",
          rows: [
            stat("使用率", pct(data.usage_percent), data.usage_percent),
            stat("总容量", bytes(data.total_bytes)),
            stat("已使用", bytes(data.used_bytes)),
            stat("可用", bytes(data.available_bytes)),
            stat("缓存", bytes(data.cached_bytes)),
          ],
        },
        {
          kind: "stats",
          title: "交换空间",
          rows: [
            stat(
              "使用率",
              data.swap_total_bytes === 0 ? "未启用" : pct(data.swap_usage_percent),
              data.swap_usage_percent,
            ),
            stat("总容量", bytes(data.swap_total_bytes)),
            stat("已使用", bytes(data.swap_used_bytes)),
            stat("可用", bytes(data.swap_total_bytes - data.swap_used_bytes)),
          ],
        },
      ],
    };
  }

  const names = namesFor(key, data);
  const selected = inspecting ? [inspecting] : names;
  return {
    sections: selected.map((name) => {
      const value = data[name] as IoReading;
      const [a, b] = values(key, { device: value });
      const rows = [
        stat(specs[key].primaryLabel, speed(a)),
        stat(specs[key].secondaryLabel ?? "", speed(b)),
      ];
      if (key === "disk") {
        rows.push(
          stat("忙碌率", pct(value.busy_percent), value.busy_percent),
          stat("读取 IOPS", value.read_iops?.toFixed(1) ?? "—"),
          stat("写入 IOPS", value.write_iops?.toFixed(1) ?? "—"),
        );
      } else {
        rows.push(
          stat("链路状态", value.state ?? "—"),
          stat("累计接收", bytes(value.rx_bytes)),
          stat("累计发送", bytes(value.tx_bytes)),
          stat(
            "错误 · 收 / 发",
            (value.rx_errors ?? "—") + " / " + (value.tx_errors ?? "—"),
          ),
          stat(
            "丢包 · 收 / 发",
            (value.rx_dropped ?? "—") + " / " + (value.tx_dropped ?? "—"),
          ),
        );
      }
      return { kind: "stats" as const, title: name, rows };
    }),
  };
}
