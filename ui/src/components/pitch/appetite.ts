import { addDays, dayLength } from '../sprint/cooldown';

/** how long the appetites are until a project says otherwise */
export const defaultBigAppetiteWeeks = 6;
export const defaultSmallAppetiteWeeks = 2;

export type TimeLeft = {
  /** the day the work is due, YYYY-MM-DD */
  due: string;
  /** days from today until then, negative once past it */
  daysLeft: number;
};

/**
 * What is left of an appetite of so many weeks, counted from when work started and due no later than the sprint ends.
 * Null before any work has started.
 */
export function timeLeft(
  startedAt: string | null | undefined,
  weeks: number,
  sprintEnd: string,
  today: string,
): TimeLeft | null {
  if (!startedAt) {
    return null;
  }
  // the day it started on where the viewer is
  const started = new Date(startedAt);
  const startDay = new Date(started.getTime() - started.getTimezoneOffset() * 60000).toISOString().slice(0, 10);
  let due = addDays(startDay, weeks * 7 - 1);
  if (sprintEnd && sprintEnd < due) {
    due = sprintEnd;
  }

  return { due, daysLeft: Math.round((Date.parse(due) - Date.parse(today)) / dayLength) };
}
