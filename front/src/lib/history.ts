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

// 每个模块最多一个在途请求和一个待处理任务，新任务合并到最新快照。
export function historyQueue(load: (key: MetricKey, snapshot: StatsSnapshot) => Promise<void>) {
  const pending = new Map<MetricKey, StatsSnapshot>();
  const active = new Set<MetricKey>();
  let stopped = false;
  function pump() {
    for (const [key, snapshot] of pending) {
      if (active.size >= 3 || stopped) return;
      if (active.has(key)) continue;
      pending.delete(key);
      active.add(key);
      void load(key, snapshot).finally(() => {
        active.delete(key);
        pump();
      });
    }
  }
  return {
    enqueue(keys: MetricKey[], snapshot: StatsSnapshot) {
      if (stopped) return;
      for (const key of keys) pending.set(key, snapshot);
      pump();
    },
    stop() {
      stopped = true;
      pending.clear();
    },
  };
}
