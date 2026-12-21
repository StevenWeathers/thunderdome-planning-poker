// The filters of the timesheet, which are kept in the page's address so that a view can be shared. They go by the
// names the timesheet API takes them by.

import { isDay } from '../checkin/checkinDay';
import { maxTimesheetDays, spanDays } from './timesheet';

export type TimesheetPeriod = { from: string; to: string };

const uuid = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;

/**
 * what the address asks for. The period is null unless both of its days are there and the page can show them, and the
 * member is empty, for all of them, unless it is an ID.
 */
export function readTimesheetFilters(search: string): { period: TimesheetPeriod | null; memberId: string } {
  const query = new URLSearchParams(search);
  const from = query.get('from') ?? '';
  const to = query.get('to') ?? '';
  const userId = query.get('userId') ?? '';
  const shown = isDay(from) && isDay(to) && from <= to && spanDays(from, to) <= maxTimesheetDays;

  return {
    period: shown ? { from, to } : null,
    memberId: uuid.test(userId) ? userId.toLowerCase() : '',
  };
}

/**
 * names the filters in the address, in place so that Back doesn't go through every period shown. A null period leaves
 * the days it names as they are.
 */
export function writeTimesheetFilters(period: TimesheetPeriod | null, memberId: string): void {
  const url = new URL(window.location.href);
  if (period) {
    url.searchParams.set('from', period.from);
    url.searchParams.set('to', period.to);
  }
  if (memberId) {
    url.searchParams.set('userId', memberId);
  } else {
    url.searchParams.delete('userId');
  }
  window.history.replaceState(window.history.state, '', url.pathname + url.search + url.hash);
}
