import type { ApiClient } from '../../types/apiclient';
import type { WorkItem } from '../../types/workitem';

/** the most items the server returns at once */
export const itemPageSize = 1000;

export type ItemList = { items: WorkItem[]; count: number };

/**
 * Loads the first items a query matches, as many requests as it takes to hold the number wanted.
 * The query is the filter part of the items URL, such as `backlog=true`.
 */
export async function loadItems(
  xfetch: ApiClient,
  projectPrefix: string,
  query: string,
  wanted = itemPageSize,
): Promise<ItemList> {
  const page = (offset: number) =>
    xfetch(`${projectPrefix}/items?${query}&limit=${itemPageSize}${offset ? `&offset=${offset}` : ''}`).then(res =>
      res.json(),
    );

  const first = await page(0);
  const items: WorkItem[] = [...first.data];
  // the latest answer's, as items can come and go meanwhile
  let count: number = first.meta.count;
  // an item can move between pages while they load, and must not be listed twice
  const seen = new Set(items.map(item => item.id));
  for (let offset = itemPageSize; offset < Math.min(wanted, count); offset += itemPageSize) {
    const answer = await page(offset);
    const next: WorkItem[] = answer.data;
    count = answer.meta.count;
    for (const item of next) {
      if (!seen.has(item.id)) {
        seen.add(item.id);
        items.push(item);
      }
    }
    if (next.length === 0) {
      break;
    }
  }

  return { items, count };
}
