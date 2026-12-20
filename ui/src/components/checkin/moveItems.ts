import { apiErrorCode, canMoveStatus, workflowErrorMessage } from '../workitem/itemLookups';
import { itemSaveErrors } from '../workitem/itemSaveErrors';
import type { ChosenItem } from './CheckinWorkItemPicker.svelte';
import type { ApiClient } from '../../types/apiclient';
import type { ItemLookup, ItemWorkflow } from '../../types/workitem';
import type { TranslationFunctions } from '../../i18n/i18n-types';

/** where a check-in can move an item: finished from yesterday, or started from today */
export type MoveTarget = 'done' | 'in_progress';

const preferred: Record<MoveTarget, string> = { done: 'done', in_progress: 'in-progress' };

const get = async (xfetch: ApiClient, path: string) => (await (await xfetch(path)).json()).data;
const itemPath = ({ id, projectId }: ChosenItem) => `/api/projects/${projectId}/items/${id}`;

/** whether there is anywhere to move an item from its category, finished work is never moved back */
const movable = (category: string, target: MoveTarget) =>
  target === 'done' ? category !== 'done' : category === 'todo';

/** the status the item would be moved to, or null when the person can't move it or it is there already */
export async function loadMove(xfetch: ApiClient, item: ChosenItem, target: MoveTarget): Promise<ItemLookup | null> {
  try {
    const project = `/api/projects/${item.projectId}`;
    const [details, found, options, workflows] = await Promise.all([
      get(xfetch, project),
      get(xfetch, itemPath(item)),
      get(xfetch, `${project}/item-options`),
      get(xfetch, `${project}/item-workflow`),
    ]);
    const statuses: ItemLookup[] = options.statuses;
    const current = statuses.find(status => status.id === found.statusId);
    if (
      details.meta?.role === 'VIEWER' ||
      details.archivedAt ||
      found.archivedAt ||
      !current ||
      !movable(current.category, target)
    ) {
      return null;
    }

    // blocked is in progress too, but isn't where work is started
    const candidates = statuses
      .filter(s => !s.hidden && !s.notDelivered && s.category === target && s.key !== 'blocked')
      .sort(
        (a, b) =>
          Number(b.key === preferred[target]) - Number(a.key === preferred[target]) || a.sortOrder - b.sortOrder,
      );
    const allowed = candidates.find(status =>
      canMoveStatus(workflows as ItemWorkflow[], found.typeId, found.statusId, status.id),
    );

    // with none allowed it is still offered, so that trying says why
    return allowed ?? candidates[0] ?? null;
  } catch {
    return null;
  }
}

export interface Move {
  item: ChosenItem;
  statusId: string;
}

/** moves the items one by one, giving those that couldn't be with why */
export async function moveItems(
  xfetch: ApiClient,
  moves: Move[],
  LL: TranslationFunctions,
): Promise<{ item: ChosenItem; reason: string }[]> {
  const failed: { item: ChosenItem; reason: string }[] = [];

  for (const { item, statusId } of moves) {
    try {
      await (await xfetch(itemPath(item), { method: 'PATCH', body: { statusId } })).json();
    } catch (error) {
      const code = await apiErrorCode(error);
      failed.push({
        item,
        reason: itemSaveErrors(LL)[code]?.() ?? (workflowErrorMessage(code, LL) || LL.workItemSaveError()),
      });
    }
  }

  return failed;
}
