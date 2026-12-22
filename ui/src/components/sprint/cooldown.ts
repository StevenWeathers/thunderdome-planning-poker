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

/**
 * the day a sprint starting on a date is suggested to end: as long as the one before it, or the default length when
 * there is none. Empty when the date can't be read.
 */
export function suggestedEnd(startDate: string, previous?: Sprint, defaultDays = 14): string {
  if (Number.isNaN(Date.parse(startDate))) {
    return '';
  }
  const days =
    previous?.startDate && previous.endDate
      ? Math.round((Date.parse(previous.endDate) - Date.parse(previous.startDate)) / dayLength)
      : defaultDays;

  return addDays(startDate, days);
}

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

/**
 * the day a new sprint is suggested to start: following the last of its team's by end date, planned ones included, and
 * the cooldown after it if there are cooldowns. Today when there is none to follow, and never before it.
 */
export function nextStart(sprints: Sprint[], teamId: string, cooldownWeeks: number, today: string): string {
  const last = sprints
    .filter(sprint => sprint.endDate && (sprint.teamId ?? '') === teamId)
    .map(sprint => sprint.endDate)
    .sort()
    .at(-1);
  if (!last) {
    return today;
  }
  const after = addDays(last, cooldownWeeks * 7 + 1);

  return after > today ? after : today;
}

// a cooldown is chosen wherever a sprint is, told apart by the start of the value
const cooldownPrefix = 'cooldown:';

export const cooldownValue = (sprintId: string) => cooldownPrefix + sprintId;

/** the sprint whose cooldown a chosen value names, empty when it names a sprint or nothing */
export const cooldownSprint = (value: string) =>
  value.startsWith(cooldownPrefix) ? value.slice(cooldownPrefix.length) : '';

/** the sprints whose cooldown can still take work, along with the one an item is already in */
export const openCooldowns = (sprints: Sprint[], enabled: boolean, keep?: string | null, day = today()) =>
  enabled
    ? sprints.filter(sprint => sprint.id === keep || (!!sprint.cooldownEndDate && sprint.cooldownEndDate >= day))
    : [];

/** the open cooldowns that have begun, their sprint being over */
export const runningCooldowns = (sprints: Sprint[], enabled: boolean, day = today()) =>
  openCooldowns(sprints, enabled, null, day).filter(sprint => sprint.state === 'completed' || sprint.endDate < day);
