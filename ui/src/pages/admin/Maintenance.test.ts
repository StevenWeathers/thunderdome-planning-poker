import { beforeEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';

import Maintenance from './Maintenance.svelte';
import { user } from '../../stores';

const cutoff = '2026-06-24T12:00:00Z';

const previews = {
  guests: { daysOld: 180, cutoff, count: 12 },
  games: { daysOld: 90, cutoff, count: 1 },
  retros: { daysOld: 60, cutoff, count: 0 },
};

const respond = (data: unknown) => Promise.resolve({ json: () => ({ data }) });

function setup({ change = () => respond({ deleted: 11 }), preview = () => respond(previews) } = {}) {
  const xfetch = vi.fn((_url: string, config?: { method?: string }) => (config?.method ? change() : preview()));
  const notifications = { success: vi.fn(), danger: vi.fn() };
  render(Maintenance, { xfetch, notifications, router: { route: vi.fn() } } as any);
  const deletes = () => xfetch.mock.calls.filter(([, config]) => config?.method === 'DELETE');

  return { xfetch, notifications, deletes };
}

describe('Admin maintenance page', () => {
  beforeEach(() => {
    user.create({ id: 'admin-id', name: 'Admin', rank: 'ADMIN' } as any);
  });

  it('shows what each cleanup would delete, leaving out features that are off', async () => {
    setup();

    const guests = page.getByRole('row', { name: /Guest users/ });
    await expect.element(guests).toHaveTextContent('180 days');
    await expect.element(guests).toHaveTextContent('12');
    await expect.element(guests).toHaveTextContent(/everything they own/i);
    await expect.element(page.getByRole('row', { name: /Planning Poker games/ })).toHaveTextContent('90 days');
    expect(page.getByRole('row', { name: /Storyboards/ }).query()).toBeNull();
    await expect.element(page.getByRole('button', { name: 'Delete old retrospectives' })).toBeDisabled();
  });

  it('deletes nothing until confirmed', async () => {
    const { deletes } = setup();

    await page.getByRole('button', { name: 'Delete old guest users' }).click();
    await expect.element(page.getByText(/Delete 12 guest users/)).toBeVisible();
    await expect.element(page.getByText(/cannot be undone/i)).toBeVisible();
    expect(deletes()).toHaveLength(0);

    await page.getByTestId('confirm-cancel').click();
    await expect.element(page.getByText(/Delete 12 guest users/)).not.toBeInTheDocument();
    expect(deletes()).toHaveLength(0);
  });

  it('reports how many were deleted and counts again', async () => {
    const { xfetch, notifications, deletes } = setup();

    await page.getByRole('button', { name: 'Delete old guest users' }).click();
    await page.getByTestId('confirm-confirm').click();

    await vi.waitFor(() => expect(notifications.success).toHaveBeenCalledWith('Deleted 11 guest users'));
    expect(deletes()).toEqual([['/api/maintenance/clean-guests', { method: 'DELETE' }]]);
    await vi.waitFor(() =>
      expect(xfetch.mock.calls.filter(([url]) => url === '/api/maintenance/preview')).toHaveLength(2),
    );
  });

  it('says when a cleanup fails', async () => {
    const { notifications } = setup({ change: () => Promise.reject([new Error('nope')]) });

    await page.getByRole('button', { name: 'Delete old Planning Poker games' }).click();
    await expect.element(page.getByText('Delete 1 Planning Poker game?')).toBeVisible();
    await page.getByTestId('confirm-confirm').click();

    await vi.waitFor(() => expect(notifications.danger).toHaveBeenCalledWith('Error encountered cleaning games'));
  });

  it('says when the counts can not be read', async () => {
    const { notifications } = setup({ preview: () => Promise.reject([new Error('nope')]) });

    await vi.waitFor(() => expect(notifications.danger).toHaveBeenCalled());
    await expect.element(page.getByText('Could not count what would be deleted.')).toBeVisible();
    expect(page.getByRole('button', { name: /Delete old/ }).query()).toBeNull();
  });
});
