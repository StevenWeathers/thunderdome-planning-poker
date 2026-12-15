import { mount, unmount } from 'svelte';
import WikiItemCard from './WikiItemCard.svelte';
import WikiItemTable from './WikiItemTable.svelte';
import { itemLookupName } from '../workitem/itemLookups';
import type { TranslationFunctions } from '../../i18n/i18n-types';
import type { WikiLinkedItem } from '../../types/wiki';
import type { ItemLookup, ItemLookupKind } from '../../types/workitem';

/** a status, type or priority as the person reads it: a global one translated, a custom one as named */
export function embedLookupName(
  entry: { name: string; key: string; isGlobal: boolean },
  kind: ItemLookupKind,
  LL: TranslationFunctions,
): string {
  return itemLookupName(entry as ItemLookup, kind, LL);
}

/** the status, type or priority of an item, by what it is called to the reader */
export function embedItemName(
  item: WikiLinkedItem,
  field: 'status' | 'type' | 'priority',
  LL: TranslationFunctions,
): string {
  const kind = { status: 'statuses', type: 'types', priority: 'priorities' } as const;
  if (!item[field]) {
    return '';
  }

  return embedLookupName(
    { name: item[field], key: item[`${field}Key`], isGlobal: item[`${field}Global`] },
    kind[field],
    LL,
  );
}

/** the language of the code block that holds a table of work items, which Markdown writes as a fenced block */
export const WORK_ITEMS_LANGUAGE = 'work-items';

export const EMBED_COLUMNS = ['key', 'title', 'status', 'type', 'priority', 'assignee', 'sprint', 'release'] as const;
export type EmbedColumn = (typeof EMBED_COLUMNS)[number];

export type EmbedTable = {
  /** what the server is asked for: project, status, type, sprint, release, assignee, label and limit */
  query: Record<string, string>;
  columns: EmbedColumn[];
};

const FILTERS = ['project', 'status', 'type', 'sprint', 'release', 'assignee', 'label', 'limit'];
const DEFAULT_COLUMNS: EmbedColumn[] = ['key', 'title', 'status', 'assignee'];

/**
 * Reads a table's settings, one `name: value` to a line, such as `project: TD` and `columns: key, title, status`.
 * Without a project there is nothing to ask for, so it is not a table.
 */
export function parseEmbed(text: string): EmbedTable | null {
  const query: Record<string, string> = {};
  let columns = DEFAULT_COLUMNS;
  for (const line of text.split('\n')) {
    const at = line.indexOf(':');
    if (at < 1) {
      continue;
    }
    const name = line.slice(0, at).trim().toLowerCase();
    const value = line.slice(at + 1).trim();
    if (name === 'columns') {
      const chosen = value
        .split(',')
        .map(column => column.trim().toLowerCase())
        .filter((column): column is EmbedColumn => (EMBED_COLUMNS as readonly string[]).includes(column));
      if (chosen.length) {
        columns = [...new Set(chosen)];
      }
    } else if (FILTERS.includes(name) && value) {
      query[name] = value;
    }
  }

  return query.project ? { query, columns } : null;
}

// a work item key, alone
const KEY = /^[A-Z0-9]{2,10}-[0-9]{1,9}$/;

/**
 * Shows the live work items of a page being read: a table where a code block is written as work-items, and a card
 * where a work item key stands alone in a paragraph. Only what the reader can open is in `items`, so a key they can't
 * is left as the text it is. Call the returned function before the page's text is replaced or the page is left.
 */
export function embedWorkItems(
  root: HTMLElement,
  items: WikiLinkedItem[],
  context: {
    apiPrefix: string;
    xfetch: (path: string, options?: any) => Promise<any>;
    /** is given, for each table, a promise that settles once its items have been read, such as to print after it */
    track?: (loaded: Promise<void>) => void;
  },
): () => void {
  const restore: (() => void)[] = [];
  const place = (original: HTMLElement, show: (target: HTMLElement) => Record<string, any>) => {
    const target = document.createElement('div');
    target.setAttribute('data-wiki-embed', '');
    original.replaceWith(target);
    const component = show(target);
    // the page's own text goes back, so that it is found again if the page is shown again
    restore.push(() => {
      unmount(component);
      target.replaceWith(original);
    });
  };

  root.querySelectorAll<HTMLElement>(`pre[data-language="${WORK_ITEMS_LANGUAGE}"]`).forEach(block => {
    const table = parseEmbed(block.textContent ?? '');
    if (table) {
      place(block, target => {
        let onSettled: () => void = () => {};
        context.track?.(new Promise<void>(settled => (onSettled = settled)));

        return mount(WikiItemTable, { target, props: { ...context, table, onSettled } });
      });
    }
  });

  const byKey = new Map(items.map(item => [item.key, item]));
  if (byKey.size) {
    root.querySelectorAll<HTMLElement>('p').forEach(paragraph => {
      const text = paragraph.textContent?.trim() ?? '';
      const item = KEY.test(text) ? byKey.get(text) : undefined;
      // only the key, plain or made a link, and nothing else
      const alone = [...paragraph.childNodes].every(
        node => node.nodeType === Node.TEXT_NODE || (node as HTMLElement).tagName === 'A',
      );
      if (item && alone && !paragraph.closest('table, li, blockquote')) {
        place(paragraph, target => mount(WikiItemCard, { target, props: { item } }));
      }
    });
  }

  return () => restore.forEach(undo => undo());
}

/** Writes a table's settings as the text of its block, the way parseEmbed reads them. */
export function formatEmbed(table: EmbedTable): string {
  const lines = FILTERS.filter(name => table.query[name]).map(name => `${name}: ${table.query[name]}`);
  lines.push(`columns: ${table.columns.join(', ')}`);

  return lines.join('\n');
}
