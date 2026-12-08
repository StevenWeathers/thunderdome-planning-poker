import { writable } from 'svelte/store';

import { CLAIM_TTL_MS } from '../retro/claims';
import { createDragPresence } from '../storyboard/dragPresence';

/** someone who is dragging a work item, which no one else can move until they drop it */
export type ItemHolder = { userId: string; name: string };

/** who is dragging each work item of the project looked at, by item ID. Only what has been seen since it was opened. */
export const itemDrags = writable<Record<string, ItemHolder>>({});

const timers = new Map<string, ReturnType<typeof setTimeout>>();

function forget(itemId: string) {
  clearTimeout(timers.get(itemId));
  timers.delete(itemId);
  itemDrags.update(drags => {
    const { [itemId]: _gone, ...rest } = drags;

    return rest;
  });
}

/**
 * A drag is only kept while it is renewed, as the server does, so a closed tab can't leave an item marked. It is said
 * again every few seconds for as long as the person holds the item.
 */
export function setItemDrag(userId: string, name: string, itemId: string, dragging: boolean) {
  if (!dragging) {
    // only the one holding it lets go of it
    itemDrags.update(drags => {
      if (drags[itemId]?.userId === userId) {
        clearTimeout(timers.get(itemId));
        timers.delete(itemId);
        const { [itemId]: _gone, ...rest } = drags;

        return rest;
      }

      return drags;
    });
    return;
  }

  clearTimeout(timers.get(itemId));
  timers.set(
    itemId,
    setTimeout(() => forget(itemId), CLAIM_TTL_MS),
  );
  itemDrags.update(drags => ({ ...drags, [itemId]: { userId, name } }));
}

/** someone left, so they are no longer dragging anything */
export function dropUserDrags(userId: string) {
  itemDrags.update(drags => {
    const rest: Record<string, ItemHolder> = {};
    for (const [itemId, holder] of Object.entries(drags)) {
      if (holder.userId === userId) {
        clearTimeout(timers.get(itemId));
        timers.delete(itemId);
      } else {
        rest[itemId] = holder;
      }
    }

    return rest;
  });
}

/** forgets every drag, for when the project is left or the connection is lost and what happened meanwhile is unknown */
export function clearItemDrags() {
  timers.forEach(timer => clearTimeout(timer));
  timers.clear();
  itemDrags.set({});
}

/** who is dragging the item, besides the person themselves */
export function otherHolder(drags: Record<string, ItemHolder>, itemId: string, selfId: string): ItemHolder | undefined {
  const holder = drags[itemId];

  return holder && holder.userId !== selfId ? holder : undefined;
}

let sender: ((type: string, value: string) => void) | null = null;

/** sets how events reach the project's socket, null once it is closed */
export function setDragSender(send: ((type: string, value: string) => void) | null) {
  sender = send;
}

// the person's own drag, of which there is one at a time. Every list and column the item passes over reports on it, so
// it can't be kept by any one of them or the ones that never see the drop would keep the item held.
const presence = createDragPresence(
  (type, value) => {
    try {
      sender?.(type, value);
    } catch {
      // not connected, the hold lapses on its own
    }
  },
  'dragging_item',
  'itemId',
);

export function startItemDrag(itemId: string) {
  presence.start(itemId);
}

export function endItemDrag() {
  presence.end();
}
