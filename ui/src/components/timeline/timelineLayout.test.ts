import { describe, expect, it } from 'vitest';
import { dayNumber, layoutTimeline } from './timelineLayout';

const entry = (id: string, start: string, end: string) => ({ id, start, end });

describe('layoutTimeline', () => {
  it('places bars by day from the first of the month before the earliest date', () => {
    const layout = layoutTimeline([entry('a', '2026-03-10', '2026-03-20')], '2026-03-15', 'en', 7);

    // 2026-03-03 falls in March, so the timeline starts on 2026-03-01 and ends with March
    expect(layout.bars[0].offset).toBe(9);
    expect(layout.bars[0].length).toBe(11);
    expect(layout.days).toBe(31);
    expect(layout.months.map(m => m.length)).toEqual([31]);
    expect(layout.today).toBe(14);
  });

  it('spans every month between the earliest and latest date', () => {
    const layout = layoutTimeline([entry('a', '2026-01-20', '2026-03-05')], '2020-01-01', 'en', 0);

    expect(layout.months.map(m => m.length)).toEqual([31, 28, 31]);
    expect(layout.today).toBeNull();
  });

  it('draws an entry with one date as a single day', () => {
    const layout = layoutTimeline([entry('a', '', '2026-03-10'), entry('b', '2026-03-12', '')], '', 'en');

    expect(layout.bars.map(bar => bar.length)).toEqual([1, 1]);
  });

  it('draws an entry that ends before it starts as a single day', () => {
    const layout = layoutTimeline([entry('a', '2026-03-12', '2026-03-10')], '', 'en');

    expect(layout.bars[0].length).toBe(1);
  });

  it('sets aside entries with no usable date', () => {
    const layout = layoutTimeline([entry('a', '', ''), entry('b', 'nope', '')], '', 'en');

    expect(layout.bars).toEqual([]);
    expect(layout.undated.map(e => e.id)).toEqual(['a', 'b']);
    expect(layout.days).toBe(0);
  });

  it('reads dates as UTC days', () => {
    expect(dayNumber('2026-03-02') - dayNumber('2026-03-01')).toBe(1);
    expect(dayNumber('')).toBeNaN();
  });
});
