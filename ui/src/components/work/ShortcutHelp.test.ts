import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { afterEach, describe, expect, it, vi } from 'vitest';
import ShortcutHelp from './ShortcutHelp.svelte';
import { registerActions, setSingleKeys } from './shortcuts';

let remove = () => {};
afterEach(() => {
  remove();
  setSingleKeys(true);
});

const offer = () =>
  (remove = registerActions([
    { id: 'go', label: 'Go to Board', key: 'g b', group: 'goto', run: vi.fn() },
    { id: 'next', label: 'Next item', key: 'j', group: 'list', run: vi.fn() },
    { id: 'next-arrow', label: 'Next item', key: 'ArrowDown', group: 'list', run: vi.fn() },
  ]));

describe('ShortcutHelp', () => {
  it('lists what the page offers under headings', async () => {
    offer();
    render(ShortcutHelp, { toggleClose: vi.fn() });

    await expect.element(page.getByRole('heading', { name: 'Go to' })).toBeVisible();
    await expect.element(page.getByRole('heading', { name: 'In a list' })).toBeVisible();
    await expect.element(page.getByText('Open the item')).toBeVisible();
    expect(page.getByRole('heading', { name: 'On an open item' }).query()).toBeNull();
  });

  it('says single keys are off, and lists what still works', async () => {
    offer();
    setSingleKeys(false);
    render(ShortcutHelp, { toggleClose: vi.fn() });

    await expect.element(page.getByText('Single key shortcuts are turned off in your profile.')).toBeVisible();
    await expect.element(page.getByText('Next item')).toBeVisible();
    expect(page.getByText('Go to Board').query()).toBeNull();
  });
});

describe('ShortcutHelp without a command palette', () => {
  it('lists neither the palette nor search, which come with Projects', async () => {
    offer();
    render(ShortcutHelp, { toggleClose: vi.fn(), palette: false });

    await expect.element(page.getByText('Show keyboard shortcuts')).toBeVisible();
    expect(page.getByText('Open the command palette').query()).toBeNull();
    expect(page.getByText('Search work items and commands').query()).toBeNull();
  });
});
