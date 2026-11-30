import { describe, expect, it } from 'vitest';
import { get } from 'svelte/store';
import LL from './i18n-svelte';

describe('unfinished item prompts', () => {
  it('reads naturally for one item and for several', () => {
    const text = get(LL);

    expect(text.releaseUnfinished({ count: 1 })).toBe("1 item isn't done. What should happen to it?");
    expect(text.releaseUnfinished({ count: 2 })).toBe("2 items aren't done. What should happen to them?");
    expect(text.sprintUnfinished({ count: 1 })).toBe("1 item isn't done. Where should it go?");
    expect(text.sprintUnfinished({ count: 3 })).toBe("3 items aren't done. Where should they go?");
  });
});
