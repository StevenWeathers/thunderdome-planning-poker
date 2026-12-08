import { CLAIM_HEARTBEAT_MS } from '../retro/claims';

/**
 * Tells the others on the board which story this person is dragging, and holds it so no one else moves it under them.
 * The server forgets the hold when it goes quiet, so it is renewed while the drag lasts and let go of when it ends.
 * Nothing is saved, the move is saved when the story is dropped.
 */
export function createDragPresence(send: (event: string, data: string) => void) {
  let current: string | null = null;
  let heartbeat: ReturnType<typeof setInterval> | undefined;

  const tell = (storyId: string, dragging: boolean) => send('dragging_story', JSON.stringify({ storyId, dragging }));

  return {
    /** the story is being dragged, which dnd reports on every move so it is only told the first time */
    start(storyId: string) {
      if (current === storyId) {
        return;
      }
      this.end();
      current = storyId;
      tell(storyId, true);
      heartbeat = setInterval(() => tell(storyId, true), CLAIM_HEARTBEAT_MS);
    },
    /** the story was dropped or the drag was cancelled */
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
