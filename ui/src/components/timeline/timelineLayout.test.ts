import { describe, expect, it } from 'vitest';
import { addDays, dayNumber, dragBar, dragDates, layoutTimeline } from './timelineLayout';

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

describe('addDays', () => {
  it('counts across months and years', () => {
    expect(addDays('2026-12-30', 3)).toBe('2027-01-02');
    expect(addDays('2028-03-01', -1)).toBe('2028-02-29');
    expect(addDays('2026-03-10', 0)).toBe('2026-03-10');
  });
});

describe('dragBar', () => {
  it.each([
    ['moves', 'move', 4, { offset: 14, length: 11 }],
    ['moves back', 'move', -4, { offset: 6, length: 11 }],
    ['starts later', 'start', 3, { offset: 13, length: 8 }],
    ['starts earlier', 'start', -3, { offset: 7, length: 14 }],
    ['starts no later than the last day', 'start', 30, { offset: 20, length: 1 }],
    ['ends later', 'end', 5, { offset: 10, length: 16 }],
    ['ends no earlier than the first day', 'end', -30, { offset: 10, length: 1 }],
  ] as const)('%s', (_name, mode, delta, expected) => {
    expect(dragBar(10, 11, mode, delta)).toEqual(expected);
  });
});

describe('dragDates', () => {
  const both = entry('a', '2026-03-10', '2026-03-20');

  it('moves both dates', () => {
    expect(dragDates(both, 'move', 5)).toEqual({ start: '2026-03-15', end: '2026-03-25' });
  });

  it('changes one end, never past the other', () => {
    expect(dragDates(both, 'start', -2)).toEqual({ start: '2026-03-08', end: '2026-03-20' });
    expect(dragDates(both, 'start', 99)).toEqual({ start: '2026-03-20', end: '2026-03-20' });
    expect(dragDates(both, 'end', 3)).toEqual({ start: '2026-03-10', end: '2026-03-23' });
    expect(dragDates(both, 'end', -99)).toEqual({ start: '2026-03-10', end: '2026-03-10' });
  });

  it('moves the one date an entry has, and gives it two when an end changes', () => {
    expect(dragDates(entry('a', '', '2026-03-20'), 'move', 1)).toEqual({ start: '', end: '2026-03-21' });
    expect(dragDates(entry('a', '2026-03-10', ''), 'move', -1)).toEqual({ start: '2026-03-09', end: '' });
    expect(dragDates(entry('a', '2026-03-10', ''), 'end', 4)).toEqual({ start: '2026-03-10', end: '2026-03-14' });
    expect(dragDates(entry('a', '', '2026-03-20'), 'start', -4)).toEqual({ start: '2026-03-16', end: '2026-03-20' });
  });

  it('has nothing to change without dates', () => {
    expect(dragDates(entry('a', '', ''), 'move', 1)).toBeNull();
  });
});
