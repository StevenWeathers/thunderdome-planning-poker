import type { WorkItem } from '../../types/workitem';

/** the children to offer moving along with their parent: those in none, or in the one it left */
export function childrenToMove(
  children: WorkItem[],
  from: string | null,
  to: string | null,
  field: 'releaseId' | 'sprintId' = 'releaseId',
): WorkItem[] {
  return children.filter(child => {
    const current = child[field] ?? null;

    return !child.archivedAt && current !== to && (current === null || current === from);
  });
}
