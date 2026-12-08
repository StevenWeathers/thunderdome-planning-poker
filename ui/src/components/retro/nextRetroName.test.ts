import { describe, expect, it } from 'vitest';

import { nextRetroName } from './nextRetroName';

describe('nextRetroName', () => {
  it.each([
    ['Sprint 11', 'Sprint 12'],
    ['Sprint 9', 'Sprint 10'],
    ['Q3 retro 2', 'Q3 retro 3'],
    ['Team retro', 'Team retro 2'],
    ['  Padded 4  ', 'Padded 5'],
    ['Sprint 11 retro', 'Sprint 11 retro 2'],
  ])('offers %j after %j', (name, next) => {
    expect(nextRetroName(name)).toBe(next);
  });
});
