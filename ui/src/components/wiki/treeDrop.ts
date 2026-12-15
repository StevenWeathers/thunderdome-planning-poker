import { sortedChildren } from './treeOrder';

import type { WikiPageSummary } from '../../types/wiki';

// pages under one that is ordered by title or by change have no place to put by hand, so a page goes last
const byHand = (pages: WikiPageSummary[], parentId: string | null) =>
  !parentId || (pages.find(page => page.id === parentId)?.childrenSort ?? 'manual') === 'manual';

/** where over a page in the tree something is dropped: above it, onto it to go below it, or under it */
export type DropZone = 'before' | 'inside' | 'after';

/** what the move API takes: the page it goes under, null for the top, and its place among the pages there */
export type DropPlace = { parentId: string | null; position: number };

/** the top and bottom quarter of a row are beside the page, the rest of it is on it */
export function zoneAt(offset: number, height: number): DropZone {
  if (height <= 0) {
    return 'inside';
  }
  const share = offset / height;

  return share < 0.25 ? 'before' : share > 0.75 ? 'after' : 'inside';
}

/** whether the page is the ancestor or one of the pages below it */
export function isWithin(pages: WikiPageSummary[], ancestorId: string, pageId: string): boolean {
  const byId = new Map(pages.map(page => [page.id, page]));
  const seen = new Set<string>();
  let at: string | null | undefined = pageId;
  while (at && !seen.has(at)) {
    if (at === ancestorId) {
      return true;
    }
    seen.add(at);
    at = byId.get(at)?.parentId;
  }

  return false;
}

/**
 * Where dropping a page over another puts it, null where it can't go there or is already there. The place counts the
 * pages there without the one being moved, as the API does.
 */
export function dropPlace(pages: WikiPageSummary[], dragId: string, overId: string, zone: DropZone): DropPlace | null {
  const dragged = pages.find(page => page.id === dragId);
  const over = pages.find(page => page.id === overId);
  // a page can't go under itself or one of its own subpages
  if (!dragged || !over || isWithin(pages, dragId, overId)) {
    return null;
  }

  const parentId = zone === 'inside' ? over.id : over.parentId;
  const beside = pages.filter(page => page.parentId === parentId && page.id !== dragId);
  const hand = byHand(pages, parentId);
  const position =
    zone === 'inside' || !hand
      ? beside.length
      : beside.findIndex(page => page.id === overId) + (zone === 'after' ? 1 : 0);

  // where it already is, which under pages ordered by something else is wherever it is
  const there = pages.filter(page => page.parentId === dragged.parentId);
  if (dragged.parentId === parentId && (!hand || there.findIndex(page => page.id === dragId) === position)) {
    return null;
  }

  return { parentId, position };
}

/** the place a page goes to by one step of the keyboard, null where it can't */
export type KeyMove = 'up' | 'down' | 'in' | 'out';

export function keyPlace(pages: WikiPageSummary[], pageId: string, move: KeyMove): DropPlace | null {
  const page = pages.find(other => other.id === pageId);
  if (!page) {
    return null;
  }
  const siblings = sortedChildren(pages, page.parentId);
  const at = siblings.findIndex(other => other.id === pageId);
  // among pages ordered by something else there is no step up or down
  if ((move === 'up' || move === 'down') && !byHand(pages, page.parentId)) {
    return null;
  }

  switch (move) {
    case 'up':
      return at > 0 ? { parentId: page.parentId, position: at - 1 } : null;
    case 'down':
      return at < siblings.length - 1 ? { parentId: page.parentId, position: at + 1 } : null;
    case 'in': {
      // under the page above, last among its pages
      const above = siblings[at - 1];

      return above ? { parentId: above.id, position: pages.filter(other => other.parentId === above.id).length } : null;
    }
    default: {
      // out a level, just after the page it was under
      const parent = pages.find(other => other.id === page.parentId);
      if (!parent) {
        return null;
      }
      const beside = pages.filter(other => other.parentId === parent.parentId);

      return { parentId: parent.parentId, position: beside.findIndex(other => other.id === parent.id) + 1 };
    }
  }
}
