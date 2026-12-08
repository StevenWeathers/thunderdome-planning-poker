import Sockette from '../../lib/sockette';
import { getWebsocketAddress } from '../../websocketUtil';
import { liveProjectId, remoteItemsChanged } from '../workitem/itemModal';
import { clearItemDrags, dropUserDrags, endItemDrag, setDragSender, setItemDrag } from '../workitem/itemDrags';

/** what changed in a project, as the server tells it */
export type ProjectChange = {
  /** the part of the project: items, sprints, releases and so on */
  section: string;
  itemId?: string;
};

// changes made together arrive together, and are read once
const settleMs = 250;

/**
 * Listens for changes made to the project, and calls onChange once for each burst of them. Your own are included, as
 * the server can't tell your tabs apart and another tab of yours needs them. Returns a function that stops listening.
 * Pages that follow several projects, or aren't the project's own, pass track false so that they don't claim to be the
 * project's page.
 */
export function watchProject(
  projectId: string,
  onChange: (change: ProjectChange) => void = remoteItemsChanged,
  track = true,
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

  if (track) {
    liveProjectId.set(projectId);
  }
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
      if (track && message.type === 'item_dragging') {
        try {
          const drag = JSON.parse(message.value ?? '{}');
          setItemDrag(message.userId ?? '', drag.name ?? '', drag.itemId, drag.dragging === true);
        } catch {
          // a drag that can't be read isn't shown
        }
        return;
      }
      if (track && message.type === 'user_left') {
        dropUserDrags(message.userId ?? '');
        return;
      }
      if (message.type !== 'changed') {
        return;
      }

      try {
        settle(JSON.parse(message.value ?? '{}'));
      } catch {
        settle({ section: 'items' });
      }
    },
    onclose: (event: CloseEvent) => {
      // who was dragging what is unknown until it is connected again
      if (track) {
        clearItemDrags();
      }
      // not allowed to look, or not signed in: there is nothing to keep trying for
      if (event.code === 4005 || event.code === 4001) {
        ws.close();
      }
    },
  });

  if (track) {
    setDragSender((type, value) => ws.json({ type, value }));
  }

  return () => {
    if (track) {
      endItemDrag();
      setDragSender(null);
      clearItemDrags();
      liveProjectId.update(id => (id === projectId ? '' : id));
    }
    clearTimeout(timer);
    ws.close();
  };
}
