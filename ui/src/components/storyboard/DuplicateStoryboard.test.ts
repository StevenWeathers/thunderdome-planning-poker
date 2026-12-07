import { describe, it, expect, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import DuplicateStoryboard from './DuplicateStoryboard.svelte';

function setup(xfetch = vi.fn().mockResolvedValue({ json: () => Promise.resolve({ data: { id: 'new-id' } }) })) {
  const notifications = { success: vi.fn(), danger: vi.fn() };
  const router = { route: vi.fn() };
  const closeModal = vi.fn();
  render(DuplicateStoryboard, {
    storyboardId: 'sb1',
    storyboardName: 'Roadmap',
    xfetch,
    notifications,
    router,
    closeModal,
  });

  return { xfetch, notifications, router, closeModal };
}

describe('DuplicateStoryboard', () => {
  it('suggests a name for the copy', async () => {
    setup();

    await expect.element(page.getByTestId('duplicate-name')).toHaveValue('Roadmap (copy)');
  });

  it('duplicates under the name given and opens the copy', async () => {
    const { xfetch, notifications, router, closeModal } = setup();

    await userEvent.fill(page.getByTestId('duplicate-name'), 'Next quarter');
    await userEvent.click(page.getByTestId('duplicate-run'));

    await vi.waitFor(() => expect(router.route).toHaveBeenCalled());
    expect(xfetch).toHaveBeenCalledWith('/api/storyboards/sb1/duplicate', {
      method: 'POST',
      body: { name: 'Next quarter' },
    });
    expect(router.route.mock.calls[0][0]).toMatch(/\/storyboard\/new-id$/);
    expect(notifications.success).toHaveBeenCalledWith('The storyboard was duplicated.');
    expect(closeModal).toHaveBeenCalled();
  });

  it('says when it fails, and stays open', async () => {
    const { notifications, router, closeModal } = setup(vi.fn().mockRejectedValue([new Error('no'), { status: 500 }]));

    await userEvent.click(page.getByTestId('duplicate-run'));

    await vi.waitFor(() =>
      expect(notifications.danger).toHaveBeenCalledWith('The storyboard could not be duplicated.'),
    );
    expect(router.route).not.toHaveBeenCalled();
    expect(closeModal).not.toHaveBeenCalled();
  });

  it('needs a name', async () => {
    setup();

    await userEvent.fill(page.getByTestId('duplicate-name'), '   ');

    await expect.element(page.getByTestId('duplicate-run')).toBeDisabled();
  });
});
