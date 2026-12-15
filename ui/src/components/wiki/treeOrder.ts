import type { WikiPageSummary } from '../../types/wiki';

/**
 * the pages under a page, or at the top, in the order the tree shows them: by hand, as they come, unless the page says
 * to order them by title or by when they were last saved
 */
export function sortedChildren(pages: WikiPageSummary[], parentId: string | null): WikiPageSummary[] {
  const found = pages.filter(page => page.parentId === parentId);
  const sort = parentId ? (pages.find(page => page.id === parentId)?.childrenSort ?? 'manual') : 'manual';
  if (sort === 'title') {
    return found.sort((a, b) => a.title.localeCompare(b.title, undefined, { sensitivity: 'base', numeric: true }));
  }
  if (sort === 'changed') {
    return found.sort((a, b) => (b.updatedAt ?? '').localeCompare(a.updatedAt ?? ''));
  }

  return found;
}

/** the pages in the order the tree shows them: each one followed by the pages below it */
export function treeOrder(pages: WikiPageSummary[]): string[] {
  const order: string[] = [];
  const seen = new Set<string>();
  const walk = (parentId: string | null) => {
    for (const page of sortedChildren(pages, parentId)) {
      // a page is listed once, even should the data loop
      if (!seen.has(page.id)) {
        seen.add(page.id);
        order.push(page.id);
        walk(page.id);
      }
    }
  };
  walk(null);

  return order;
}

/** the page after (1) or before (-1) the one open, the first of them when none is open and the way is forward */
export function neighbour(order: string[], current: string | undefined, by: 1 | -1): string | undefined {
  const at = current ? order.indexOf(current) : -1;
  if (at < 0) {
    return by > 0 ? order[0] : undefined;
  }

  return order[at + by];
}

/** the pages from the top down to the page, the page last, empty when it isn't there */
export function ancestry(pages: WikiPageSummary[], pageId: string): WikiPageSummary[] {
  const byId = new Map(pages.map(page => [page.id, page]));
  const chain: WikiPageSummary[] = [];
  const seen = new Set<string>();
  for (let at = byId.get(pageId); at && !seen.has(at.id); at = at.parentId ? byId.get(at.parentId) : undefined) {
    seen.add(at.id);
    chain.unshift(at);
  }

  return chain;
}
