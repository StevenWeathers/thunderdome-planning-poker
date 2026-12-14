import { user } from '../../stores';

/** a work item opened before, to go back to */
export interface RecentItem {
  projectId: string;
  id: string;
  itemKey: string;
  title: string;
}

const prefix = 'recentItems:';
const limit = 5;

export function recentItems(userId: string): RecentItem[] {
  try {
    const found = JSON.parse(localStorage.getItem(prefix + userId) ?? '[]');

    return Array.isArray(found) ? found : [];
  } catch {
    return [];
  }
}

export function rememberItem(userId: string, { projectId, id, itemKey, title }: RecentItem) {
  const others = recentItems(userId).filter(item => item.id !== id);
  try {
    localStorage.setItem(
      prefix + userId,
      JSON.stringify([{ projectId, id, itemKey, title }, ...others].slice(0, limit)),
    );
  } catch {
    // only a convenience
  }
}

// titles are not left behind for whoever uses the browser after signing out
let signedIn = '';
user.subscribe(current => {
  const id = current?.id ?? '';
  if (signedIn && id !== signedIn) {
    try {
      localStorage.removeItem(prefix + signedIn);
    } catch {
      // nothing was stored either
    }
  }
  signedIn = id;
});
