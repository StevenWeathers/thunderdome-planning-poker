import { ClaimStore, createClaimSender } from '../../claims.svelte';

/** someone who is dragging a work item, which no one else can move until they drop it */
export type ItemHolder = { userId: string; name: string };

/**
 * Who is dragging each work item of the project looked at, by item ID. Only what has been seen since it was opened.
 * There is one for the whole page, as the lists and boards showing an item each read it.
 */
export const itemDrags = new ClaimStore<ItemHolder>();

/** the project told that someone is dragging the item, again every few seconds while they do, or that they let go */
export function setItemDrag(userId: string, name: string, itemId: string, dragging: boolean) {
  if (dragging) {
    itemDrags.set(itemId, { userId, name });
  } else {
    itemDrags.release(itemId, userId);
  }
}

let sender: ((type: string, value: string) => void) | null = null;

/** sets how events reach the project's socket, null once it is closed */
export function setDragSender(send: ((type: string, value: string) => void) | null) {
  sender = send;
}

// the person's own drag, of which there is one at a time. Every list and column the item passes over reports on it, so
// it can't be kept by any one of them or the ones that never see the drop would keep the item held.
const presence = createClaimSender((itemId, dragging) => {
  try {
    sender?.('dragging_item', JSON.stringify({ itemId, dragging }));
  } catch {
    // not connected, the hold lapses on its own
  }
});

export function startItemDrag(itemId: string) {
  presence.start(itemId);
}

export function endItemDrag() {
  presence.end();
}
