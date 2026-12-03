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
export function span(entry: TimelineEntry): [number, number] | null {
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

/** a YYYY-MM-DD the number of days after (or before) the date */
export function addDays(date: string, days: number): string {
  return new Date((dayNumber(date) + days) * dayMs).toISOString().slice(0, 10);
}

/** what dragging does to a bar: moves it, or changes where it starts or where it ends */
export type DragMode = 'move' | 'start' | 'end';

/**
 * where a bar is while it is dragged by whole days: it never ends before it starts, and keeps at least a day
 */
export function dragBar(
  offset: number,
  length: number,
  mode: DragMode,
  delta: number,
): { offset: number; length: number } {
  if (mode === 'move') {
    return { offset: offset + delta, length };
  }
  if (mode === 'start') {
    const moved = Math.min(delta, length - 1);

    return { offset: offset + moved, length: length - moved };
  }

  return { offset, length: Math.max(1, length + delta) };
}

/**
 * the dates of an entry dragged by whole days, or null when it has none. A move keeps the dates the entry has, one
 * set stays one. Changing an end of an entry with one date gives it both.
 */
export function dragDates(entry: TimelineEntry, mode: DragMode, delta: number): { start: string; end: string } | null {
  const range = span(entry);
  if (!range) {
    return null;
  }
  const hasStart = !Number.isNaN(dayNumber(entry.start));
  const hasEnd = !Number.isNaN(dayNumber(entry.end));
  const [first, last] = range;
  const at = (day: number) => addDays('1970-01-01', day);

  if (mode === 'move') {
    return { start: hasStart ? at(first + delta) : '', end: hasEnd ? at(last + delta) : '' };
  }
  if (mode === 'start') {
    return { start: at(Math.min(first + delta, last)), end: at(last) };
  }

  return { start: at(first), end: at(Math.max(last + delta, first)) };
}
