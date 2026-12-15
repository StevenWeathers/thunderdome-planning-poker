import type { WikiPageSummary } from '../../types/wiki';

/** the pages in the order the tree shows them: each one followed by the pages below it */
export function treeOrder(pages: WikiPageSummary[]): string[] {
  const order: string[] = [];
  const seen = new Set<string>();
  const walk = (parentId: string | null) => {
    for (const page of pages) {
      // a page is listed once, even should the data loop
      if (page.parentId === parentId && !seen.has(page.id)) {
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
