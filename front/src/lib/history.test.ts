import { describe, expect, it } from "vitest";
import type {
  HistoryPoint,
  HistoryRow,
  MetricKey,
  StatsSnapshot,
} from "../types";
import { historyQueue, historyState, missingHistory } from "./history";

function emptyHistory(): Record<MetricKey, HistoryPoint[]> {
  return {
    cpu: [],
    gpu: [],
    memory: [],
    disk: [],
    sensors: [],
    network: [],
    battery: [],
  };
}

function snapshotAt(sampledAt: string, interval = 1): StatsSnapshot {
  return {
    sampled_at: sampledAt,
    interval_seconds: interval,
    stale: false,
    modules: { cpu: { sampled_at: sampledAt, status: "ok" } },
    cpu: { cpu: { usage_percent: 1 } },
  };
}

describe("progressive history state", () => {
  it("requests a full hour the first time a module is seen", () => {
    const state = historyState(
      "cpu",
      snapshotAt("2026-01-01T00:00:10.000Z"),
      emptyHistory(),
    );
    expect(state).toMatchObject({
      reset: true,
      needs: true,
      prev: undefined,
    });
    expect(state?.at).toBe(Date.parse("2026-01-01T00:00:10.000Z"));
  });

  it("only backfills the missing samples for a routine refresh", () => {
    const history = emptyHistory();
    const at = Date.parse("2026-01-01T00:00:10.000Z");
    history.cpu.push({ t: at - 5000, v: [1], byDevice: {} });
    const state = historyState(
      "cpu",
      snapshotAt("2026-01-01T00:00:10.000Z"),
      history,
    );
    expect(state).toMatchObject({ reset: false, needs: true, prev: at - 5000 });
  });

  it("accepts a sample that is still within the interval window", () => {
    const history = emptyHistory();
    const at = Date.parse("2026-01-01T00:00:10.000Z");
    history.cpu.push({ t: at - 1000, v: [1], byDevice: {} });
    expect(
      historyState("cpu", snapshotAt("2026-01-01T00:00:10.000Z"), history)?.needs,
    ).toBe(false);
  });

  it("resets after a gap of an hour or when time goes backwards", () => {
    const history = emptyHistory();
    const at = Date.parse("2026-01-01T00:00:10.000Z");
    history.cpu.push({ t: at - 3600000, v: [1], byDevice: {} });
    expect(
      historyState("cpu", snapshotAt("2026-01-01T00:00:10.000Z"), history)?.reset,
    ).toBe(true);
    history.cpu[0].t = at + 1000;
    expect(
      historyState("cpu", snapshotAt("2026-01-01T00:00:10.000Z"), history)?.reset,
    ).toBe(true);
  });

  it("returns null for a module missing from the snapshot", () => {
    expect(
      historyState(
        "cpu",
        { ...snapshotAt("2026-01-01T00:00:10.000Z"), modules: {} },
        emptyHistory(),
      ),
    ).toBeNull();
  });

  it("keeps only points newer than the previous sample during a backfill", () => {
    const history = emptyHistory();
    const at = Date.parse("2026-01-01T00:00:10.000Z");
    history.cpu.push({ t: at - 1500, v: [1], byDevice: {} });
    const state = historyState(
      "cpu",
      snapshotAt("2026-01-01T00:00:10.000Z"),
      history,
    );
    if (!state) throw new Error("missing history state");
    const rows: HistoryRow[] = [at - 2000, at - 1000, at, at + 1000].map(
      (t) => ({
        sampled_at: new Date(t).toISOString(),
        data: { cpu: { usage_percent: 2 } },
      }),
    );
    expect(missingHistory("cpu", state, rows).map((entry) => entry.t)).toEqual([
      at - 1000,
    ]);
  });
});

it("limits history requests and coalesces newer snapshots per module", async () => {
  const calls: string[] = [];
  let release!: () => void;
  const gate = new Promise<void>((resolve) => { release = resolve; });
  const queue = historyQueue(async (key, snapshot) => {
    calls.push(key + snapshot.sampled_at);
    await gate;
  });
  queue.enqueue(["cpu", "memory", "disk", "network"], snapshotAt("1"));
  queue.enqueue(["cpu"], snapshotAt("2"));
  queue.enqueue(["cpu"], snapshotAt("3"));
  expect(calls).toEqual(["cpu1", "memory1", "disk1"]);
  release();
  await new Promise((resolve) => setTimeout(resolve, 0));
  expect(calls).toEqual(["cpu1", "memory1", "disk1", "network1", "cpu3"]);
  queue.stop();
  queue.enqueue(["disk"], snapshotAt("4"));
  expect(calls).toHaveLength(5);
});
