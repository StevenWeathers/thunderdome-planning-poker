import { CLAIM_HEARTBEAT_MS } from '../retro/claims';

/**
 * Tells the others which thing this person is dragging, and holds it so no one else moves it under them.
 * The server forgets the hold when it goes quiet, so it is renewed while the drag lasts and let go of when it ends.
 * Nothing is saved, the move is saved when the thing is dropped. Storyboards drag stories, projects drag work items.
 */
export function createDragPresence(
  send: (event: string, data: string) => void,
  event = 'dragging_story',
  idKey = 'storyId',
) {
  let current: string | null = null;
  let heartbeat: ReturnType<typeof setInterval> | undefined;

  const tell = (id: string, dragging: boolean) => send(event, JSON.stringify({ [idKey]: id, dragging }));

  return {
    /** the thing is being dragged, which dnd reports on every move so it is only told the first time */
    start(id: string) {
      if (current === id) {
        return;
      }
      this.end();
      current = id;
      tell(id, true);
      heartbeat = setInterval(() => tell(id, true), CLAIM_HEARTBEAT_MS);
    },
    /** it was dropped or the drag was cancelled */
    end() {
      if (current === null) {
        return;
      }
      clearInterval(heartbeat);
      tell(current, false);
      current = null;
    },
  };
}
