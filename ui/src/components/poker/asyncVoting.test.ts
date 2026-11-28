import { describe, it, expect } from 'vitest';

import { needsDiscussion, parseDeadline, syncOwnVotes, voteResults, voterProgress } from './asyncVoting';

const story = (id: string, votes: Record<string, string> = {}) =>
  ({ id, votes: Object.entries(votes).map(([warriorId, vote]) => ({ warriorId, vote })) }) as any;

describe('syncOwnVotes', () => {
  it('keeps a known value when a live update hides it', () => {
    expect(syncOwnVotes([story('a', { me: '' })], 'me', { a: '3' })).toEqual({ a: '3' });
  });

  it('takes the value sent by the server', () => {
    expect(syncOwnVotes([story('a', { me: '5' })], 'me', { a: '3' })).toEqual({ a: '5' });
  });

  it('prefers a pending value once the server has the vote', () => {
    expect(syncOwnVotes([story('a', { me: '' })], 'me', { a: '3' }, { a: '8' })).toEqual({ a: '8' });
  });

  it('does not show a pending value the server has no vote for', () => {
    expect(syncOwnVotes([story('a')], 'me', {}, { a: '8' })).toEqual({});
  });

  it('drops a vote that was retracted or cleared', () => {
    expect(syncOwnVotes([story('a', { other: '' })], 'me', { a: '3' })).toEqual({});
  });
});

describe('voterProgress', () => {
  it('counts everyone who joined and is not spectating or gone', () => {
    const users = [
      { id: 'online', name: 'online', active: true },
      { id: 'offline', name: 'offline', active: false },
      { id: 'spectator', name: 'spectator', spectator: true },
      { id: 'gone', name: 'gone', abandoned: true },
    ] as any;

    expect(voterProgress([story('a', { offline: '' }), story('b')], users)).toEqual([
      { id: 'online', name: 'online', voted: 0 },
      { id: 'offline', name: 'offline', voted: 1 },
    ]);
  });
});

describe('review results', () => {
  it('orders values like the point values of the game', () => {
    const results = voteResults(story('a', { x: '13', y: '2', z: '13' }), ['1', '2', '13', '?']);

    expect(results).toEqual([
      { value: '2', voterIds: ['y'] },
      { value: '13', voterIds: ['x', 'z'] },
    ]);
  });

  it.each([
    ['no votes', {}, true],
    ['different values', { x: '1', y: '2' }, true],
    ['someone unsure', { x: '?', y: '?' }, true],
    ['agreement', { x: '2', y: '2' }, false],
  ])('knows whether %s needs discussion', (_, votes, expected) => {
    expect(needsDiscussion(story('a', votes))).toBe(expected);
  });
});

describe('parseDeadline', () => {
  it('has no deadline when empty', () => {
    expect(parseDeadline('')).toBeNull();
  });

  it('rejects a time that has passed', () => {
    expect(parseDeadline('2000-01-01T10:00')).toBeUndefined();
  });

  it('converts a future local time to a timestamp', () => {
    expect(parseDeadline('2999-01-01T10:00')).toBe(new Date('2999-01-01T10:00').toISOString());
  });
});
