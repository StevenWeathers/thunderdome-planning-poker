import { describe, expect, it } from 'vitest';
import { resolveShortcut, type PokerShortcutContext } from './pokerShortcuts';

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
  it.each([
    ['c', context(), { type: 'focusCards' }],
    ['c', context({ canVote: false }), null],
    ['c', context({ gameOver: true }), null],
    ['3', context(), null],
    ['0', context(), null],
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

it('only reveals a vote by key in an affinity game', () => {
  const voting = { isAffinity: true, isFacilitator: true, hasActiveStory: true };

  expect(resolveShortcut('r', context({ ...voting, votingLocked: false }))).toEqual({ type: 'reveal' });
  for (const key of ['v', 'f', 's']) {
    expect(resolveShortcut(key, context({ ...voting, votingLocked: true }))).toBeNull();
  }
});
