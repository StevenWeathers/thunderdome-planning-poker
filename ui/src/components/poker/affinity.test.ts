import { describe, expect, it } from 'vitest';
import { affinityColumns, boardCards } from './affinity';

import type { PokerStory } from '../../types/poker';

const story = (id: string, affinityColumn?: string) => ({ id, affinityColumn }) as PokerStory;

describe('affinity estimation columns', () => {
  it('are the allowed values in order, then "?", without the coffee card', () => {
    expect(affinityColumns(['1', '2', '3', '☕️'])).toEqual(['1', '2', '3', '?']);
    expect(affinityColumns(['S', '?', 'M', '☕'])).toEqual(['S', 'M', '?']);
  });

  it('hold their cards in story order, with the rest unsized', () => {
    const cards = boardCards(
      [story('a', '2'), story('b'), story('c', '2'), story('gone', '8'), story('d', '?')],
      ['1', '2', '?'],
    );

    const ids = Object.fromEntries(Object.entries(cards).map(([column, list]) => [column, list.map(s => s.id)]));
    expect(ids).toEqual({ '': ['b', 'gone'], '1': [], '2': ['a', 'c'], '?': ['d'] });
  });
});
