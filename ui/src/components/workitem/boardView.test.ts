import { describe, expect, it } from 'vitest';
import { boardViewFromAddress, cardFieldsMax, isFieldSwimlane } from './boardView';

const id = '11111111-1111-4111-8111-111111111111';

describe('boardViewFromAddress', () => {
  it('reads the rows of a custom field, and only that of a field reference', () => {
    expect(boardViewFromAddress(`?swimlane=cf.${id}`).swimlane).toBe(`cf.${id}`);
    expect(boardViewFromAddress('?swimlane=cf.nope').swimlane).toBe('');
    expect(boardViewFromAddress('?swimlane=other').swimlane).toBe('');
    expect(isFieldSwimlane(`cf.${id}`)).toBe(true);
    expect(isFieldSwimlane('epic')).toBe(false);
  });

  it('reads the fields the cards show, leaving out what is not an ID and what is past the most', () => {
    const many = Array.from({ length: cardFieldsMax + 2 }, (_, n) => `${n}1111111-1111-4111-8111-111111111111`);

    expect(boardViewFromAddress(`?cardFields=${id},nope`).cardFields).toEqual([id]);
    expect(boardViewFromAddress(`?cardFields=${many.join(',')}`).cardFields).toHaveLength(cardFieldsMax);
    expect(boardViewFromAddress('').cardFields).toEqual([]);
  });
});
