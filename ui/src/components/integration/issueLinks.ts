import { getContext, setContext } from 'svelte';
import { writable, type Readable } from 'svelte/store';

import type { ApiClient } from '../../types/apiclient';
import type { NotificationService } from '../../types/notifications';
import type { IssueLink } from '../../types/integration';

export interface IssueLinksContext {
  /** the session's API path */
  path: string;
  links: Readable<IssueLink[]>;
  /** reads the session's issues, which only happens once something shows them */
  load: () => void;
  /** reads them again if they have been read */
  refresh: () => void;
  xfetch: ApiClient;
  notifications: NotificationService;
}

const key = Symbol('issueLinks');

/** lets everything below show and make the issues of a retro or storyboard */
export function provideIssueLinks(
  path: () => string,
  xfetch: ApiClient,
  notifications: NotificationService,
): IssueLinksContext {
  const links = writable<IssueLink[]>([]);
  let wanted = false;

  const load = () => {
    wanted = true;
    xfetch(`${path()}/issue-links`)
      .then(res => res.json())
      .then(result => links.set(result.data ?? []))
      // the session is still usable without them
      .catch(() => {});
  };

  const context: IssueLinksContext = {
    get path() {
      return path();
    },
    links,
    load,
    refresh: () => {
      if (wanted) {
        load();
      }
    },
    xfetch,
    notifications,
  };
  setContext(key, context);

  return context;
}

/** the session's issues, undefined where there is no session that can have them */
export function useIssueLinks(): IssueLinksContext | undefined {
  return getContext<IssueLinksContext | undefined>(key);
}
