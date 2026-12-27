/** what a key does on the game page, decided apart from the page so it can be tested */
export type PokerShortcut =
  | { type: 'focusCards' }
  | { type: 'retract' }
  | { type: 'reveal' }
  | { type: 'restart' }
  | { type: 'finalPoints' }
  | { type: 'skip' }
  | { type: 'addStory' }
  | { type: 'nextStory' }
  | { type: 'previousStory' }
  | { type: 'help' };

export interface PokerShortcutContext {
  isFacilitator: boolean;
  isAsync: boolean;
  /** an Affinity Estimation game, whose vote on a card is only revealed by key */
  isAffinity?: boolean;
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

  switch (key) {
    case 'c':
      return context.canVote ? { type: 'focusCards' } : null;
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
  if (context.isAffinity && key !== 'r') {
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
