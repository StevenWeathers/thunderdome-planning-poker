import { afterEach, describe, expect, it } from 'vitest';
import { readTimesheetFilters, writeTimesheetFilters } from './timesheetFilters';

const sam = '6f1c1f7e-8a3b-4f43-9a55-0f6a3c1b2d10';

describe('readTimesheetFilters', () => {
  it('reads the days and the member the address names', () => {
    expect(readTimesheetFilters(`?from=2026-12-01&to=2026-12-14&userId=${sam}`)).toEqual({
      period: { from: '2026-12-01', to: '2026-12-14' },
      memberId: sam,
    });
  });

  it('takes a period of a single day and one of the most days there can be', () => {
    expect(readTimesheetFilters('?from=2026-12-01&to=2026-12-01').period).toEqual({
      from: '2026-12-01',
      to: '2026-12-01',
    });
    expect(readTimesheetFilters('?from=2026-10-01&to=2026-12-01').period).toEqual({
      from: '2026-10-01',
      to: '2026-12-01',
    });
  });

  it.each([
    ['names no days', ''],
    ['names only the first day', '?from=2026-12-01'],
    ['names only the last day', '?to=2026-12-01'],
    ['names something that is not a day', '?from=yesterday&to=2026-12-01'],
    ['names a day there is not', '?from=2026-02-31&to=2026-03-02'],
    ['ends before it begins', '?from=2026-12-02&to=2026-12-01'],
    ['has too many days', '?from=2026-10-01&to=2026-12-02'],
  ])('has no period when the address %s', (_, search) => {
    expect(readTimesheetFilters(search).period).toBeNull();
  });

  it('is of all members when the address names none, or not an ID', () => {
    expect(readTimesheetFilters('').memberId).toBe('');
    expect(readTimesheetFilters('?userId=sam').memberId).toBe('');
  });
});

describe('writeTimesheetFilters', () => {
  afterEach(() => {
    window.history.replaceState(null, '', window.location.pathname);
  });

  const query = () => new URLSearchParams(window.location.search);

  it('names the days and the member in place, keeping what else the address says', () => {
    window.history.replaceState({ kept: true }, '', '?other=1#part');
    const length = window.history.length;

    writeTimesheetFilters({ from: '2026-12-01', to: '2026-12-07' }, sam);

    expect(Object.fromEntries(query())).toEqual({
      other: '1',
      from: '2026-12-01',
      to: '2026-12-07',
      userId: sam,
    });
    expect(window.location.hash).toBe('#part');
    expect(window.history.state).toEqual({ kept: true });
    expect(window.history.length).toBe(length);
  });

  it('leaves the member out for all of them', () => {
    window.history.replaceState(null, '', `?userId=${sam}`);

    writeTimesheetFilters({ from: '2026-12-01', to: '2026-12-07' }, '');

    expect(query().has('userId')).toBe(false);
  });
});
