import { describe, expect, it } from 'vitest';
import { roundHistory } from './rounds';
import type { PokerUser } from '../../types/poker';

const points = ['1', '3', '5', '8', '13', '?'];
const users = [
  { id: 'a', spectator: false },
  { id: 'b', spectator: false },
  { id: 'watcher', spectator: true },
] as PokerUser[];
const vote = (warriorId: string, v: string) => ({ warriorId, vote: v });
const round = (n: number, votes: ReturnType<typeof vote>[]) => ({
  round: n,
  votes,
  voteStartTime: new Date(),
  voteEndTime: new Date(),
});

describe('roundHistory', () => {
  it('is empty when voting was never restarted', () => {
    expect(roundHistory({ votes: [vote('a', '3')], previousRounds: [] }, users, points)).toEqual([]);
    expect(roundHistory({ votes: [vote('a', '3')] }, users, points)).toEqual([]);
  });

  it('lists earlier rounds then the current one, sorted by point value', () => {
    const story = {
      votes: [vote('a', '5'), vote('b', '5')],
      previousRounds: [round(1, [vote('a', '13'), vote('b', '3')])],
    };

    expect(roundHistory(story, users, points)).toEqual([
      { round: 1, values: ['3', '13'] },
      { round: 2, values: ['5', '5'] },
    ]);
  });

  it('leaves out spectator votes and, on request, the current round', () => {
    const story = {
      votes: [vote('a', '8')],
      previousRounds: [round(1, [vote('a', '3'), vote('watcher', '13')])],
    };

    expect(roundHistory(story, users, points, false)).toEqual([{ round: 1, values: ['3'] }]);
  });
});
