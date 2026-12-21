import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { beforeEach, describe, expect, it, vi } from 'vitest';

import UsersList from './UsersList.svelte';
import { user } from '../../stores';

const member = (id: string, name: string, extra = {}) => ({
  id,
  name,
  email: `${id}@example.com`,
  role: 'MEMBER',
  avatar: 'warrior',
  gravatarHash: '',
  ...extra,
});

function renderList(users: unknown[], pageType = 'team', xfetch = vi.fn(() => Promise.resolve(new Response('{}')))) {
  const notifications = { success: vi.fn(), danger: vi.fn() };
  render(UsersList, {
    users,
    pageType,
    isAdmin: true,
    teamPrefix: '/api/teams/t1',
    xfetch: xfetch as any,
    notifications: notifications as any,
  });

  return { xfetch, notifications };
}

describe('UsersList disabling members', () => {
  beforeEach(() => {
    user.create({ id: 'me', name: 'Me', rank: 'REGISTERED' } as any);
  });

  it('disables a member once confirmed, never oneself', async () => {
    const { xfetch, notifications } = renderList([member('me', 'Me'), member('a', 'Ada')]);

    await expect.element(page.getByRole('button', { name: 'Disable: Me' })).not.toBeInTheDocument();
    await page.getByRole('button', { name: 'Disable: Ada' }).click();
    await expect.element(page.getByText(/Boards without a join code stay open/)).toBeVisible();
    expect(xfetch).not.toHaveBeenCalled();

    await page.getByTestId('confirm-confirm').click();

    expect(xfetch).toHaveBeenCalledWith('/api/teams/t1/users/a/disabled', { method: 'PUT' });
    await vi.waitFor(() => expect(notifications.success).toHaveBeenCalledWith('Member disabled.'));
  });

  it('enables a member disabled here, and offers to disable one only disabled above', async () => {
    const { xfetch } = renderList([
      member('a', 'Ada', { disabled: true, disabledHere: true }),
      member('b', 'Bo', { disabled: true }),
    ]);

    await expect.element(page.getByText('Disabled at a higher level')).toBeVisible();
    await expect.element(page.getByRole('button', { name: 'Enable: Bo' })).not.toBeInTheDocument();
    await expect.element(page.getByRole('button', { name: 'Disable: Bo' })).toBeVisible();
    await page.getByRole('button', { name: 'Enable: Ada' }).click();

    expect(xfetch).toHaveBeenCalledWith('/api/teams/t1/users/a/disabled', { method: 'DELETE' });
  });

  it('says when the last admin can not be disabled', async () => {
    const refused = vi.fn(() => Promise.reject([new Error(), new Response('{"error":"MEMBER_DISABLE_LAST_ADMIN"}')]));
    const { notifications } = renderList([member('a', 'Ada')], 'team', refused);

    await page.getByRole('button', { name: 'Disable: Ada' }).click();
    await page.getByTestId('confirm-confirm').click();

    await vi.waitFor(() => expect(notifications.danger).toHaveBeenCalledWith("The last admin can't be disabled."));
  });

  it('offers no disabling in a project', async () => {
    renderList([member('a', 'Ada')], 'project');

    await expect.element(page.getByTestId('user-name')).toBeVisible();
    await expect.element(page.getByTestId('member-disable')).not.toBeInTheDocument();
  });
});

describe('UsersList inviting', () => {
  it.each([
    { meta: { user_invited: true, email_queued: false }, called: 'success', message: 'User invite sent' },
    { meta: { user_invited: true, email_queued: true }, called: 'warning', message: 'try again' },
  ])('says "$message"', async ({ meta, called, message }) => {
    const xfetch = vi.fn(() => Promise.resolve(new Response(JSON.stringify({ meta }))));
    const notifications = { success: vi.fn(), danger: vi.fn(), warning: vi.fn() };
    const { container } = render(UsersList, {
      users: [],
      pageType: 'team',
      isAdmin: true,
      teamPrefix: '/api/teams/t1',
      xfetch: xfetch as any,
      notifications: notifications as any,
      getUsers: vi.fn(),
    });

    await page.getByTestId('user-add').click();
    await userEvent.selectOptions(container.ownerDocument.querySelector('select[name="userRole"]')!, 'MEMBER');
    await userEvent.fill(container.ownerDocument.querySelector('textarea[name="userEmail"]')!, 'thor@example.com');
    await page
      .getByRole('dialog')
      .getByRole('button', { name: /add user/i })
      .click();

    await vi.waitFor(() =>
      expect(notifications[called as 'success' | 'warning']).toHaveBeenCalledWith(expect.stringContaining(message)),
    );
  });
});
