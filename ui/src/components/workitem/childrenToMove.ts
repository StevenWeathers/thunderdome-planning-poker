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

/** a question of whether to move the children along with their parent's release or sprint */
export type ChildrenOffer = { field: 'releaseId' | 'sprintId'; itemIds: string[]; groupId: string; name: string };

/**
 * The offers after a save: one for the release and one for the sprint, when the save changed it and there are children
 * to move. An offer still waiting for a field this save changed is replaced, the others stay.
 */
export function offersAfterSave(
  before: Pick<WorkItem, 'releaseId' | 'sprintId'>,
  after: Pick<WorkItem, 'releaseId' | 'sprintId' | 'releaseName' | 'sprintName'>,
  changes: Record<string, unknown>,
  children: WorkItem[],
  waiting: ChildrenOffer[],
): ChildrenOffer[] {
  const asked = (['releaseId', 'sprintId'] as const).filter(field => field in changes);
  const found = asked.flatMap(field => {
    const from = before[field] ?? null;
    const to = after[field] ?? null;
    const following = from === to ? [] : childrenToMove(children, from, to, field);
    const name = (field === 'releaseId' ? after.releaseName : after.sprintName) ?? '';

    return following.length ? [{ field, itemIds: following.map(child => child.id), groupId: to ?? '', name }] : [];
  });

  return [...waiting.filter(other => !asked.includes(other.field)), ...found];
}

/**
 * Sends the IDs a page at a time, as one request moves no more than a page holds. Answers how many were sent, which is
 * fewer than all when a request failed, and whether it did.
 */
export async function sendInPages(
  ids: string[],
  pageSize: number,
  send: (page: string[]) => Promise<unknown>,
): Promise<{ moved: number; failed: boolean }> {
  let moved = 0;
  try {
    for (; moved < ids.length; moved += pageSize) {
      await send(ids.slice(moved, moved + pageSize));
    }
  } catch {
    return { moved, failed: true };
  }

  return { moved: ids.length, failed: false };
}

/** the title of a clone, within the number of characters the server keeps, without cutting a character in two */
export const cloneTitle = (title: string, max = 255) => Array.from(title).slice(0, max).join('');
