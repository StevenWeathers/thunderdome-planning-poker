import type { RoadmapItem } from '../../types/roadmap';

export type Counted = { done: number; total: number };

/** how much of the work under an epic, or in a release, is done; null for other work items, and when there is none */
export function roadmapItemProgress(item: RoadmapItem): Counted | null {
  if (!item.progress) {
    return null;
  }
  const total = item.progress.toDo + item.progress.inProgress + item.progress.done;

  return total === 0 ? null : { done: item.progress.done, total };
}

/** how many of the roadmap's work items are done. Releases are left out, their work counts on its own. */
export function roadmapProgress(items: RoadmapItem[]): Counted {
  const counted = items.filter(item => item.kind === 'item' && !item.archived);

  return { done: counted.filter(item => item.statusCategory === 'done').length, total: counted.length };
}

/**
 * the work items that block each one and are to end after it starts, by the item's ID. Work that is done is no
 * problem, and neither is any with a date missing.
 */
export function blockerConflicts(items: RoadmapItem[]): Map<string, RoadmapItem[]> {
  const byId = new Map(items.map(item => [item.id, item]));
  const conflicts = new Map<string, RoadmapItem[]>();

  for (const item of items) {
    const late = (item.blockedBy ?? [])
      .map(id => byId.get(id))
      .filter(
        (blocker): blocker is RoadmapItem =>
          !!blocker &&
          blocker.statusCategory !== 'done' &&
          !!item.startDate &&
          !!(blocker.endDate || blocker.startDate) &&
          (blocker.endDate || blocker.startDate) > item.startDate,
      );
    if (late.length) {
      conflicts.set(item.id, late);
    }
  }

  return conflicts;
}
