// figures are shown to one decimal at most, which also tidies the tail left by adding decimals
export const round = (value: number) => Math.round(value * 10) / 10;

export const shortDate = (date: string | Date) =>
  new Date(date).toLocaleDateString(undefined, { month: 'short', day: 'numeric', timeZone: 'UTC' });

export function median(values: number[]): number {
  if (values.length === 0) {
    return 0;
  }
  const sorted = [...values].sort((a, b) => a - b);
  const middle = Math.floor(sorted.length / 2);

  return sorted.length % 2 ? sorted[middle] : (sorted[middle - 1] + sorted[middle]) / 2;
}

/** the smallest value that at least the given share of them don't exceed */
export function percentile(values: number[], share: number): number {
  if (values.length === 0) {
    return 0;
  }
  const sorted = [...values].sort((a, b) => a - b);

  return sorted[Math.max(0, Math.ceil(share * sorted.length) - 1)];
}

export const average = (values: number[]) =>
  values.length ? values.reduce((sum, value) => sum + value, 0) / values.length : 0;

/** the fewest values that can say what is usual */
export const controlMinItems = 5;

/**
 * The average of values in the order they came, and the limits that those of a stable process stay within: 2.66 times
 * the average change from one to the next either side, as on an individuals control chart. An outlier barely widens
 * them, as it would a standard deviation. Null for too few values. Time can't be negative, so the lower is at least 0.
 */
export function controlLimits(values: number[]): { average: number; lower: number | null; upper: number | null } {
  const mean = average(values);
  if (values.length < controlMinItems) {
    return { average: mean, lower: null, upper: null };
  }
  const reach = 2.66 * average(values.slice(1).map((value, index) => Math.abs(value - values[index])));

  return { average: mean, lower: Math.max(0, mean - reach), upper: mean + reach };
}
