import { titleFromText } from './parkingLotView';
import type { ChosenItem } from './CheckinWorkItemPicker.svelte';
import type { ApiClient } from '../../types/apiclient';

/** the most characters of a flag's reason, as the server holds it to */
const reasonMax = 500;

/** whether flagging an item can be offered to the person */
export type FlagState = 'offered' | 'flagged' | 'unavailable';

const get = async (xfetch: ApiClient, path: string) => (await (await xfetch(path)).json()).data;

export async function loadFlagState(xfetch: ApiClient, { id, projectId }: ChosenItem): Promise<FlagState> {
  try {
    const [project, item] = await Promise.all([
      get(xfetch, `/api/projects/${projectId}`),
      get(xfetch, `/api/projects/${projectId}/items/${id}`),
    ]);
    if (project.meta?.role === 'VIEWER' || project.archivedAt || item.archivedAt) {
      return 'unavailable';
    }

    return item.flag ? 'flagged' : 'offered';
  } catch {
    return 'unavailable';
  }
}

/** flags the items with the blockers' text, leaving any flagged meanwhile as they are. Gives those that failed. */
export async function flagBlockers(xfetch: ApiClient, items: ChosenItem[], blockers: string): Promise<ChosenItem[]> {
  const reason = titleFromText(blockers, reasonMax);
  const failed: ChosenItem[] = [];

  for (const item of items) {
    const path = `/api/projects/${item.projectId}/items/${item.id}`;
    try {
      if (!(await get(xfetch, path)).flag) {
        await (await xfetch(`${path}/flag`, { method: 'PUT', body: { reason } })).json();
      }
    } catch {
      failed.push(item);
    }
  }

  return failed;
}
