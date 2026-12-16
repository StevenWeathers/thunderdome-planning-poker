import type { WikiPageSummary } from '../../types/wiki';

export type PageOption = { id: string; title: string; depth: number };

/** the pages in reading order, each with how far down the tree it is, for choosing one */
export function pageOptions(pages: WikiPageSummary[] | null | undefined): PageOption[] {
  const all = pages ?? [];
  const found: PageOption[] = [];
  const seen = new Set<string>();
  const walk = (parentId: string | null, depth: number) => {
    for (const page of all.filter(next => (next.parentId ?? null) === parentId)) {
      if (seen.has(page.id)) {
        continue;
      }
      seen.add(page.id);
      found.push({ id: page.id, title: page.title, depth });
      walk(page.id, depth + 1);
    }
  };
  walk(null, 0);

  return found;
}

/** the title of an option, set in from its parents with dashes for a select */
export const pageOptionLabel = (option: PageOption) => `${'– '.repeat(option.depth)}${option.title}`;
