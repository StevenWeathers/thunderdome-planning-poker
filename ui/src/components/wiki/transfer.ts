import type { WikiPageSummary, WikiTarget } from '../../types/wiki';

/** how wide the audience of a kind of owner is, a project's being the narrowest */
const levels: Record<WikiTarget['kind'], number> = { project: 0, team: 1, department: 2, organization: 3 };

export const targetLevel = (kind: WikiTarget['kind']) => levels[kind];

/** the kind of owner whose API a wiki is read through */
export function ownerKind(apiPrefix: string): WikiTarget['kind'] {
  if (/\/teams\/[^/]+$/.test(apiPrefix)) {
    return 'team';
  }
  if (apiPrefix.includes('/projects/')) {
    return 'project';
  }
  if (/\/departments\/[^/]+$/.test(apiPrefix)) {
    return 'department';
  }

  return 'organization';
}

/** whether more people can read a wiki of the target's kind than one of the kind the page is in */
export const widensAudience = (fromApiPrefix: string, target: WikiTarget) =>
  targetLevel(target.kind) > targetLevel(ownerKind(fromApiPrefix));

/** the pages in reading order, each with how far down the tree it is */
export function flattenPages(pages: WikiPageSummary[]): { id: string; title: string; depth: number }[] {
  const found: { id: string; title: string; depth: number }[] = [];
  const walk = (parentId: string | null, depth: number) => {
    for (const page of pages.filter(other => other.parentId === parentId)) {
      found.push({ id: page.id, title: page.title, depth });
      walk(page.id, depth + 1);
    }
  };
  walk(null, 0);

  return found;
}
