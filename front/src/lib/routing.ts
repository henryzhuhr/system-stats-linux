import { metricKeys } from "../specs";
import type { MetricKey, PageKey } from "../types";

export function resolveSelectedMetric(
  page: PageKey | "",
  query: URLSearchParams,
): MetricKey {
  if (metricKeys.includes(page as MetricKey)) return page as MetricKey;
  if (page !== "") return "cpu";
  const requested = query.get("metric");
  return metricKeys.includes(requested as MetricKey)
    ? (requested as MetricKey)
    : "cpu";
}
