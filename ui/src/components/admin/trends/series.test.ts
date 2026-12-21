import { describe, expect, it } from 'vitest';
import { daysThrough, lineRuns, trendSeries } from './series';

const stat = (day: string, metric: string, value: number, estimated = false) => ({ day, metric, value, estimated });

describe('daysThrough', () => {
  it('lists the UTC days ending at the given one, oldest first', () => {
    expect(daysThrough(new Date('2027-01-02T23:30:00Z'), 4)).toEqual([
      '2026-12-30',
      '2026-12-31',
      '2027-01-01',
      '2027-01-02',
    ]);
  });
});

describe('trendSeries', () => {
  const days = ['2027-01-01', '2027-01-02', '2027-01-03', '2027-01-04', '2027-01-05'];

  it('leaves a day that was not recorded as a gap, not zero', () => {
    const series = trendSeries(days, [
      stat('2027-01-01', 'teams_new', 2),
      stat('2027-01-03', 'teams_new', 0),
      stat('2027-01-05', 'teams_new', 4),
    ]);

    expect(series('teams_new').map(p => p?.value ?? null)).toEqual([2, null, 0, null, 4]);
  });

  it('takes a new count missing between estimated days as an estimated zero', () => {
    const series = trendSeries(days, [
      stat('2027-01-02', 'teams_new', 3, true),
      stat('2027-01-04', 'retros_new', 1),
      stat('2027-01-04', 'teams_new', 1),
    ]);

    // nothing is known of the first day, and the 5th was missed after recording began
    expect(series('teams_new')).toEqual([
      null,
      { value: 3, estimated: true },
      { value: 0, estimated: true },
      { value: 1, estimated: false },
      null,
    ]);
    expect(series('retros_new')[1]).toEqual({ value: 0, estimated: true });
    // only new counts are ever estimated
    expect(series('active_users_1d')).toEqual([null, null, null, null, null]);
    expect(series('teams_total')[2]).toBeNull();
  });

  it('stops estimating at the last estimated day when nothing was recorded since', () => {
    const series = trendSeries(days, [
      stat('2027-01-01', 'teams_new', 1, true),
      stat('2027-01-03', 'teams_new', 1, true),
    ]);

    expect(series('teams_new').map(p => p?.value ?? null)).toEqual([1, 0, 1, null, null]);
  });
});

describe('lineRuns', () => {
  const real = { value: 1, estimated: false };
  const guess = { value: 1, estimated: true };

  it('breaks the line at gaps and keeps lone points out of it', () => {
    expect(lineRuns([real, real, null, real, null, real, real])).toEqual([
      { estimated: false, indexes: [0, 1] },
      { estimated: false, indexes: [5, 6] },
    ]);
  });

  it('draws the way to or from an estimate as estimated', () => {
    expect(lineRuns([guess, guess, real, real, real])).toEqual([
      { estimated: true, indexes: [0, 1, 2] },
      { estimated: false, indexes: [2, 3, 4] },
    ]);
  });
});
