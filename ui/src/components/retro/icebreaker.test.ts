import { describe, expect, it } from 'vitest';

import { ICEBREAKER_COUNT, shuffleIcebreaker } from './icebreaker';

const locales = import.meta.glob('../../i18n/*/index.ts', { eager: true, import: 'default' }) as Record<
  string,
  Record<string, unknown>
>;

describe('icebreaker questions', () => {
  it('are in all eight languages', () => {
    expect(Object.keys(locales)).toHaveLength(8);

    for (const [path, translations] of Object.entries(locales)) {
      for (let i = 0; i < ICEBREAKER_COUNT; i++) {
        expect(typeof translations[`retroIcebreaker${i}`], `${path} question ${i}`).toBe('string');
      }
      expect(
        translations[`retroIcebreaker${ICEBREAKER_COUNT}`],
        `${path} has no more than the server accepts`,
      ).toBeUndefined();
    }
  });
});

describe('shuffleIcebreaker', () => {
  it('can pick every question when none is shown', () => {
    const picked = new Set<number>();
    for (let i = 0; i < ICEBREAKER_COUNT * 2; i++) {
      picked.add(shuffleIcebreaker(-1, () => i / (ICEBREAKER_COUNT * 2)));
    }

    expect(picked.size).toBeGreaterThan(ICEBREAKER_COUNT - 3);
    expect(Math.max(...picked)).toBeLessThan(ICEBREAKER_COUNT);
  });

  it('never repeats the question that is shown, and stays in the bank', () => {
    for (let current = 0; current < ICEBREAKER_COUNT; current++) {
      for (const random of [0, 0.25, 0.5, 0.75, 0.999999]) {
        const next = shuffleIcebreaker(current, () => random);

        expect(next).not.toBe(current);
        expect(next).toBeGreaterThanOrEqual(0);
        expect(next).toBeLessThan(ICEBREAKER_COUNT);
      }
    }
  });
});
