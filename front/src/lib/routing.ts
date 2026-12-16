import { metricKeys } from "../specs";
import type { MetricKey, PageKey } from "../types";

export interface InitialView {
  selected: MetricKey;
  overview: boolean;
}

export function resolveInitialView(
  page: PageKey | "",
  query: URLSearchParams,
): InitialView {
  if (metricKeys.includes(page as MetricKey)) {
    return { selected: page as MetricKey, overview: false };
  }
  if (page !== "") return { selected: "cpu", overview: false };
  const requested = query.get("metric");
  if (metricKeys.includes(requested as MetricKey)) {
    return { selected: requested as MetricKey, overview: false };
  }
  return { selected: "cpu", overview: true };
}
