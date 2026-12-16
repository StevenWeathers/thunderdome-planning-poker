import { describe, expect, it } from 'vitest';
import { itemRelations, offeredRelations } from './itemRelations';

describe('offeredRelations', () => {
  it('offers requirements the links to the work that builds them and to other requirements', () => {
    const offered = offeredRelations(true);

    expect(offered).toEqual(
      expect.arrayContaining(['blocks', 'relatesTo', 'derivedFrom', 'parentOf', 'satisfiedBy', 'verifiedBy']),
    );
    expect(offered).not.toContain('satisfies');
    expect(offered).not.toContain('verifies');
  });

  it('offers other work the links to the requirements it satisfies or verifies', () => {
    const offered = offeredRelations(false);

    expect(offered).toEqual(expect.arrayContaining(['blocks', 'duplicates', 'satisfies', 'verifies']));
    expect(offered).not.toContain('satisfiedBy');
    expect(offered).not.toContain('derivedFrom');
  });

  it('lists every relation in one place', () => {
    expect(new Set([...offeredRelations(true), ...offeredRelations(false)])).toEqual(new Set(itemRelations));
  });
});
