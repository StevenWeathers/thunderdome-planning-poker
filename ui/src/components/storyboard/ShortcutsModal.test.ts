import { describe, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import ShortcutsModal from './ShortcutsModal.svelte';

describe('ShortcutsModal', () => {
  it('lists the shortcuts', async () => {
    render(ShortcutsModal, { closeModal: vi.fn() });

    await expect.element(page.getByRole('dialog', { name: 'Keyboard shortcuts' })).toBeVisible();
    await expect.element(page.getByText('Search the stories')).toBeVisible();
    await expect.element(page.getByText('Move the focused story to another goal or column')).toBeVisible();
  });

  it('closes', async () => {
    const closeModal = vi.fn();
    render(ShortcutsModal, { closeModal });

    await userEvent.keyboard('{Escape}');

    expect(closeModal).toHaveBeenCalled();
  });
});
