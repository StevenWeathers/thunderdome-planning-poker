import type { Sprint } from '../../types/sprint';

export const dayLength = 86400000;

/** how long a cooldown is until a project says otherwise */
export const defaultCooldownWeeks = 2;

// dates alone are read as UTC, so no change of clocks gets in the way of counting days between them
export const addDays = (date: string, days: number) =>
  new Date(Date.parse(date) + days * dayLength).toISOString().slice(0, 10);

/** the day a moment falls on in the viewer's time zone */
export const localDay = (moment: Date) =>
  new Date(moment.getTime() - moment.getTimezoneOffset() * 60000).toISOString().slice(0, 10);

/** today in the viewer's time zone */
export const today = () => localDay(new Date());

/** the first and last day of the cooldown after a sprint ending on a date */
export const cooldownDates = (endDate: string, weeks: number) => ({
  start: addDays(endDate, 1),
  end: addDays(endDate, weeks * 7),
});

/**
 * the day a sprint is suggested to start so that it follows the cooldown of those its team has started, going by when
 * they were planned to end. Never before today, and undefined when there is none to follow.
 */
export function startAfterCooldown(
  sprints: Sprint[],
  next: Pick<Sprint, 'id' | 'teamId'>,
  weeks: number,
  today: string,
): string | undefined {
  const ends = sprints
    .filter(sprint => sprint.id !== next.id && sprint.startedAt && sprint.endDate)
    .filter(sprint => (sprint.teamId ?? '') === (next.teamId ?? ''))
    .map(sprint => sprint.endDate)
    .sort();
  const last = ends.at(-1);
  if (!last) {
    return undefined;
  }
  const after = addDays(cooldownDates(last, weeks).end, 1);

  return after > today ? after : today;
}
