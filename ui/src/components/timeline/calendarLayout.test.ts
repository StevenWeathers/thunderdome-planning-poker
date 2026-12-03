import { describe, expect, it } from 'vitest';

import { addMonths, calendarMonth, monthOf } from './calendarLayout';

const entry = (id: string, start: string, end: string) => ({ id, start, end });

describe('addMonths', () => {
  it('moves across years', () => {
    expect(addMonths('2026-12', 1)).toBe('2027-01');
    expect(addMonths('2027-01', -1)).toBe('2026-12');
    expect(addMonths('2027-03', 0)).toBe('2027-03');
    expect(monthOf('2027-03-14')).toBe('2027-03');
  });
});

describe('calendarMonth', () => {
  it('has whole weeks from the week day, covering the month', () => {
    // February 2027 starts on a Monday and has 28 days
    const monday = calendarMonth([], '2027-02', 1);
    expect(monday).toHaveLength(4);
    expect(monday[0].days[0]).toEqual({ date: '2027-02-01', inMonth: true });

    // from a Sunday, the week holds the Sunday before
    const sunday = calendarMonth([], '2027-02', 7);
    expect(sunday[0].days[0]).toEqual({ date: '2027-01-31', inMonth: false });
    expect(sunday).toHaveLength(5);
    expect(sunday[4].days[6].date).toBe('2027-03-06');
  });

  it('places a bar over the days it covers, split by week', () => {
    // Wed 3 Feb to Tue 9 Feb: four days in the first week, two in the second
    const weeks = calendarMonth([entry('a', '2027-02-03', '2027-02-09')], '2027-02', 1);

    expect(weeks[0].bars).toEqual([
      { entry: entry('a', '2027-02-03', '2027-02-09'), column: 2, length: 5, lane: 0, starts: true, ends: false },
    ]);
    expect(weeks[1].bars).toEqual([
      { entry: entry('a', '2027-02-03', '2027-02-09'), column: 0, length: 2, lane: 0, starts: false, ends: true },
    ]);
    expect(weeks[2].bars).toEqual([]);
  });

  it('puts overlapping bars in lanes, and reuses a lane once it is free', () => {
    const weeks = calendarMonth(
      [
        entry('a', '2027-02-01', '2027-02-03'),
        entry('b', '2027-02-02', '2027-02-04'),
        entry('c', '2027-02-05', '2027-02-05'),
      ],
      '2027-02',
      1,
    );

    expect(weeks[0].bars.map(bar => [bar.entry.id, bar.lane])).toEqual([
      ['a', 0],
      ['b', 1],
      ['c', 0],
    ]);
    expect(weeks[0].lanes).toBe(2);
  });

  it('gives a single date one day, and leaves out what has none', () => {
    const weeks = calendarMonth([entry('a', '', '2027-02-10'), entry('b', '', '')], '2027-02', 1);

    expect(weeks[1].bars).toHaveLength(1);
    expect(weeks[1].bars[0]).toMatchObject({ column: 2, length: 1 });
    expect(weeks.flatMap(week => week.bars).filter(bar => bar.entry.id === 'b')).toEqual([]);
  });
});
