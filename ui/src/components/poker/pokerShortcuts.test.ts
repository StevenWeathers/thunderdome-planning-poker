import { describe, expect, it } from 'vitest';
import { cardIndexForKey, keyForCardIndex, resolveShortcut, type PokerShortcutContext } from './pokerShortcuts';

const context = (overrides: Partial<PokerShortcutContext> = {}): PokerShortcutContext => ({
  isFacilitator: true,
  isAsync: false,
  gameOver: false,
  canVote: true,
  hasActiveStory: true,
  votingLocked: false,
  ...overrides,
});

describe('pokerShortcuts', () => {
  it('maps number keys to card positions and back', () => {
    expect(cardIndexForKey('1')).toBe(0);
    expect(cardIndexForKey('9')).toBe(8);
    expect(cardIndexForKey('0')).toBe(9);
    expect(cardIndexForKey('a')).toBe(-1);
    expect(keyForCardIndex(0)).toBe('1');
    expect(keyForCardIndex(9)).toBe('0');
    expect(keyForCardIndex(10)).toBe('');
  });

  it.each([
    ['3', context(), { type: 'vote', index: 2 }],
    ['3', context({ canVote: false }), null],
    ['Backspace', context(), { type: 'retract' }],
    ['Escape', context({ canVote: false }), null],
    ['r', context(), { type: 'reveal' }],
    ['r', context({ votingLocked: true }), null],
    ['r', context({ isFacilitator: false }), null],
    ['v', context({ votingLocked: true }), { type: 'restart' }],
    ['v', context(), null],
    ['f', context({ votingLocked: true }), { type: 'finalPoints' }],
    ['s', context(), { type: 'skip' }],
    ['s', context({ hasActiveStory: false }), null],
    ['s', context({ isAsync: true }), null],
    ['n', context(), { type: 'addStory' }],
    ['n', context({ isFacilitator: false }), null],
    [']', context({ isAsync: true }), { type: 'nextStory' }],
    ['[', context({ isAsync: true }), { type: 'previousStory' }],
    [']', context(), null],
    ['?', context({ isFacilitator: false }), { type: 'help' }],
    ['k', context(), null],
    ['r', context({ gameOver: true }), null],
    ['?', context({ gameOver: true }), { type: 'help' }],
  ])('%s with %j does %j', (key, ctx, expected) => {
    expect(resolveShortcut(key, ctx)).toEqual(expected);
  });
});
