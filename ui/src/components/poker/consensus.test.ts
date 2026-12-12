import { describe, expect, it } from 'vitest';
import { countedVotes, findOutliers, getConsensus, parsePoints, sumPoints } from './consensus';

const points = ['1', '2', '3', '5', '8', '?', '☕️'];
const vote = (warriorId: string, v: string) => ({ warriorId, vote: v });

describe('getConsensus', () => {
  it('returns the most voted value', () => {
    const c = getConsensus([vote('a', '3'), vote('b', '3'), vote('c', '5')], points, []);
    expect(c).toEqual({ value: '3', count: 2, total: 3, percentage: 67 });
  });

  it('prefers the higher point value on a tie', () => {
    const c = getConsensus([vote('a', '2'), vote('b', '8')], points, []);
    expect(c.value).toBe('8');
    expect(c.percentage).toBe(50);
  });

  it('ranks "?" and the coffee card below every estimate on a tie', () => {
    expect(getConsensus([vote('a', '?'), vote('b', '1')], points, []).value).toBe('1');
    expect(getConsensus([vote('a', '☕️'), vote('b', '?')], points, []).value).toBe('?');
  });

  it('excludes spectator votes from value, count and total', () => {
    const users = [{ id: 'c', spectator: true }, { id: 'a' }, { id: 'b' }];
    const c = getConsensus([vote('a', '2'), vote('b', '3'), vote('c', '3'), vote('x', '3')], points, users);
    // x is no longer in the game and still counts, c is a spectator
    expect(c.total).toBe(3);
    expect(c.value).toBe('3');
    expect(c.count).toBe(2);
  });

  it('lets a spectator vote change the result only when counted', () => {
    const votes = [vote('a', '2'), vote('s', '8'), vote('s2', '8')];
    const users = [{ id: 'a' }, { id: 's', spectator: true }, { id: 's2', spectator: true }];
    expect(getConsensus(votes, points, users).value).toBe('2');
    expect(getConsensus(votes, points, []).value).toBe('8');
  });

  it('returns an empty result without votes', () => {
    expect(getConsensus([], points, [])).toEqual({ value: '', count: 0, total: 0, percentage: 0 });
  });

  it('ignores votes that are not in the point values', () => {
    expect(getConsensus([vote('a', '13')], points, []).value).toBe('');
  });
});

describe('countedVotes', () => {
  it('drops spectator votes', () => {
    const votes = [vote('a', '1'), vote('b', '2')];
    expect(countedVotes(votes, [{ id: 'b', spectator: true }])).toEqual([vote('a', '1')]);
  });
});

describe('parsePoints', () => {
  it.each([
    ['0.5', 0.5],
    ['1/2', 0.5],
    ['13', 13],
    ['2.25', 2.25],
  ])('parses %s', (input, expected) => {
    expect(parsePoints(input)).toBe(expected);
  });

  it.each(['?', '☕️', 'XL', ''])('treats %j as not a number', input => {
    expect(parsePoints(input)).toBeNaN();
  });
});

describe('sumPoints', () => {
  it('counts decimals, one half and custom values', () => {
    expect(sumPoints([{ points: '0.5' }, { points: '1/2' }, { points: '3' }, { points: '2.5' }])).toBe(6.5);
  });

  it('skips non numeric points', () => {
    expect(sumPoints([{ points: '5' }, { points: '?' }, { points: 'XL' }])).toBe(5);
  });

  it('avoids floating point noise', () => {
    expect(sumPoints([{ points: '0.1' }, { points: '0.2' }])).toBe(0.3);
  });
});

describe('findOutliers', () => {
  it('names the lowest and the highest vote', () => {
    const votes = [vote('a', '1'), vote('b', '3'), vote('c', '3'), vote('d', '8'), vote('e', '1')];
    expect(findOutliers(votes, points, [])).toEqual({
      low: { value: '1', voterIds: ['a', 'e'] },
      high: { value: '8', voterIds: ['d'] },
    });
  });

  it('leaves out "?", the coffee card and spectators', () => {
    const votes = [vote('a', '?'), vote('b', '☕️'), vote('c', '2'), vote('d', '5'), vote('s', '8')];
    expect(findOutliers(votes, points, [{ id: 's', spectator: true }])).toEqual({
      low: { value: '2', voterIds: ['c'] },
      high: { value: '5', voterIds: ['d'] },
    });
  });

  it('has none when everyone voted the same or nobody gave an estimate', () => {
    expect(findOutliers([vote('a', '3'), vote('b', '3')], points, [])).toBeNull();
    expect(findOutliers([vote('a', '?')], points, [])).toBeNull();
    expect(findOutliers([], points, [])).toBeNull();
  });
});
