const dayMs = 86_400_000;

/** pixels one day takes at each zoom */
export const timelineZooms = { weeks: 24, months: 8, quarters: 3 } as const;
export type TimelineZoom = keyof typeof timelineZooms;

export type TimelineEntry = {
  id: string;
  /** YYYY-MM-DD, empty when not set */
  start: string;
  end: string;
};

export type TimelineBar<T extends TimelineEntry> = {
  entry: T;
  /** days from the timeline's first day */
  offset: number;
  /** days the bar covers, at least one */
  length: number;
};

export type TimelineMonth = { label: string; offset: number; length: number };

export type TimelineLayout<T extends TimelineEntry> = {
  bars: TimelineBar<T>[];
  /** entries with no date at all */
  undated: T[];
  days: number;
  months: TimelineMonth[];
  /** days from the first day to today, null when today is outside the timeline */
  today: number | null;
};

/** a YYYY-MM-DD as a day count, NaN when it isn't one */
export function dayNumber(date: string): number {
  return /^\d{4}-\d{2}-\d{2}$/.test(date) ? Date.parse(`${date}T00:00:00Z`) / dayMs : NaN;
}

/** an entry with one date is a single day, and one ending before it starts is a single day too */
function span(entry: TimelineEntry): [number, number] | null {
  const start = dayNumber(entry.start);
  const end = dayNumber(entry.end);
  if (Number.isNaN(start) && Number.isNaN(end)) {
    return null;
  }
  const first = Number.isNaN(start) ? end : start;
  const last = Number.isNaN(end) ? start : end;

  return [first, Math.max(first, last)];
}

export function layoutTimeline<T extends TimelineEntry>(
  entries: T[],
  today: string,
  locale: string,
  padDays = 7,
): TimelineLayout<T> {
  const spans: [T, number, number][] = [];
  const undated: T[] = [];
  for (const entry of entries) {
    const range = span(entry);
    if (range) {
      spans.push([entry, range[0], range[1]]);
    } else {
      undated.push(entry);
    }
  }
  if (spans.length === 0) {
    return { bars: [], undated, days: 0, months: [], today: null };
  }

  const todayDay = dayNumber(today);
  // starts on the first of its month so that every month heading is whole
  const first = new Date(Math.min(...spans.map(s => s[1])) * dayMs - padDays * dayMs);
  const origin = Date.UTC(first.getUTCFullYear(), first.getUTCMonth(), 1) / dayMs;
  const lastDay = Math.max(...spans.map(s => s[2])) + padDays;
  const lastDate = new Date(lastDay * dayMs);
  const finish = Date.UTC(lastDate.getUTCFullYear(), lastDate.getUTCMonth() + 1, 1) / dayMs;
  const days = finish - origin;

  const months: TimelineMonth[] = [];
  const format = new Intl.DateTimeFormat(locale, { month: 'short', year: 'numeric', timeZone: 'UTC' });
  for (let at = origin; at < finish;) {
    const date = new Date(at * dayMs);
    const next = Date.UTC(date.getUTCFullYear(), date.getUTCMonth() + 1, 1) / dayMs;
    months.push({ label: format.format(date), offset: at - origin, length: next - at });
    at = next;
  }

  return {
    bars: spans.map(([entry, from, to]) => ({ entry, offset: from - origin, length: to - from + 1 })),
    undated,
    days,
    months,
    today: todayDay >= origin && todayDay < finish ? todayDay - origin : null,
  };
}
