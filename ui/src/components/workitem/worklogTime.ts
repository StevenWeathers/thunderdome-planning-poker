// the most time one work log entry holds, as the server holds it to
export const maxWorklogMinutes = 60000;

/**
 * Reads a duration such as "1h 30m", "1h30", "45m", "1.5h" or "1:30" as minutes. Nothing else is a duration, and a
 * number without a unit is not, as it could be hours or minutes. Time spent is at least a minute. Time remaining may be
 * none, so with allowZero "0" is a duration too, as nothing is the same in any unit.
 */
export function parseDuration(text: string, { allowZero = false }: { allowZero?: boolean } = {}): number | null {
  const value = text.trim().toLowerCase();
  if (value === '') {
    return null;
  }
  const least = allowZero ? 0 : 1;
  if (allowZero && value === '0') {
    return 0;
  }

  const clock = /^(\d{1,4}):([0-5]\d)$/.exec(value);
  if (clock) {
    return finish(Number(clock[1]) * 60 + Number(clock[2]), least);
  }

  const parts = /^(?:(\d+(?:[.,]\d+)?)\s*h(?:ours?|rs?)?)?\s*(?:(\d+)\s*(?:m(?:in(?:ute)?s?)?)?)?$/.exec(value);
  if (!parts || (parts[1] === undefined && parts[2] === undefined)) {
    return null;
  }
  // a bare number is only taken as minutes after hours, as in "1h 30"
  if (parts[1] === undefined && !/m/.test(value)) {
    return null;
  }

  const hours = parts[1] === undefined ? 0 : Number(parts[1].replace(',', '.'));
  const minutes = parts[2] === undefined ? 0 : Number(parts[2]);

  return finish(Math.round(hours * 60) + minutes, least);
}

function finish(minutes: number, least: number): number | null {
  return minutes >= least && minutes <= maxWorklogMinutes ? minutes : null;
}

/** Writes minutes as "1h 30m", "2h" or "45m" */
export function formatDuration(minutes: number): string {
  const hours = Math.floor(minutes / 60);
  const rest = minutes % 60;
  if (hours === 0) {
    return `${rest}m`;
  }

  return rest === 0 ? `${hours}h` : `${hours}h ${rest}m`;
}

const pad = (n: number) => String(n).padStart(2, '0');

/** Writes a moment as the local date and time a datetime-local input takes, to the minute */
export function toLocalInput(date: Date): string {
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}T${pad(date.getHours())}:${pad(date.getMinutes())}`;
}

/** Reads what a datetime-local input holds, in local time, as a moment. Nothing that isn't one is. */
export function fromLocalInput(value: string): Date | null {
  if (!/^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}(:\d{2})?$/.test(value)) {
    return null;
  }
  const date = new Date(value);

  return Number.isNaN(date.getTime()) ? null : date;
}

/** Writes hours, such as an original estimate, as "6.5h" */
export function formatHours(hours: number): string {
  return `${Number(hours.toFixed(2))}h`;
}
