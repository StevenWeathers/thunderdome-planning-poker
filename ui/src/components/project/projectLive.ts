import Sockette from '../../lib/sockette';
import { getWebsocketAddress } from '../../websocketUtil';
import { liveProjectId, remoteItemsChanged } from '../workitem/itemModal';

/** what changed in a project, as the server tells it */
export type ProjectChange = {
  /** the part of the project: items, sprints, releases and so on */
  section: string;
  itemId?: string;
};

// changes made together arrive together, and are read once
const settleMs = 250;

/**
 * Listens for changes other people make to the project, and calls onChange once for each burst of them. Your own
 * changes are left out, as the page that made them already shows them. Returns a function that stops listening.
 */
export function watchProject(
  projectId: string,
  userId: string,
  onChange: (change: ProjectChange) => void = remoteItemsChanged,
): () => void {
  let timer: ReturnType<typeof setTimeout> | undefined;
  let pending: ProjectChange | null = null;
  let opened = false;

  function settle(change: ProjectChange) {
    if (!pending) {
      pending = change;
    } else if (pending.section !== change.section || pending.itemId !== change.itemId) {
      // more than one item changed, or more than one thing, is no longer about any one of them
      pending = { section: pending.section === change.section ? change.section : 'items' };
    }
    clearTimeout(timer);
    timer = setTimeout(() => {
      const change = pending;
      pending = null;
      if (change) {
        onChange(change);
      }
    }, settleMs);
  }

  liveProjectId.set(projectId);
  const ws = new Sockette(`${getWebsocketAddress()}/api/projects/${projectId}/live`, {
    timeout: 2e3,
    maxAttempts: 15,
    onopen: () => {
      // what changed while the connection was down is unknown
      if (opened) {
        settle({ section: 'items' });
      }
      opened = true;
    },
    onmessage: (event: MessageEvent) => {
      let message: { type?: string; value?: string; userId?: string };
      try {
        message = JSON.parse(event.data);
      } catch {
        return;
      }
      if (message.type !== 'changed' || message.userId === userId) {
        return;
      }

      try {
        settle(JSON.parse(message.value ?? '{}'));
      } catch {
        settle({ section: 'items' });
      }
    },
    onclose: (event: CloseEvent) => {
      // not allowed to look, or not signed in: there is nothing to keep trying for
      if (event.code === 4005 || event.code === 4001) {
        ws.close();
      }
    },
  });

  return () => {
    liveProjectId.update(id => (id === projectId ? '' : id));
    clearTimeout(timer);
    ws.close();
  };
}
