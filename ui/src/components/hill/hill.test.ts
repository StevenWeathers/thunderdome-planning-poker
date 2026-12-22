import { describe, expect, it } from 'vitest';

import { hillHeight, positionAt } from './hill';

describe('hill', () => {
  it('is highest halfway along', () => {
    expect([0, 25, 50, 100].map(position => Math.round(hillHeight(position) * 100) / 100)).toEqual([0, 0.5, 1, 0]);
  });

  it('reads a pointer as a position, kept on the hill', () => {
    expect(positionAt(150, 100, 200)).toBe(25);
    expect(positionAt(0, 100, 200)).toBe(0);
    expect(positionAt(900, 100, 200)).toBe(100);
  });
});
