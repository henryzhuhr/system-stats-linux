import { describe, expect, it } from "vitest";
import type { StatsSnapshot } from "../types";
import { point, values, namesFor, primary, channels } from "./metrics";

const snapshot: StatsSnapshot = {
  interval_seconds: 1,
  stale: false,
  modules: {
    cpu: { sampled_at: "2026-01-01T00:00:10.000Z", status: "ok" },
    network: { sampled_at: "2026-01-01T00:00:10.000Z", status: "ok" },
    sensors: { sampled_at: "2026-01-01T00:00:10.000Z", status: "ok" },
  },
  cpu: {
    cpu: { usage_percent: 12.5 },
    cpu0: { usage_percent: 10 },
    cpu1: { usage_percent: 15 },
  },
  network: {
    eth0: { rx_bytes_per_second: 100, tx_bytes_per_second: 50 },
    eth1: { rx_bytes_per_second: 30, tx_bytes_per_second: 10 },
  },
  disk: {
    nvme0n1: {
      read_bytes_per_second: 200,
      write_bytes_per_second: 100,
      read_iops: 2,
      write_iops: 1,
      busy_percent: 3,
    },
  },
  sensors: {
    "k10temp:hwmon6:temp1": {
      group: "cpu",
      label: "k10temp · Tctl",
      unit: "°C",
      value: 46.5,
      status: "ok",
    },
    "amdgpu:hwmon7:temp1": {
      group: "gpu",
      label: "amdgpu · edge",
      unit: "°C",
      value: 43,
      status: "ok",
    },
  },
};

describe("metric helpers", () => {
  it("sums disk and network device rates", () => {
    expect(values("network", snapshot.network)).toEqual([130, 60]);
    expect(values("disk", snapshot.disk)).toEqual([200, 100]);
  });

  it("keeps per-device and per-core values for history charts", () => {
    const p = point("cpu", 1000, snapshot.cpu);
    expect(p.v).toEqual([12.5]);
    expect(p.byDevice.cpu0).toEqual([10]);
    expect(p.byDevice.cpu1).toEqual([15]);
    expect(p.byDevice.cpu).toBeUndefined();

    const sensorPoint = point("sensors", 1000, snapshot.sensors);
    expect(sensorPoint.v).toEqual([46.5]);
    expect(sensorPoint.byDevice["k10temp:hwmon6:temp1"]).toEqual([46.5]);
  });

  it("sorts physical CPU cores numerically", () => {
    const data = {
      cpu: { usage_percent: 1 },
      cpu10: { usage_percent: 10 },
      cpu2: { usage_percent: 2 },
      cpu1: { usage_percent: 1 },
    };
    expect(namesFor("cpu", data)).toEqual(["cpu1", "cpu2", "cpu10"]);
    expect(primary("cpu", data)).toBe("cpu");
  });

  it("sorts sensor channels by hardware group", () => {
    expect(channels("sensors", snapshot.sensors).map(([id]) => id)).toEqual([
      "k10temp:hwmon6:temp1",
      "amdgpu:hwmon7:temp1",
    ]);
  });
});
