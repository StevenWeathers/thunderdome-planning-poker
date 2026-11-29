import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';

import { user, userNotificationsChanged } from '../../stores';
import GlobalHeader from '../global/GlobalHeader.svelte';

const invite = {
  id: 'n1',
  type: 'TEAM_INVITE',
  referenceId: 'i1',
  data: { name: 'Apollo', role: 'MEMBER' },
  read: false,
  createdDate: '2030-01-01T00:00:00Z',
  expireDate: '2030-01-31T00:00:00Z',
};

function setup(items: unknown[], rank = 'REGISTERED') {
  user.create({ id: 'u1', name: 'Invitee', rank } as any);

  const state = { items };
  const xfetch = vi.fn((endpoint: string) =>
    Promise.resolve(
      new Response(JSON.stringify({ data: endpoint.endsWith('/notifications') ? state.items : { name: 'Invitee' } })),
    ),
  );

  render(GlobalHeader, {
    xfetch,
    router: { route: vi.fn() },
    notifications: {
      show: vi.fn(),
      success: vi.fn(),
      danger: vi.fn(),
      warning: vi.fn(),
      info: vi.fn(),
      removeToast: vi.fn(),
    },
    currentPage: 'dashboard',
  });

  return { xfetch, state };
}

describe('header notifications', () => {
  it('shows a dot until the pending invites have been seen', async () => {
    const { xfetch } = setup([invite]);

    // styles aren't loaded here, so the empty dot has no size
    await expect.element(page.getByTestId('user-notifications-dot')).toBeInTheDocument();
    await page.getByRole('button', { name: 'Notifications (unread)' }).click();

    const dialog = page.getByRole('dialog', { name: 'Notifications' });
    await expect.element(dialog.getByText('You have been invited to join a team')).toBeVisible();
    await expect.element(dialog.getByText('New', { exact: true })).toBeVisible();
    await expect.element(dialog.getByRole('link', { name: /Apollo/ })).toHaveAttribute('href', '/invite/team/i1');

    expect(page.getByTestId('user-notifications-dot').query()).toBeNull();
    expect(xfetch).toHaveBeenCalledWith('/api/users/u1/notifications/read', { method: 'PUT', body: { ids: ['n1'] } });
  });

  it('checks again once an invite is answered', async () => {
    const { state } = setup([invite]);
    await expect.element(page.getByTestId('user-notifications-dot')).toBeInTheDocument();

    state.items = [];
    userNotificationsChanged.update(n => n + 1);

    await expect.element(page.getByRole('button', { name: 'Notifications', exact: true })).toBeVisible();
    await page.getByTestId('user-notifications').click();
    await expect.element(page.getByText("You're all caught up.")).toBeVisible();
  });

  it('dismisses a notification', async () => {
    const other = { ...invite, id: 'n2', referenceId: 'i2', data: { name: 'Gemini', role: 'MEMBER' } };
    const { xfetch } = setup([invite, other]);
    await expect.element(page.getByTestId('user-notifications-dot')).toBeInTheDocument();
    await page.getByTestId('user-notifications').click();

    await page.getByRole('button', { name: 'Dismiss: Apollo' }).click();

    expect(page.getByRole('link', { name: /Apollo/ }).query()).toBeNull();
    await expect.element(page.getByRole('button', { name: 'Dismiss: Gemini' })).toHaveFocus();
    expect(xfetch).toHaveBeenCalledWith('/api/users/u1/notifications/n1', { method: 'DELETE' });

    // a check that still includes it doesn't bring it back
    userNotificationsChanged.update(n => n + 1);
    await new Promise(resolve => setTimeout(resolve, 50));
    expect(page.getByRole('link', { name: /Apollo/ }).query()).toBeNull();

    await page.getByRole('button', { name: 'Dismiss: Gemini' }).click();
    await expect.element(page.getByText("You're all caught up.")).toBeVisible();
  });

  it('ignores notification types it does not know', async () => {
    const { xfetch } = setup([{ ...invite, type: 'SOMETHING_ELSE' }]);

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/users/u1/notifications', { skip401Redirect: true }),
    );
    await page.getByRole('button', { name: 'Notifications', exact: true }).click();
    await expect.element(page.getByText("You're all caught up.")).toBeVisible();
  });

  it('is not offered to guests', async () => {
    const { xfetch } = setup([invite], 'GUEST');

    await expect.element(page.getByTestId('usernav-name')).toBeVisible();
    expect(page.getByTestId('user-notifications').query()).toBeNull();
    expect(xfetch).not.toHaveBeenCalledWith('/api/users/u1/notifications', expect.anything());
  });
});
