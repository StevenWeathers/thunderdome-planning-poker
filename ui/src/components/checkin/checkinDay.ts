// Days of check-ins, as YYYY-MM-DD strings, and the one the page's address names.

/** the day moved by a number of days; empty when it isn't a day */
export function shiftDay(day: string, by: number): string {
  const [year, month, date] = /^\d{4}-\d{2}-\d{2}$/.test(day) ? day.split('-').map(Number) : [];
  return year ? new Date(Date.UTC(year, month - 1, date + by)).toISOString().slice(0, 10) : '';
}

// one such as 31 February moves on to another day
export const isDay = (day: string) => day !== '' && shiftDay(day, 0) === day;

/** the day the address names, and the check-in it links to */
export function readAddress(): { date: string | null; checkinId: string } {
  const params = new URLSearchParams(window.location.search);
  return { date: params.get('date'), checkinId: params.get('checkin') ?? '' };
}

/** names the day in the address, or none, in place so that Back doesn't go through every day shown */
export function writeAddress(date: string | null): void {
  const url = new URL(window.location.href);
  if (date) {
    url.searchParams.set('date', date);
  } else {
    url.searchParams.delete('date');
  }
  url.searchParams.delete('checkin');

  if (url.href !== window.location.href) {
    window.history.replaceState(window.history.state, '', url.pathname + url.search + url.hash);
  }
}
