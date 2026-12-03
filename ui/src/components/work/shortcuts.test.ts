import { get } from 'svelte/store';
import { describe, expect, it, vi } from 'vitest';
import { copyText, isTyping, pageActions, registerAction } from './shortcuts';

describe('shortcuts', () => {
  it('offers an action only until it is removed, and replaces one with the same id', () => {
    const first = registerAction({ id: 'create-item', label: 'First', key: 'c', run: vi.fn() });
    const second = registerAction({ id: 'create-item', label: 'Second', key: 'c', run: vi.fn() });

    expect(get(pageActions).map(action => action.label)).toEqual(['Second']);

    // the older registration's cleanup must not take the newer action away
    first();
    expect(get(pageActions)).toHaveLength(1);
    second();
    expect(get(pageActions)).toHaveLength(0);
  });

  it('tells fields, which keep their keys, from the rest of the page', () => {
    expect(isTyping(document.createElement('input'))).toBe(true);
    expect(isTyping(document.createElement('textarea'))).toBe(true);
    expect(isTyping(document.createElement('select'))).toBe(true);
    expect(isTyping(document.createElement('button'))).toBe(false);
    expect(isTyping(null)).toBe(false);
  });

  it('says whether the text was copied', async () => {
    const writeText = vi.fn().mockResolvedValueOnce(undefined).mockRejectedValueOnce(new Error('denied'));
    vi.stubGlobal('navigator', { clipboard: { writeText } });

    expect(await copyText('APP-1')).toBe(true);
    expect(await copyText('APP-1')).toBe(false);
    expect(writeText).toHaveBeenCalledWith('APP-1');
    vi.unstubAllGlobals();
  });
});
