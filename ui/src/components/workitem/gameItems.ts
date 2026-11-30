import type { WorkItem } from '../../types/workitem';

/** the most work items one request brings into a Poker Planning game */
export const gameMaxItems = 100;

/** the items offered as chosen for estimating: those without points, or all of them when each has some */
export function itemsToEstimate(items: WorkItem[]): string[] {
  const unestimated = items.filter(item => !item.storyPoints);

  return (unestimated.length ? unestimated : items).slice(0, gameMaxItems).map(item => item.id);
}
