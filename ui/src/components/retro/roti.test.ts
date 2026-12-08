import { describe, expect, it } from 'vitest';

import { rotiSummary } from './roti';

describe('rotiSummary', () => {
  it('has no average without scores', () => {
    expect(rotiSummary([0, 0, 0, 0, 0])).toEqual({ total: 0, average: '' });
    expect(rotiSummary()).toEqual({ total: 0, average: '' });
  });

  it.each([
    [[0, 0, 0, 0, 3], 3, '5.0'],
    [[1, 0, 0, 0, 1], 2, '3.0'],
    [[0, 1, 0, 1, 1], 3, '3.7'],
    [[2, 0, 0, 0, 0], 2, '1.0'],
  ])('adds %j up', (counts, total, average) => {
    expect(rotiSummary(counts)).toEqual({ total, average });
  });
});
