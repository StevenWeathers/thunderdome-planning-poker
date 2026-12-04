import { span, type TimelineEntry } from './timelineLayout';

const dayMs = 86_400_000;

export type CalendarDay = { date: string; inMonth: boolean };

export type CalendarBar<T> = {
  entry: T;
  /** the column the bar starts in, 0 to 6 */
  column: number;
  /** the columns it covers in this week */
  length: number;
  /** the row of bars in the week, from 0 */
  lane: number;
  /** it begins in this week, and ends in it, which decides the rounded ends */
  starts: boolean;
  ends: boolean;
};

export type CalendarWeek<T> = { days: CalendarDay[]; bars: CalendarBar<T>[]; lanes: number };

const dateOf = (day: number) => new Date(day * dayMs).toISOString().slice(0, 10);

/** the month a YYYY-MM-DD is in, as YYYY-MM */
export const monthOf = (date: string) => date.slice(0, 7);

/** the month the number of months after (or before) a YYYY-MM */
export function addMonths(month: string, months: number): string {
  const [year, number] = month.split('-').map(Number);
  const moved = new Date(Date.UTC(year, number - 1 + months, 1));

  return moved.toISOString().slice(0, 7);
}

/**
 * the weeks of a month, from the week day it starts on (1 Monday to 7 Sunday), each with the bars of the entries
 * that fall in it. Entries with no date are left out. Bars of a week are in lanes so that none overlap.
 */
export function calendarMonth<T extends TimelineEntry>(entries: T[], month: string, firstDay = 1): CalendarWeek<T>[] {
  const [year, number] = month.split('-').map(Number);
  const first = Date.UTC(year, number - 1, 1) / dayMs;
  const last = Date.UTC(year, number, 0) / dayMs;
  // the day of the week of the first, 1 Monday to 7 Sunday
  const weekDay = ((new Date(first * dayMs).getUTCDay() + 6) % 7) + 1;
  const start = first - ((weekDay - firstDay + 7) % 7);

  const spans: [T, number, number][] = [];
  for (const entry of entries) {
    const range = span(entry);
    if (range) {
      spans.push([entry, range[0], range[1]]);
    }
  }
  spans.sort((a, b) => a[1] - b[1] || b[2] - a[2]);

  const weeks: CalendarWeek<T>[] = [];
  for (let from = start; from <= last; from += 7) {
    const to = from + 6;
    const days = Array.from({ length: 7 }, (_, index) => ({
      date: dateOf(from + index),
      inMonth: from + index >= first && from + index <= last,
    }));

    // the first lane each bar fits in, where the last bar of the lane ends before it starts
    const laneEnds: number[] = [];
    const bars: CalendarBar<T>[] = [];
    for (const [entry, begin, end] of spans) {
      if (end < from || begin > to) {
        continue;
      }
      const column = Math.max(begin, from) - from;
      const lastColumn = Math.min(end, to) - from;
      let lane = laneEnds.findIndex(taken => taken < column);
      if (lane === -1) {
        lane = laneEnds.length;
      }
      laneEnds[lane] = lastColumn;
      bars.push({
        entry,
        column,
        length: lastColumn - column + 1,
        lane,
        starts: begin >= from,
        ends: end <= to,
      });
    }

    weeks.push({ days, bars, lanes: laneEnds.length });
  }

  return weeks;
}

/** a YYYY-MM-DD as its day of the month */
export const dayOfMonth = (date: string) => Number(date.slice(8, 10));
