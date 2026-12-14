import { appRoutes } from '../../config';
import type { WikiLinkedItem } from '../../types/wiki';

// where a key is already a link, or is part of code
const LEFT_ALONE = 'a, code, pre';

/**
 * Makes links of the work item keys in a page that is being read. The saved page isn't changed, so that only those who
 * can open an item get a link to it.
 */
export function linkItemKeys(root: HTMLElement, items: WikiLinkedItem[]) {
  const byKey = new Map(items.map(item => [item.key, item]));
  if (byKey.size === 0) {
    return;
  }
  const pattern = /\b[A-Z0-9]{2,10}-[0-9]{1,9}\b/g;
  const walker = document.createTreeWalker(root, NodeFilter.SHOW_TEXT);
  const texts: Text[] = [];
  while (walker.nextNode()) {
    const text = walker.currentNode as Text;
    if (!text.parentElement?.closest(LEFT_ALONE)) {
      texts.push(text);
    }
  }

  for (const text of texts) {
    // from the end, so that where the earlier ones are stays right
    for (const match of [...text.data.matchAll(pattern)].reverse()) {
      const item = byKey.get(match[0]);
      if (!item) {
        continue;
      }
      const key = text.splitText(match.index);
      key.splitText(match[0].length);
      const link = document.createElement('a');
      link.href = `${appRoutes.projects}/${item.projectId}/items/${item.id}`;
      link.title = item.title;
      key.replaceWith(link);
      link.append(key);
    }
  }
}
