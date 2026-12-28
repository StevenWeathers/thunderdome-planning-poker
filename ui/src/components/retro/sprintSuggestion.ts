import type { SprintChoice } from '../../types/sprint';

// a retro is taken to be about a sprint that ended this recently, or that ends this soon
const endedDays = 14;
const endingDays = 3;

const dayMs = 24 * 60 * 60 * 1000;
const day = (date: Date) => Date.UTC(date.getFullYear(), date.getMonth(), date.getDate()) / dayMs;

/** the day the sprint was completed, or an active one ends, undefined when a retro isn't likely to be about it */
function endedOn(sprint: SprintChoice, today: number): number | undefined {
  let ended: number;
  if (sprint.state === 'completed' && sprint.completedAt) {
    ended = day(new Date(sprint.completedAt));
  } else if (sprint.state === 'active' && sprint.endDate) {
    const end = Date.parse(sprint.endDate) / dayMs;
    if (end > today + endingDays) {
      return undefined;
    }
    ended = Math.min(end, today);
  } else {
    return undefined;
  }

  return ended >= today - endedDays ? ended : undefined;
}

/** the ID of the most recently completed or ending of a team's sprints, empty when there is no clear choice */
export function likelySprint(sprints: SprintChoice[], now = new Date()): string {
  const today = day(now);
  let best = -Infinity;
  let found: string[] = [];
  for (const sprint of sprints) {
    const ended = endedOn(sprint, today);
    if (ended === undefined || ended < best) {
      continue;
    }
    found = ended > best ? [sprint.id] : [...found, sprint.id];
    best = ended;
  }

  return found.length === 1 ? found[0] : '';
}

/** the ID of the sprint after the current one for its project and team, given sprints as the API orders them */
export function nextSprint(sprints: SprintChoice[], current: SprintChoice | undefined): string {
  if (!current) {
    return '';
  }
  const open = sprints.filter(
    sprint =>
      sprint.id !== current.id &&
      sprint.projectId === current.projectId &&
      sprint.teamId === current.teamId &&
      sprint.state !== 'completed' &&
      // one that started before the current one doesn't follow it
      !(sprint.startDate && current.startDate && sprint.startDate < current.startDate),
  );

  return (open.find(sprint => sprint.state === 'active') ?? open[0])?.id ?? '';
}
