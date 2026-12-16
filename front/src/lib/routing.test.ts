import { describe, expect, it } from "vitest";
import { resolveSelectedMetric } from "./routing";

describe("selected metric resolution", () => {
  it("uses the module in a direct metric URL", () => {
    expect(resolveSelectedMetric("memory", new URLSearchParams())).toBe(
      "memory",
    );
  });

  it("uses a valid metric query on the overview page", () => {
    expect(
      resolveSelectedMetric("", new URLSearchParams("metric=disk&minutes=5")),
    ).toBe("disk");
  });

  it("falls back to CPU for invalid or non-overview selections", () => {
    expect(resolveSelectedMetric("", new URLSearchParams("metric=unknown"))).toBe(
      "cpu",
    );
    expect(resolveSelectedMetric("clock", new URLSearchParams("metric=disk"))).toBe(
      "cpu",
    );
  });
});
