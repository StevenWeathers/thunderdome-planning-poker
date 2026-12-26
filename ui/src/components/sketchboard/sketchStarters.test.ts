import { describe, expect, it } from 'vitest';
import { STARTERS, starterElements, type StarterWords } from './sketchStarters';

const words = new Proxy({} as StarterWords, { get: (_, key) => String(key) });

describe('built in templates', () => {
  it.each(STARTERS)('%s is drawn with elements the server takes', starter => {
    const elements = starterElements(starter, words);
    const ids = new Set(elements.map(el => el.id));

    expect(elements.length).toBeGreaterThan(0);
    expect(ids.size).toBe(elements.length);
    expect(elements.map(el => el.z)).toEqual(elements.map((_, i) => i));
    // arrows hold on to shapes that are there
    for (const el of elements) {
      for (const held of [el.from, el.to]) {
        if (held) expect(ids.has(held)).toBe(true);
      }
    }
  });
});
