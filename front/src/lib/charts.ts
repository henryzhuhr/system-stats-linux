import { accent, specs } from "../specs";
import type {
  HistoryPoint,
  MaybeNumber,
  MetricKey,
  StatsSnapshot,
  ThemeState,
} from "../types";
import { clock, pct, speed, unitValue, valid } from "./format";
import { hardware, primary } from "./metrics";

export interface ChartPoint {
  t: number;
  v: MaybeNumber[];
}

export interface ChartContext {
  key: MetricKey;
  large: boolean;
  width: number;
  height: number;
  list: ChartPoint[];
  colors: [string, string];
  fmt: (value: MaybeNumber) => string;
  unit?: string;
  left: number;
  right: number;
  base: number;
  bottom: number;
  top: number;
  first: number;
  last: number;
  span: number;
  intervalMs: number;
  hasModuleData: boolean;
  x: (timestamp: number) => number;
  y: (value: number) => number;
}

export interface ChartInput {
  key: MetricKey;
  large: boolean;
  width: number;
  height: number;
  snapshot: StatsSnapshot | null;
  history: HistoryPoint[];
  minutes: number;
  inspecting: string;
  theme: ThemeState;
}

export interface LegendItem {
  label: string;
  value: string;
  dot: string;
}

export interface Legend {
  items: LegendItem[];
  dashed: boolean;
}

export interface Tooltip {
  text: string;
  x: number;
}

export function pointsFor(
  history: HistoryPoint[],
  minutes: number,
): HistoryPoint[] {
  const end = history.at(-1)?.t || 0;
  return history.filter((entry) => entry.t >= end - minutes * 60000);
}

export function deriveChart(input: ChartInput): ChartContext {
  const { key, large, snapshot, theme } = input;
  const cfg = specs[key];
  const data = snapshot?.[key] as Record<string, any> | undefined;
  const channelKey =
    large && input.inspecting ? input.inspecting : primary(key, data);
  const unit = data?.[channelKey]?.unit as string | undefined;
  const fmt =
    key === "sensors"
      ? (value: MaybeNumber) => unitValue(value, unit)
      : cfg.secondaryLabel
        ? speed
        : pct;
  const colors: [string, string] = [
    accent(theme, key),
    accent(theme, key === "disk" ? "write" : "upload"),
  ];
  const basePoints = pointsFor(input.history, input.minutes);
  const list: ChartPoint[] =
    (large && input.inspecting) || (hardware(key) && channelKey)
      ? basePoints.map((entry) => ({
          t: entry.t,
          v:
            entry.byDevice[channelKey] ??
            (cfg.secondaryLabel ? [null, null] : [null]),
        }))
      : basePoints;
  const numbers = list.flatMap((entry) => entry.v).filter(valid);
  const max = Math.max(1, ...numbers);
  const firstValues = list
    .map((entry) => entry.v[0])
    .filter((value): value is number => valid(value));
  const bottom = key === "sensors" ? Math.min(0, ...firstValues) : 0;
  const top =
    large && !cfg.secondaryLabel && key !== "sensors" ? 100 : max * 1.18;
  const left = large ? (cfg.secondaryLabel || unit === "RPM" ? 82 : 44) : 0;
  const right = input.width - (large ? 9 : 0);
  const base = input.height - (large ? 26 : 0);
  const first = list[0]?.t ?? 0;
  const last = list.at(-1)?.t ?? 0;
  const span = last - first || 1;
  const x = (timestamp: number) =>
    left + ((right - left) * (timestamp - first)) / span;
  const y = (value: number) =>
    base - ((value - bottom) / (top - bottom)) * (base - 9);
  return {
    key,
    large,
    width: input.width,
    height: input.height,
    list,
    colors,
    fmt,
    unit,
    left,
    right,
    base,
    bottom,
    top,
    first,
    last,
    span,
    intervalMs:
      snapshot?.interval_seconds !== undefined
        ? snapshot.interval_seconds * 2000
        : Number.POSITIVE_INFINITY,
    hasModuleData: !!data,
    x,
    y,
  };
}

