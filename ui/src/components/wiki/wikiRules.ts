import type { TranslationFunctions } from '../../i18n/i18n-types';
import type { WikiPageSummary } from '../../types/wiki';

/** the addresses under a wiki that open a report and not a page */
const REPORT_IDS = ['trash', 'changes', 'verification', 'questions', 'decisions', 'runbooks', 'links'];

export const isReportId = (id: string | undefined) => !!id && REPORT_IDS.includes(id);

/**
 * The nearest page above a page that restricts it and wouldn't be above it under the new parent, when there is one.
 * Moving there would take the restriction off the page.
 */
export function restrictionLeft(
  pages: WikiPageSummary[],
  id: string | undefined,
  parentId: string | null,
): WikiPageSummary | undefined {
  const byId = new Map(pages.map(other => [other.id, other]));
  // the pages above one, nearest first, each once even should the data loop
  const above = (from: string | null | undefined) => {
    const found: WikiPageSummary[] = [];
    for (
      let at = from ? byId.get(from) : undefined;
      at && !found.includes(at);
      at = at.parentId ? byId.get(at.parentId) : undefined
    ) {
      found.push(at);
    }

    return found;
  };
  const kept = above(parentId);

  return above(id ? byId.get(id)?.parentId : null).find(other => other.restrictedHere && !kept.includes(other));
}

/** last among the pages at a place, which the page moved isn't one of */
export const lastPosition = (pages: WikiPageSummary[], parentId: string | null, id: string | undefined) =>
  pages.filter(other => other.parentId === parentId && other.id !== id).length;

type Message = keyof TranslationFunctions;

/** what to tell of a refused move, by the code the server gave */
export const moveFailure = (code: string): Message =>
  code === 'WIKI_PARENT_INVALID'
    ? 'wikiMoveInvalid'
    : code === 'WIKI_SHARED_ADMIN_ONLY'
      ? 'wikiSharedAdminOnly'
      : 'wikiMoveError';

/** what to tell of a refused copy, a full wiki being the server's conflict */
export const cloneFailure = (code: string, status: number | undefined): Message =>
  code === 'WIKI_SHARED_ADMIN_ONLY' ? 'wikiSharedAdminOnly' : status === 409 ? 'wikiCloneFull' : 'wikiCloneError';

/** what to tell of a refused transfer to another wiki */
export function transferFailure(code: string): Message {
  switch (code) {
    case 'WIKI_FULL':
      return 'wikiTransferFull';
    case 'IMAGE_QUOTA_REACHED':
      return 'wikiTransferImages';
    case 'ATTACHMENT_QUOTA_REACHED':
    case 'ATTACHMENTS_UNAVAILABLE':
      return 'wikiTransferFiles';
    case 'WIKI_PAGE_CHANGED':
      return 'wikiTransferChanged';
    case 'WIKI_TRANSFER_INVALID':
    case 'PROJECT_ARCHIVED':
      return 'wikiTransferUnavailable';
    default:
      return 'wikiTransferError';
  }
}

/** the favorites with a page marked or unmarked */
export const favoritesAfter = (favorites: string[], id: string, mark: boolean) =>
  mark ? [...favorites, id] : favorites.filter(other => other !== id);

/** the pages watched, each with whether those below it are too, after a page is watched or not */
export function watchesAfter(
  watches: Record<string, boolean>,
  id: string,
  watching: boolean,
  includeChildren: boolean,
): Record<string, boolean> {
  const next = { ...watches };
  if (watching) {
    next[id] = includeChildren;
  } else {
    delete next[id];
  }

  return next;
}
