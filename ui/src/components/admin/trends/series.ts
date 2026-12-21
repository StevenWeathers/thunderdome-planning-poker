import type { DailyStat, TrendPoint } from '../../../types/admin-trends';

const dayLength = 86400000;

/** the UTC days ending with the one `end` falls in, oldest first */
export const daysThrough = (end: Date, count: number): string[] =>
  Array.from({ length: count }, (_, index) =>
    new Date(end.getTime() - (count - 1 - index) * dayLength).toISOString().slice(0, 10),
  );

/**
 * Gives the points of a metric for each of the days, null where nothing was recorded. The days from before recording
 * began only have rows for new counts above zero, so a new count missing between them is an estimated zero. That is
 * from the first estimated day up to the first recorded one, or through the last estimated day when none was recorded.
 */
export function trendSeries(days: string[], stats: DailyStat[]): (metric: string) => TrendPoint[] {
  const values = new Map(stats.map(s => [`${s.metric} ${s.day}`, { value: s.value, estimated: s.estimated }]));
  const estimated = stats
    .filter(s => s.estimated)
    .map(s => s.day)
    .sort();
  const firstRecorded = stats
    .filter(s => !s.estimated)
    .map(s => s.day)
    .sort()[0];
  const backfilled = (day: string) =>
    estimated.length > 0 &&
    day >= estimated[0] &&
    (firstRecorded ? day < firstRecorded : day <= estimated[estimated.length - 1]);

  return metric =>
    days.map(
      day =>
        values.get(`${metric} ${day}`) ??
        (metric.endsWith('_new') && backfilled(day) ? { value: 0, estimated: true } : null),
    );
}

export interface LineRun {
  estimated: boolean;
  /** the days the line joins, at least two */
  indexes: number[];
}

/** splits a series into the lines to draw: broken at gaps, and apart where estimates are involved */
export function lineRuns(points: TrendPoint[]): LineRun[] {
  const runs: LineRun[] = [];
  let current = null as LineRun | null;

  for (let index = 1; index < points.length; index++) {
    const from = points[index - 1];
    const to = points[index];
    if (!from || !to) {
      current = null;
      continue;
    }
    const estimated = from.estimated || to.estimated;
    if (current?.estimated === estimated) {
      current.indexes.push(index);
    } else {
      current = { estimated, indexes: [index - 1, index] };
      runs.push(current);
    }
  }

  return runs;
}
