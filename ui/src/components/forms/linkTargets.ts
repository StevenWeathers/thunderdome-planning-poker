import { appRoutes } from '../../config';
import type { ApiClient } from '../../types/apiclient';

/** something besides a wiki page that a link can be made to */
export type LinkTarget = {
  kind: 'item' | 'retro' | 'storyboard' | 'game';
  id: string;
  title: string;
  projectId?: string;
  /** a work item's key */
  key?: string;
};

/** looks for what the person can link to, of one kind or every kind */
export type LinkFinder = (search: string, kind?: LinkTarget['kind']) => Promise<LinkTarget[]>;

/** where a person opens the target, which is the address its link has */
export function linkTargetPath(target: LinkTarget): string {
  switch (target.kind) {
    case 'item':
      return `${appRoutes.projects}/${target.projectId}/items/${target.id}`;
    case 'retro':
      return `${appRoutes.retro}/${target.id}`;
    case 'storyboard':
      return `${appRoutes.storyboard}/${target.id}`;
    default:
      return `${appRoutes.game}/${target.id}`;
  }
}

/** what a link to the target is called when it is written */
export function linkTargetText(target: LinkTarget): string {
  return target.key ? `${target.key} ${target.title}` : target.title;
}

/** a finder that asks the server, which only gives what the person can open */
export function linkFinder(xfetch: ApiClient): LinkFinder {
  return async (search, kind) => {
    const query = new URLSearchParams({ q: search });
    if (kind) {
      query.set('kind', kind);
    }
    const result = await xfetch(`/api/link-targets?${query}`).then(res => res.json());

    return result.data ?? [];
  };
}
