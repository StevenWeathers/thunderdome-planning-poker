import type { Sprint } from '../../types/sprint';

/**
 * The sprints bets are placed in: for each team, and for the whole project, what is running and the next one planned.
 * The sprints are given in the order the server lists them, open ones first and soonest first.
 */
export function bettingSprints(sprints: Sprint[]): Sprint[] {
  const planned = new Set<string>();

  return sprints
    .filter(sprint => {
      if (sprint.state !== 'planned') {
        return sprint.state === 'active';
      }
      const team = sprint.teamId ?? '';
      const next = !planned.has(team);
      planned.add(team);

      return next;
    })
    .sort((a, b) => (a.teamName || '').localeCompare(b.teamName || ''));
}
