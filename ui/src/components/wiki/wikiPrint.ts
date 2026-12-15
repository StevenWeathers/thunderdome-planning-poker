import { sortedChildren } from './treeOrder';

import type { WikiLinkedItem, WikiPageSummary } from '../../types/wiki';

/** a page as it is printed */
export type PrintPage = {
  id: string;
  title: string;
  icon: string;
  /** how far below the page printed first it is, 0 for that one */
  depth: number;
  /** HTML the server has sanitized */
  bodyHtml: string;
  /** the work items the page names that the reader can open, which cards in it show */
  items?: WikiLinkedItem[] | null;
};

/** what a comment looks like on paper */
export type PrintComment = {
  id: string;
  userName: string;
  createdAt: string;
  /** HTML the server has sanitized */
  html: string;
  /** a reply to another comment */
  reply: boolean;
  resolved: boolean;
};

/** a page and those below it in the order the tree shows them, with how far below the page each is */
export function printOrder(pages: WikiPageSummary[], rootId: string): { id: string; depth: number }[] {
  const order: { id: string; depth: number }[] = [];
  const seen = new Set<string>();
  const walk = (id: string, depth: number) => {
    // each page once, even should the data loop
    if (seen.has(id)) {
      return;
    }
    seen.add(id);
    order.push({ id, depth });
    for (const child of sortedChildren(pages, id)) {
      walk(child.id, depth + 1);
    }
  };
  if (pages.some(page => page.id === rootId)) {
    walk(rootId, 0);
  }

  return order;
}

const PAGE_LINK = /\/wiki\/([0-9a-fA-F]{8}(?:-[0-9a-fA-F]{4}){3}-[0-9a-fA-F]{12})(?:[?#].*)?$/;

/** the page a link goes to when it is one of those printed, as it is written in a page of a wiki */
export function printedPageOf(href: string, ids: Set<string>): string | null {
  let path = href;
  try {
    path = new URL(href, window.location.origin).pathname;
  } catch {
    // an address that isn't one is left alone
  }
  const id = PAGE_LINK.exec(path)?.[1]?.toLowerCase();

  return id && ids.has(id) ? id : null;
}

/** the id of the element a printed page is, which the contents and links between pages go to */
export const printAnchor = (id: string) => `wiki-print-${id}`;

/** points the links to pages that are printed too at them, as a printed document has no other way to follow them */
export function linkPrintedPages(root: HTMLElement, ids: Set<string>) {
  for (const link of root.querySelectorAll<HTMLAnchorElement>('a[href]')) {
    if (link.closest('.wiki-print-contents')) {
      continue;
    }
    const id = printedPageOf(link.getAttribute('href') ?? '', ids);
    if (id) {
      link.setAttribute('href', `#${printAnchor(id)}`);
      link.removeAttribute('target');
    }
  }
}

/** opens what folds away, which a reader of paper can't */
export function openFolds(root: HTMLElement) {
  root.querySelectorAll('details').forEach(fold => {
    fold.open = true;
  });
}
