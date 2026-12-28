import { getContext, setContext } from 'svelte';
import { writable, type Readable } from 'svelte/store';

import { AppConfig } from '../../config';
import type { ApiClient } from '../../types/apiclient';
import type { NotificationService } from '../../types/notifications';
import type { IssueLink } from '../../types/integration';
import type { SessionWorkItem } from '../../types/workitem';

export interface IssueLinksContext {
  /** the session's API path */
  path: string;
  links: Readable<IssueLink[]>;
  /** reads the session's issues, which only happens once something shows them */
  load: () => void;
  /** reads them again if they have been read */
  refresh: () => void;
  /** the work items made from the session's records, as the person may see them */
  workItems: Readable<SessionWorkItem[]>;
  /** reads the session's work items, which is only done where Projects are */
  loadWorkItems: () => void;
  /** reads them again if they have been read */
  refreshWorkItems: () => void;
  xfetch: ApiClient;
  /** read when used, as the app's notifications may not be there yet when the page starts */
  notifications: () => NotificationService;
}

const key = Symbol('issueLinks');

/** lets everything below show and make the issues and work items of a retro or storyboard */
export function provideIssueLinks(
  path: () => string,
  xfetch: ApiClient,
  notifications: () => NotificationService,
): IssueLinksContext {
  const links = writable<IssueLink[]>([]);
  const workItems = writable<SessionWorkItem[]>([]);
  let wanted = false;
  let workItemsWanted = false;

  const load = () => {
    wanted = true;
    xfetch(`${path()}/issue-links`)
      .then(res => res.json())
      .then(result => links.set(result.data ?? []))
      // the session is still usable without them
      .catch(() => {});
  };

  const loadWorkItems = () => {
    if (!AppConfig.FeatureProject) {
      return;
    }
    workItemsWanted = true;
    xfetch(`${path()}/work-items`)
      .then(res => res.json())
      .then(result => workItems.set(result.data ?? []))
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
    workItems,
    loadWorkItems,
    refreshWorkItems: () => {
      if (workItemsWanted) {
        loadWorkItems();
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
