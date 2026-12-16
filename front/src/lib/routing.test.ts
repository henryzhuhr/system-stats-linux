import { describe, expect, it } from "vitest";
import { resolveInitialView } from "./routing";

describe("initial dashboard view resolution", () => {
  it("uses the module in a direct metric URL", () => {
    expect(resolveInitialView("memory", new URLSearchParams())).toEqual(
      { selected: "memory", overview: false },
    );
  });

  it("opens the inline metric detail for a valid metric query", () => {
    expect(
      resolveInitialView("", new URLSearchParams("metric=disk&minutes=5")),
    ).toEqual({ selected: "disk", overview: false });
  });

  it("shows the CPU summary overview when no metric was requested", () => {
    expect(resolveInitialView("", new URLSearchParams())).toEqual({
      selected: "cpu",
      overview: true,
    });
    expect(resolveInitialView("", new URLSearchParams("metric=unknown"))).toEqual(
      { selected: "cpu", overview: true },
    );
  });

  it("ignores the metric query on a tool page", () => {
    expect(resolveInitialView("clock", new URLSearchParams("metric=disk"))).toEqual(
      { selected: "cpu", overview: false },
    );
  });
});
