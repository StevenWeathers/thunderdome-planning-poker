let pending: string | null = null;

/** asks for the focus to go back to a story once it has moved, which the move itself takes away */
export function requestStoryFocus(storyId: string) {
  pending = storyId;
  // a move that changed nothing never renders, and the focus must not be taken later by something else
  setTimeout(() => {
    if (pending === storyId) {
      pending = null;
    }
  }, 2000);
}

/** whether the story is the one asked for, which asks no more */
export function takeStoryFocus(storyId: string): boolean {
  if (pending === storyId) {
    pending = null;
    return true;
  }

  return false;
}

/** the ways to move a story without dragging it: a step in a direction, or a choice of place in a dialog */
export type StoryMove = 'up' | 'down' | 'left' | 'right' | 'dialog';
