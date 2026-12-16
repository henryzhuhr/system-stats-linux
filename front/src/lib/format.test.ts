import { describe, expect, it } from "vitest";
import { bytes, pct, speed, unitValue, valid } from "./format";

describe("format helpers", () => {
  it("formats percentages and percentages with invalid values", () => {
    expect(pct(12.345)).toBe("12.3%");
    expect(pct(0)).toBe("0.0%");
    expect(pct(undefined)).toBe("—");
    expect(pct(Number.NaN)).toBe("—");
  });

  it("formats byte values and rates", () => {
    expect(bytes(0)).toBe("0 B");
    expect(bytes(1024)).toBe("1.0 KiB");
    expect(bytes(1024 ** 2)).toBe("1.0 MiB");
    expect(speed(1536)).toBe("1.5 KiB/s");
    expect(bytes(null)).toBe("—");
  });

  it("formats hardware units", () => {
    expect(unitValue(45, "°C")).toBe("45.0 °C");
    expect(unitValue(1200, "RPM")).toBe("1200 RPM");
    expect(unitValue(50)).toBe("50.0%");
    expect(unitValue(undefined, "°C")).toBe("—");
  });

  it("only treats finite numbers as valid readings", () => {
    expect(valid(0)).toBe(true);
    expect(valid(Number.POSITIVE_INFINITY)).toBe(false);
    expect(valid(null)).toBe(false);
    expect(valid("12")).toBe(false);
  });
});