export function paintChart(
  canvas: HTMLCanvasElement,
  context: ChartContext,
  hoverX: number | null = null,
  reveal = 1,
): void {
  const { width: w, height: h } = context;
  if (!w || !h) return;
  const dpr = window.devicePixelRatio || 1;
  canvas.width = w * dpr;
  canvas.height = h * dpr;
  const c = canvas.getContext("2d");
  if (!c) return;
  c.scale(dpr, dpr);
  const { list, colors, left, right, base, bottom, top, first, span, x, y } =
    context;
  c.font = "11px system-ui";
  c.fillStyle = "#929db0";
  const revealProgress = Math.min(1, Math.max(0, reveal));

  if (context.large) {
    for (let i = 0; i <= 4; i++) {
      const value = bottom + ((top - bottom) * i) / 4;
      c.fillText(
        context.key === "sensors"
          ? Math.round(value) + (context.unit ?? "")
          : specs[context.key].secondaryLabel
            ? speed(value)
            : Math.round(value) + "%",
        0,
        y(value) + 4,
      );
      c.strokeStyle = "#2b313c";
      c.setLineDash([3, 4]);
      c.beginPath();
      c.moveTo(left, y(value));
      c.lineTo(right, y(value));
      c.stroke();
    }
    c.setLineDash([]);
    if (list.length > 1) {
      const ticks = w < 430 ? 2 : 4;
      for (let i = 0; i <= ticks; i++) {
        const timestamp = first + (span * i) / ticks;
        c.textAlign = i === 0 ? "left" : i === ticks ? "right" : "center";
        c.fillText(clock(timestamp), x(timestamp), h - 4);
      }
    }
    if (list.length < 2 || !list.some((entry) => entry.v.some(valid))) {
      c.textAlign = "center";
      c.fillText(
        !context.hasModuleData ? "该模块暂无数据" : "等待有效采样…",
        (left + right) / 2,
        base / 2 + 20,
      );
    }
  }

  c.save();
  if (revealProgress < 1) {
    c.beginPath();
    c.rect(left, 0, (right - left) * revealProgress, h);
    c.clip();
  }
  for (let i = 0; i < (specs[context.key].secondaryLabel ? 2 : 1); i++) {
    const color = colors[i];
    const grad = c.createLinearGradient(0, 0, 0, base);
    grad.addColorStop(0, color + "55");
    grad.addColorStop(1, color + "03");
    let start: ChartPoint | undefined;
    let prev: ChartPoint | undefined;
    const finish = () => {
      if (!prev || !start) return;
      c.setLineDash(i === 1 && colors[0] === colors[1] ? [5, 4] : []);
      c.strokeStyle = color;
      c.lineWidth = context.large ? 2.2 : 1.6;
      c.lineJoin = "round";
      c.stroke();
      c.lineTo(x(prev.t), base);
      c.lineTo(x(start.t), base);
      c.closePath();
      c.fillStyle = grad;
      c.fill();
      c.beginPath();
      c.arc(
        x(prev.t),
        y(prev.v[i] as number),
        context.large ? 3 : 1.8,
        0,
        Math.PI * 2,
      );
      c.fillStyle = color;
      c.fill();
      prev = undefined;
    };
    for (const entry of list) {
      if (prev && entry.t - prev.t > context.intervalMs) finish();
      const value = entry.v[i];
      if (!valid(value)) {
        finish();
        continue;
      }
      if (!prev) {
        start = entry;
        c.beginPath();
        c.moveTo(x(entry.t), y(value));
      } else c.lineTo(x(entry.t), y(value));
      prev = entry;
    }
    finish();
  }
  c.restore();

  if (context.large && revealProgress >= 1 && hoverX !== null && list.length) {
    const nearest = list.reduce((a, b) =>
      Math.abs(x(a.t) - hoverX) < Math.abs(x(b.t) - hoverX) ? a : b,
    );
    c.setLineDash([]);
    c.strokeStyle = "#8490a4";
    c.beginPath();
    c.moveTo(x(nearest.t), 8);
    c.lineTo(x(nearest.t), base);
    c.stroke();
  }
}

export function deriveLegend(context: ChartContext): Legend {
  const secondary = specs[context.key].secondaryLabel;
  const numbers = context.list
    .map((entry) => entry.v[0])
    .filter((value): value is number => valid(value));
  const labels = secondary
    ? [specs[context.key].primaryLabel, secondary]
    : ["当前", "平均", "峰值"];
  const last = context.list.at(-1);
  const values = secondary
    ? last?.v
    : [
        last?.v[0],
        numbers.reduce((a, b) => a + b, 0) / numbers.length,
        Math.max(...numbers),
      ];
  return {
    items: labels.map((label, index) => ({
      label,
      value: context.fmt(values?.[index]),
      dot: secondary ? context.colors[index] : context.colors[0],
    })),
    dashed: !!secondary && context.colors[0] === context.colors[1],
  };
}

export function deriveTooltip(
  context: ChartContext,
  hoverX: number | null,
): Tooltip | null {
  if (!context.large || hoverX === null || !context.list.length) return null;
  const nearest = context.list.reduce((a, b) =>
    Math.abs(context.x(a.t) - hoverX) < Math.abs(context.x(b.t) - hoverX)
      ? a
      : b,
  );
  const secondary = specs[context.key].secondaryLabel;
  return {
    text: [
      clock(nearest.t),
      ...nearest.v.map(
        (value, index) =>
          (index ? secondary : specs[context.key].primaryLabel) +
          "  " +
          context.fmt(value),
      ),
    ].join("\n"),
    x: context.x(nearest.t),
  };
}
