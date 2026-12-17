import type { WikiContent } from '../../types/wiki';

// what is typed in a wiki page and not yet saved, kept in the browser so that closing it, a crash or an ended session
// doesn't lose it. Nothing of it is sent to the server until it is saved.

const PREFIX = 'wiki-draft:';

export type WikiDraft = {
  title: string;
  content: WikiContent;
  /** the version of the page it was written over, 0 for a new page */
  version: number;
  parentId: string | null;
  savedAt: number;
};

/**
 * Where a draft is kept. Each person has their own, as browsers are shared. The owner is the API of whose wiki it is,
 * and a new page has no ID, so that a wiki keeps one new page's draft.
 */
export const draftKey = (userId: string, owner: string, pageId: string | null) =>
  `${PREFIX}${userId}:${owner}:${pageId ?? 'new'}`;

export function readDraft(key: string): WikiDraft | null {
  try {
    const draft = JSON.parse(localStorage.getItem(key) ?? 'null');

    return typeof draft?.title === 'string' && typeof draft?.content?.format === 'string' ? draft : null;
  } catch {
    return null;
  }
}

export function writeDraft(key: string, draft: WikiDraft) {
  try {
    localStorage.setItem(key, JSON.stringify(draft));
  } catch {
    // storage that is full or turned off only means there is no draft
  }
}

export function removeDraft(key: string) {
  try {
    localStorage.removeItem(key);
  } catch {
    // as above
  }
}

/** for logging out, so that what was being written doesn't stay behind in the browser */
export function clearDrafts() {
  try {
    Object.keys(localStorage)
      .filter(key => key.startsWith(PREFIX))
      .forEach(key => localStorage.removeItem(key));
  } catch {
    // as above
  }
}

/** whether what is typed differs from the page it was written over */
export const differs = (
  typed: { title: string; content: WikiContent },
  saved: { title: string; content: WikiContent },
) =>
  typed.title !== saved.title ||
  typed.content.format !== saved.content.format ||
  typed.content.bodyHtml !== saved.content.bodyHtml ||
  typed.content.markdown !== saved.content.markdown;

/**
 * Keeps a draft a pause after it was typed. A pending one can be kept at once, as when leaving, and one typed back to
 * what was saved is removed.
 */
export function createDraftKeeper(onChange: () => void, delay = 500) {
  let pending: (() => void) | null = null;
  let timer: ReturnType<typeof setTimeout> | undefined;

  const flush = () => {
    pending?.();
    pending = null;
  };

  return {
    /** keep the draft after the pause, replacing one waiting */
    schedule(key: string, draft: WikiDraft) {
      pending = () => {
        writeDraft(key, draft);
        onChange();
      };
      clearTimeout(timer);
      timer = setTimeout(flush, delay);
    },
    /** keep what waits now */
    flush() {
      clearTimeout(timer);
      flush();
    },
    /** stop the pause, leaving the draft to be kept by flush */
    pause() {
      clearTimeout(timer);
    },
    /** remove the draft, and what waits to become it */
    forget(key: string) {
      clearTimeout(timer);
      pending = null;
      removeDraft(key);
      onChange();
    },
  };
}
