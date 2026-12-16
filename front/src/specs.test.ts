import { describe, expect, it } from "vitest";
import {
  colorKeys,
  defaultReferences,
  defaults,
  themeLabels,
} from "./specs";

describe("default color references", () => {
  it("offers every mixed-series default as a reference", () => {
    const base = defaults();
    const references = defaultReferences();
    expect(references.map((reference) => reference.key)).toEqual(
      colorKeys("mix"),
    );
    for (const reference of references) {
      expect(reference.color).toBe(base[reference.key]);
      expect(reference.label).toBe(themeLabels[reference.key]);
    }
  });

  it("includes the default unified accent and only valid colors", () => {
    const base = defaults();
    const references = defaultReferences();
    expect(references.some((reference) => reference.color === base.mono)).toBe(
      true,
    );
    expect(
      references.every((reference) => /^#[0-9a-f]{6}$/i.test(reference.color)),
    ).toBe(true);
  });
});
