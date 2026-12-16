import { describe, expect, it } from "vitest";
import { accentPresets, defaults, specs } from "./specs";

describe("unified accent presets", () => {
  it("starts with the default accent and reuses mixed-series defaults", () => {
    const base = defaults();
    expect(accentPresets[0].color).toBe(base.mono);
    for (const key of [
      "gpu",
      "memory",
      "disk",
      "sensors",
      "network",
      "battery",
      "write",
    ] as const) {
      expect(accentPresets.some((preset) => preset.color === base[key])).toBe(
        true,
      );
    }
    expect(accentPresets.some((preset) => preset.color === specs.gpu.color)).toBe(
      true,
    );
  });

  it("uses unique keys and colors, with valid hex values", () => {
    expect(new Set(accentPresets.map((preset) => preset.key)).size).toBe(
      accentPresets.length,
    );
    expect(new Set(accentPresets.map((preset) => preset.color)).size).toBe(
      accentPresets.length,
    );
    expect(
      accentPresets.every((preset) => /^#[0-9a-f]{6}$/i.test(preset.color)),
    ).toBe(true);
  });
});
