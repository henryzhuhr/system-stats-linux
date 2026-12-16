import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { defaults } from "../specs";
import type { HistoryPoint, StatsSnapshot } from "../types";
import { deriveChart, paintChart } from "./charts";

beforeEach(() => {
  vi.stubGlobal("window", { devicePixelRatio: 1 });
});
afterEach(() => {
  vi.unstubAllGlobals();
});

function chartFixture() {
  const now = Date.now();
  const snapshot: StatsSnapshot = {
    interval_seconds: 1,
    stale: false,
    modules: { cpu: { sampled_at: new Date(now).toISOString(), status: "ok" } },
    cpu: { cpu: { usage_percent: 50 } },
  };
  const history: HistoryPoint[] = [
    { t: now - 1000, v: [40], byDevice: {} },
    { t: now, v: [60], byDevice: {} },
  ];
  const context = deriveChart({
    key: "cpu",
    large: false,
    width: 200,
    height: 80,
    snapshot,
    history,
    minutes: 15,
    inspecting: "",
    theme: defaults(),
  });
  const rect = vi.fn();
  const clip = vi.fn();
  const ctx = {
    scale: vi.fn(),
    setLineDash: vi.fn(),
    beginPath: vi.fn(),
    moveTo: vi.fn(),
    lineTo: vi.fn(),
    stroke: vi.fn(),
    fill: vi.fn(),
    closePath: vi.fn(),
    arc: vi.fn(),
    fillText: vi.fn(),
    save: vi.fn(),
    restore: vi.fn(),
    rect,
    clip,
    createLinearGradient: vi.fn(() => ({ addColorStop: vi.fn() })),
  };
  const canvas = {
    width: 0,
    height: 0,
    getContext: vi.fn(() => ctx),
  } as unknown as HTMLCanvasElement;
  return { canvas, context, ctx, rect, clip };
}

describe("chart reveal", () => {
  it("clips the unfinished part while revealing from left to right", () => {
    const { canvas, context, rect, clip } = chartFixture();
    paintChart(canvas, context, null, 0.5);

    expect(rect).toHaveBeenCalledWith(0, 0, 100, 80);
    expect(clip).toHaveBeenCalledTimes(1);
  });

  it("draws without a reveal clip once the reveal has finished", () => {
    const { canvas, context, rect, clip } = chartFixture();
    paintChart(canvas, context);

    expect(rect).not.toHaveBeenCalled();
    expect(clip).not.toHaveBeenCalled();
  });
});
