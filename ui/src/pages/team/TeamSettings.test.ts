import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import TeamSettings from './TeamSettings.svelte';
import { user } from '../../stores';

function setup(teamRole: string, { fail = false } = {}) {
  const xfetch = vi.fn((url: string, config?: any) => {
    if (config?.method === 'PUT') {
      return fail
        ? Promise.reject([new Error(), { status: 400 }])
        : Promise.resolve({ json: () => Promise.resolve({}) });
    }
    const data = url === '/api/teams/t1' ? { team: { id: 't1', name: 'Rockets', subscribed: true }, teamRole } : [];

    return Promise.resolve({ json: () => Promise.resolve({ data, meta: { count: 0 } }) } as Response);
  });
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  render(TeamSettings, {
    xfetch,
    router: { route: vi.fn() },
    notifications,
    organizationId: undefined,
    departmentId: undefined,
    teamId: 't1',
  });

  return { xfetch, notifications };
}

describe('TeamSettings', () => {
  beforeEach(() => user.create({ id: 'u1', name: 'Sam', rank: 'REGISTERED' } as any));
  afterEach(() => user.delete());

  it('lets an admin rename the team, then shows the new name', async () => {
    const { xfetch, notifications } = setup('ADMIN');
    await expect.element(page.getByRole('heading', { level: 1 })).toHaveTextContent('Rockets');

    await page.getByTestId('team-edit').click();
    const name = page.getByRole('dialog').getByRole('textbox');
    await expect.element(name).toHaveValue('Rockets');
    await userEvent.fill(name, 'Comets');
    await userEvent.keyboard('{Enter}');

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/teams/t1', { method: 'PUT', body: { name: 'Comets' } }),
    );
    await vi.waitFor(() => expect(notifications.success).toHaveBeenCalledWith('Team updated successfully'));
    await vi.waitFor(() => expect(page.getByRole('dialog').query()).toBeNull());
  });

  it('says so when the rename fails, and keeps the dialog open', async () => {
    const { notifications } = setup('ADMIN', { fail: true });

    await page.getByTestId('team-edit').click();
    await userEvent.fill(page.getByRole('dialog').getByRole('textbox'), 'Comets');
    await userEvent.keyboard('{Enter}');

    await vi.waitFor(() => expect(notifications.danger).toHaveBeenCalled());
    await expect.element(page.getByRole('dialog')).toBeVisible();
  });

  it('offers no edit to a member', async () => {
    setup('MEMBER');
    await expect.element(page.getByRole('heading', { level: 1 })).toHaveTextContent('Rockets');

    expect(page.getByTestId('team-edit').query()).toBeNull();
  });
});
