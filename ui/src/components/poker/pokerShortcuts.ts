/** what a key does on the game page, decided apart from the page so it can be tested */
export type PokerShortcut =
  | { type: 'vote'; index: number }
  | { type: 'retract' }
  | { type: 'reveal' }
  | { type: 'restart' }
  | { type: 'finalPoints' }
  | { type: 'skip' }
  | { type: 'addStory' }
  | { type: 'nextStory' }
  | { type: 'previousStory' }
  | { type: 'help' };

/** 1-9 pick the first nine cards, 0 the tenth */
export function cardIndexForKey(key: string): number {
  if (!/^[0-9]$/.test(key)) {
    return -1;
  }

  return key === '0' ? 9 : Number(key) - 1;
}

/** the key that picks the card at a position, for the hint on it */
export function keyForCardIndex(index: number): string {
  if (index < 0 || index > 9) {
    return '';
  }

  return index === 9 ? '0' : String(index + 1);
}

export interface PokerShortcutContext {
  isFacilitator: boolean;
  isAsync: boolean;
  gameOver: boolean;
  /** can cast votes: not a spectator or viewer */
  canVote: boolean;
  hasActiveStory: boolean;
  votingLocked: boolean;
}

export function resolveShortcut(key: string, context: PokerShortcutContext): PokerShortcut | null {
  if (key === '?') {
    return { type: 'help' };
  }
  if (context.gameOver) {
    return null;
  }

  const index = cardIndexForKey(key);
  if (index >= 0) {
    return context.canVote ? { type: 'vote', index } : null;
  }

  switch (key) {
    case 'Backspace':
    case 'Escape':
      return context.canVote ? { type: 'retract' } : null;
    case ']':
      return context.isAsync ? { type: 'nextStory' } : null;
    case '[':
      return context.isAsync ? { type: 'previousStory' } : null;
    case 'n':
      return context.isFacilitator ? { type: 'addStory' } : null;
  }

  // a live game's facilitator runs the round, an async one has its own controls
  if (!context.isFacilitator || context.isAsync || !context.hasActiveStory) {
    return null;
  }
  switch (key) {
    case 'r':
      return context.votingLocked ? null : { type: 'reveal' };
    case 'v':
      return context.votingLocked ? { type: 'restart' } : null;
    case 'f':
      return context.votingLocked ? { type: 'finalPoints' } : null;
    case 's':
      return { type: 'skip' };
  }

  return null;
}
