import { describe, it, expect, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import CopyGameModal from './CopyGameModal.svelte';

function setup(xfetch: any) {
  const router = { route: vi.fn() };
  const notifications = { danger: vi.fn(), success: vi.fn() } as any;
  render(CopyGameModal, { gameId: 'game-1', gameName: 'Sprint 1', notifications, xfetch, router });

  return { router, notifications };
}

const created = () => vi.fn().mockResolvedValue({ json: () => Promise.resolve({ data: { id: 'game-2' } }) });

describe('CopyGameModal', () => {
  it('suggests a name from the game and brings only unestimated stories by default', async () => {
    setup(created());

    await expect.element(page.getByLabelText('Game Name')).toHaveValue('Sprint 1 (copy)');
    await expect.element(page.getByLabelText('Only stories without points, including skipped ones')).toBeChecked();
    await expect.element(page.getByLabelText('All stories')).not.toBeChecked();
  });

  it('copies the game and opens the new one', async () => {
    const xfetch = created();
    const { router } = setup(xfetch);

    await userEvent.fill(page.getByLabelText('Game Name'), 'Sprint 2');
    await page.getByRole('button', { name: 'Create new game from this one' }).click();

    await vi.waitFor(() => expect(router.route).toHaveBeenCalledWith(expect.stringContaining('/game/game-2')));
    expect(xfetch).toHaveBeenCalledWith('/api/battles/game-1/copy', { body: { name: 'Sprint 2', allStories: false } });
  });

  it('can bring all stories', async () => {
    const xfetch = created();
    setup(xfetch);

    await page.getByLabelText('All stories').click();
    await page.getByRole('button', { name: 'Create new game from this one' }).click();

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalled());
    expect(xfetch.mock.calls[0][1].body.allStories).toBe(true);
  });

  it('reports a failure and stays open', async () => {
    const { router, notifications } = setup(vi.fn().mockRejectedValue(new Error('boom')));

    await page.getByRole('button', { name: 'Create new game from this one' }).click();

    await vi.waitFor(() => expect(notifications.danger).toHaveBeenCalledWith('Error encountered copying game'));
    expect(router.route).not.toHaveBeenCalled();
  });
});
