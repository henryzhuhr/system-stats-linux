import type { MaybeNumber } from "../types";

export function valid(value: unknown): value is number {
  return typeof value === "number" && Number.isFinite(value);
}

export function pct(value: unknown): string {
  return valid(value) ? value.toFixed(1) + "%" : "—";
}

export function bytes(value: unknown, rate = false): string {
  if (!valid(value)) return "—";
  const unit = Math.min(5, Math.max(0, Math.floor(Math.log2(value || 1) / 10)));
  return (
    (value / 1024 ** unit).toFixed(unit ? 1 : 0) +
    " " +
    ["B", "KiB", "MiB", "GiB", "TiB", "PiB"][unit] +
    (rate ? "/s" : "")
  );
}

export function speed(value: unknown): string {
  return bytes(value, true);
}

export function clock(value: number | string | Date): string {
  return new Date(value).toTimeString().slice(0, 8);
}

export function unitValue(value: MaybeNumber, unit?: string): string {
  if (!valid(value)) return "—";
  if (unit === "RPM") return Math.round(value) + " RPM";
  if (unit === "°C") return value.toFixed(1) + " °C";
  return pct(value);
}
