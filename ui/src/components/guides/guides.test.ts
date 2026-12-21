import { describe, expect, it } from 'vitest';

import { categories, guides } from './guides';

describe('guide addresses', () => {
  it('never give a guide and a category the same one', () => {
    const slugs = [...categories, ...guides].map(({ slug }) => slug);

    expect(new Set(slugs).size).toBe(slugs.length);
  });
});
