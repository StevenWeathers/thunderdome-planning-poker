import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import ItemFlag from './ItemFlag.svelte';
import ItemFlagBadge from './ItemFlagBadge.svelte';

const flag = {
  reason: 'Waiting on legal',
  flaggedAt: new Date().toISOString(),
  flaggedBy: 'u1',
  flaggedByName: 'Sam',
};

function setup({ flagged = true, readOnly = false, reason = flag.reason } = {}) {
  const onOpen = vi.fn();
  render(ItemFlag, { flag: flagged ? { ...flag, reason } : null, readOnly, onOpen });

  return { onOpen };
}

describe('ItemFlag', () => {
  it('is a small flag icon that names the reason, not a banner', async () => {
    setup();

    const icon = page.getByTestId('item-flag');
    await expect.element(icon).toHaveAttribute('aria-label', 'Flagged: Waiting on legal');
    await expect.element(icon).toHaveAttribute('title', 'Flagged: Waiting on legal');
    expect(icon.element().textContent?.trim()).toBe('');
    expect(icon.element().querySelector('svg')).not.toBeNull();
    expect(page.getByText('Waiting on legal').query()).toBeNull();
  });

  it('only says flagged when there is no reason', async () => {
    setup({ reason: '' });

    await expect.element(page.getByTestId('item-flag')).toHaveAttribute('aria-label', 'Flagged');
  });

  it('opens the dialog to clear the flag', async () => {
    const { onOpen } = setup();

    await userEvent.click(page.getByRole('button', { name: 'Flagged: Waiting on legal' }));

    expect(onOpen).toHaveBeenCalled();
  });

  it('shows nothing for an item that is not flagged', async () => {
    setup({ flagged: false });

    expect(page.getByTestId('item-flag').query()).toBeNull();
  });

  it('only tells of the flag on an archived item, or to a viewer, with nothing to press', async () => {
    const { onOpen } = setup({ readOnly: true });

    await expect.element(page.getByTestId('item-flag')).toHaveAttribute('aria-label', 'Flagged: Waiting on legal');
    expect(page.getByRole('button', { name: /Flagged/ }).query()).toBeNull();
    expect(onOpen).not.toHaveBeenCalled();
  });
});

describe('ItemFlagBadge', () => {
  it('says only that the item is flagged when there is no reason', async () => {
    render(ItemFlagBadge, { reason: '' });

    const badge = page.getByTestId('item-flagged');
    await expect.element(badge).toHaveTextContent('Flagged');
    expect(badge.element().hasAttribute('title')).toBe(false);
    expect(badge.element().textContent).not.toContain(':');
  });

  it('names the reason for those who hover over it or use a screen reader', async () => {
    render(ItemFlagBadge, { reason: 'Waiting on legal' });

    const badge = page.getByTestId('item-flagged');
    await expect.element(badge).toHaveAttribute('title', 'Waiting on legal');
    await expect.element(badge).toHaveTextContent('Flagged');
    await expect.element(badge).toHaveTextContent('Waiting on legal');
  });
});
