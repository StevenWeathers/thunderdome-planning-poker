import { render } from 'vitest-browser-svelte';
import { userEvent } from 'vitest/browser';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { get } from 'svelte/store';
import ItemListKeys from './ItemListKeys.svelte';
import { itemTrail, rememberTrail } from './itemModal';
import { setSingleKeys } from '../work/shortcuts';

// two columns of a board, the second with one card
const board = document.createElement('div');
const card = (id: string) =>
  `<li data-nav-item><input type="checkbox" data-box="${id}" /><a data-nav-link data-id="${id}" href="/projects/p1/items/${id}">${id}</a></li>`;

function mount() {
  board.innerHTML = `<ul data-nav-column>${card('a')}${card('b')}</ul><ul data-nav-column></ul><ul data-nav-column>${card('c')}</ul><a href="#x" data-elsewhere>elsewhere</a>`;
  document.body.append(board);
}

const focused = () => (document.activeElement as HTMLElement | null)?.dataset.id;

afterEach(() => {
  board.remove();
  setSingleKeys(true);
});

describe('moving about a list from the keyboard', () => {
  it('goes to the next and previous item with J, K and the arrows', async () => {
    mount();
    render(ItemListKeys);

    await userEvent.keyboard('j');
    expect(focused()).toBe('a');
    await userEvent.keyboard('j');
    expect(focused()).toBe('b');
    await userEvent.keyboard('{ArrowDown}');
    expect(focused()).toBe('c');
    await userEvent.keyboard('j');
    expect(focused()).toBe('c');
    await userEvent.keyboard('k{ArrowUp}');
    expect(focused()).toBe('a');
  });

  it('moves between columns, passing over an empty one', async () => {
    mount();
    render(ItemListKeys, { columns: true });

    await userEvent.keyboard('jj{ArrowRight}');
    expect(focused()).toBe('c');
    await userEvent.keyboard('{ArrowLeft}');
    expect(focused()).toBe('a');
  });

  it('ticks the focused item with X and clears the selection with Escape', async () => {
    mount();
    const onClear = vi.fn();
    render(ItemListKeys, { selectable: true, selectedCount: 1, onClear });

    await userEvent.keyboard('jx');
    expect(board.querySelector<HTMLInputElement>('[data-box="a"]')?.checked).toBe(true);
    await userEvent.keyboard('{Escape}');
    expect(onClear).toHaveBeenCalledOnce();
  });

  it('keeps the arrows working with single key shortcuts off', async () => {
    mount();
    setSingleKeys(false);
    render(ItemListKeys);

    await userEvent.keyboard('j');
    expect(focused()).toBeUndefined();
    board.querySelector<HTMLElement>('[data-nav-link]')!.focus();
    await userEvent.keyboard('{ArrowDown}');
    expect(focused()).toBe('b');
  });
});

describe('the list an item was opened from', () => {
  afterEach(() => itemTrail.set([]));

  it('is kept in order when a link in it is clicked, and forgotten for a link elsewhere', () => {
    mount();

    rememberTrail(board.querySelector('[data-id="b"]'));
    expect(get(itemTrail).map(ref => ref.itemId)).toEqual(['a', 'b', 'c']);

    rememberTrail(board.querySelector('[data-elsewhere]'));
    expect(get(itemTrail)).toEqual([]);
  });
});
