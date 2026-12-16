import type {
  HistoryPoint,
  HistoryRow,
  MetricKey,
  StatsSnapshot,
} from "../types";
import { point } from "./metrics";

export interface HistoryState {
  at: number;
  prev: number | undefined;
  reset: boolean;
  needs: boolean;
}

export function historyState(
  key: MetricKey,
  next: StatsSnapshot,
  history: Record<MetricKey, HistoryPoint[]>,
): HistoryState | null {
  const module = next.modules[key];
  if (!module) return null;
  const at = Date.parse(module.sampled_at);
  const prev = history[key].at(-1)?.t;
  const reset = !prev || at < prev || at - prev >= 3600000;
  return {
    at,
    prev,
    reset,
    needs: reset || at - prev > next.interval_seconds * 1500,
  };
}

export function missingHistory(
  key: MetricKey,
  state: HistoryState,
  rows: HistoryRow[],
): HistoryPoint[] {
  return rows
    .map((row) => ({ t: Date.parse(row.sampled_at), data: row.data }))
    .filter(({ t }) => t < state.at && (state.reset || t > (state.prev ?? -Infinity)))
    .map(({ t, data }) => point(key, t, data));
}
