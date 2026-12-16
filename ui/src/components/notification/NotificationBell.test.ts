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
  it('shows what happened on a work item and leads to it', async () => {
    const data = { name: 'APP-2 Sign in', projectId: 'p1', actor: 'Sam' };
    setup([
      { ...invite, type: 'ITEM_MENTIONED', referenceId: 'item-1', data },
      {
        ...invite,
        id: 'n2',
        type: 'ITEM_STATUS',
        referenceId: 'item-2',
        data: { ...data, name: 'APP-3 Sign out', status: 'done', statusKey: 'done', statusGlobal: 'true' },
      },
    ]);
    await page.getByTestId('user-notifications').click();

    const dialog = page.getByRole('dialog', { name: 'Notifications' });
    await expect.element(dialog.getByText('Sam mentioned you')).toBeVisible();
    await expect.element(dialog.getByText('Sam changed the status to Done')).toBeVisible();
    await expect
      .element(dialog.getByRole('link', { name: /APP-2 Sign in/ }))
      .toHaveAttribute('href', '/projects/p1/items/item-1');
  });

  it('shows a mention or reply on a storyboard story and leads to the storyboard', async () => {
    setup([
      {
        ...invite,
        type: 'STORYBOARD_MENTIONED',
        referenceId: 'sb-1',
        data: { name: 'Checkout flow', actor: 'Sam', storyId: 'st-9' },
      },
      {
        ...invite,
        id: 'n2',
        type: 'STORYBOARD_REPLY',
        referenceId: 'sb-1',
        data: { name: 'Checkout flow', actor: 'Kim' },
      },
    ]);
    await page.getByTestId('user-notifications').click();

    const dialog = page.getByRole('dialog', { name: 'Notifications' });
    await expect.element(dialog.getByText('Sam mentioned you')).toBeVisible();
    await expect.element(dialog.getByText('Kim replied to your comment')).toBeVisible();
    await expect
      .element(dialog.getByRole('link', { name: /Checkout flow/ }).first())
      .toHaveAttribute('href', '/storyboard/sb-1?story=st-9');
  });

  it.each([
    [{ organizationId: 'o1', departmentId: 'd1' }, '/organization/o1/department/d1/team/t1/checkin'],
    [{ organizationId: 'o1', departmentId: '' }, '/organization/o1/team/t1/checkin'],
    [{ organizationId: '', departmentId: '' }, '/team/t1/checkin'],
  ])('shows a mention or reply on a check-in and leads to the team check-ins', async (owner, href) => {
    setup([
      {
        ...invite,
        type: 'CHECKIN_MENTIONED',
        referenceId: 't1',
        data: { name: 'Platform crew', actor: 'Sam', ...owner },
      },
      { ...invite, id: 'n2', type: 'CHECKIN_REPLY', referenceId: 't1', data: { name: 'Platform crew', actor: 'Kim' } },
    ]);
    await page.getByTestId('user-notifications').click();

    const dialog = page.getByRole('dialog', { name: 'Notifications' });
    await expect.element(dialog.getByText('Sam mentioned you')).toBeVisible();
    await expect.element(dialog.getByText('Kim replied to your comment')).toBeVisible();
    await expect.element(dialog.getByRole('link', { name: /Platform crew/ }).first()).toHaveAttribute('href', href);
  });

  it('shows a mention in a retro comment and leads to the retro', async () => {
    setup([
      { ...invite, type: 'RETRO_MENTIONED', referenceId: 'r9', data: { name: 'Sprint retro', actor: 'Sam' } },
      { ...invite, id: 'n2', type: 'RETRO_REPLY', referenceId: 'r9', data: { name: 'Sprint retro', actor: 'Kim' } },
    ]);
    await page.getByTestId('user-notifications').click();

    const dialog = page.getByRole('dialog', { name: 'Notifications' });
    await expect.element(dialog.getByText('Sam mentioned you')).toBeVisible();
    await expect.element(dialog.getByText('Kim replied to your comment')).toBeVisible();
    await expect
      .element(dialog.getByRole('link', { name: /Sprint retro/ }).first())
      .toHaveAttribute('href', '/retro/r9');
  });

  it.each([
    [{ itemId: 'i1' }, '/retro/r9?item=i1'],
    [{ actionId: 'a1' }, '/retro/r9?action=a1'],
  ])('opens the comments of the retro item or action a mention is on', async (target, href) => {
    setup([
      {
        ...invite,
        type: 'RETRO_MENTIONED',
        referenceId: 'r9',
        data: { name: 'Sprint retro', actor: 'Sam', ...target },
      },
    ]);
    await page.getByTestId('user-notifications').click();

    const dialog = page.getByRole('dialog', { name: 'Notifications' });
    await expect.element(dialog.getByRole('link', { name: /Sprint retro/ }).first()).toHaveAttribute('href', href);
  });

  it.each([
    [{ projectId: 'p1', teamId: '' }, '/projects/p1/wiki/g1'],
    [{ teamId: 't1' }, '/team/t1/wiki/g1'],
    [{ teamId: 't1', departmentId: 'd1', organizationId: 'o1' }, '/organization/o1/department/d1/team/t1/wiki/g1'],
    [{ departmentId: 'd1', organizationId: 'o1' }, '/organization/o1/department/d1/wiki/g1'],
    [{ organizationId: 'o1' }, '/organization/o1/wiki/g1'],
  ])('leads from a mention in a wiki page to the page of %o', async (owner, href) => {
    setup([
      { ...invite, type: 'WIKI_MENTIONED', referenceId: 'g1', data: { name: 'Handbook', actor: 'Sam', ...owner } },
    ]);
    await page.getByTestId('user-notifications').click();

    const dialog = page.getByRole('dialog', { name: 'Notifications' });
    await expect.element(dialog.getByText('Sam mentioned you')).toBeVisible();
    await expect.element(dialog.getByRole('link', { name: /Handbook/ }).first()).toHaveAttribute('href', href);
  });

  it('opens the day and check-in a comment is on', async () => {
    setup([
      {
        ...invite,
        type: 'CHECKIN_MENTIONED',
        referenceId: 't1',
        data: { name: 'Platform crew', actor: 'Sam', checkinId: 'c1', checkinDate: '2026-12-01' },
      },
    ]);
    await page.getByTestId('user-notifications').click();

    const dialog = page.getByRole('dialog', { name: 'Notifications' });
    await expect
      .element(dialog.getByRole('link', { name: /Platform crew/ }).first())
      .toHaveAttribute('href', '/team/t1/checkin?date=2026-12-01&checkin=c1');
  });

  it.each([
    [{ teamId: 't1', organizationId: 'o1' }, '/organization/o1/team/t1/roadmaps/r1'],
    [{ projectId: 'p1' }, '/projects/p1/roadmaps/r1'],
  ])('shows a roadmap whose health changed and leads to it', async (owner, href) => {
    setup([
      {
        ...invite,
        type: 'ROADMAP_HEALTH',
        referenceId: 'r1',
        data: { name: '2027 H1', health: 'at_risk', actor: 'Sam', ...owner },
      },
    ]);
    await page.getByTestId('user-notifications').click();

    const dialog = page.getByRole('dialog', { name: 'Notifications' });
    await expect.element(dialog.getByText('Sam set the status of a roadmap to At risk')).toBeVisible();
    await expect.element(dialog.getByRole('link', { name: /2027 H1/ })).toHaveAttribute('href', href);
  });

  it('says who set a project status and links to the project', async () => {
    setup([
      {
        ...invite,
        type: 'PROJECT_HEALTH',
        referenceId: 'p1',
        data: { name: 'Apollo', health: 'cancelled', actor: 'Sam', projectId: 'p1' },
      },
    ]);
    await page.getByTestId('user-notifications').click();

    const dialog = page.getByRole('dialog', { name: 'Notifications' });
    await expect.element(dialog.getByText('Sam set the status of a project to Cancelled')).toBeVisible();
    await expect.element(dialog.getByRole('link', { name: /Apollo/ })).toHaveAttribute('href', '/projects/p1');
  });

  it('stays unread when only looked at', async () => {
    const twoDaysAgo = new Date(Date.now() - 49 * 60 * 60 * 1000).toISOString();
    const { xfetch } = setup([{ ...invite, createdDate: twoDaysAgo }]);

    // styles aren't loaded here, so the empty dot has no size
    await expect.element(page.getByTestId('user-notifications-dot')).toBeInTheDocument();
    await page.getByRole('button', { name: 'Notifications (unread)' }).click();

    const dialog = page.getByRole('dialog', { name: 'Notifications' });
    await expect.element(dialog.getByText('You have been invited to join a team')).toBeVisible();
    await expect.element(dialog.getByText('Unread', { exact: true })).toBeVisible();
    await expect.element(dialog.getByText('2 days ago')).toBeVisible();
    await expect.element(dialog.getByRole('link', { name: /Apollo/ })).toHaveAttribute('href', '/invite/team/i1');
    await expect.element(page.getByTestId('user-notifications-dot')).toBeInTheDocument();
    expect(xfetch).not.toHaveBeenCalledWith(expect.anything(), expect.objectContaining({ method: 'PUT' }));
  });

  it('marks the selected notifications read and unread', async () => {
    const other = { ...invite, id: 'n2', referenceId: 'i2', data: { name: 'Gemini', role: 'MEMBER' }, read: true };
    const { xfetch, state } = setup([invite, other]);
    await expect.element(page.getByTestId('user-notifications-dot')).toBeInTheDocument();
    await page.getByTestId('user-notifications').click();

    const markRead = page.getByRole('button', { name: 'Mark read' });
    const markUnread = page.getByRole('button', { name: 'Mark unread' });
    await expect.element(markRead).toBeDisabled();
    await expect.element(markUnread).toBeDisabled();

    await page.getByRole('checkbox', { name: 'Select: Apollo' }).click();
    await expect.element(page.getByRole('checkbox', { name: 'Select all' })).toBePartiallyChecked();
    await expect.element(markUnread).toBeDisabled();

    state.items = [{ ...invite, read: true }, other];
    await markRead.click();

    expect(xfetch).toHaveBeenCalledWith('/api/users/u1/notifications/read', { method: 'PUT', body: { ids: ['n1'] } });
    await expect.element(page.getByRole('checkbox', { name: 'Select all' })).toHaveFocus();
    expect(page.getByTestId('user-notifications-dot').query()).toBeNull();
    await expect.element(page.getByRole('checkbox', { name: 'Select: Apollo' })).not.toBeChecked();

    state.items = [invite, { ...other, read: false }];
    await page.getByRole('checkbox', { name: 'Select all' }).click();
    await markUnread.click();

    expect(xfetch).toHaveBeenCalledWith('/api/users/u1/notifications/unread', {
      method: 'PUT',
      body: { ids: ['n1', 'n2'] },
    });
    await expect.element(page.getByTestId('user-notifications-dot')).toBeInTheDocument();
  });

  it('marks a notification read when it is opened', async () => {
    const { xfetch } = setup([invite]);
    await expect.element(page.getByTestId('user-notifications-dot')).toBeInTheDocument();
    await page.getByTestId('user-notifications').click();

    // keeps the test page from navigating
    document.addEventListener('click', e => e.preventDefault(), { capture: true, once: true });
    await page.getByRole('link', { name: /Apollo/ }).click();

    expect(xfetch).toHaveBeenCalledWith('/api/users/u1/notifications/read', { method: 'PUT', body: { ids: ['n1'] } });
    expect(page.getByRole('dialog').query()).toBeNull();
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
    expect(xfetch).toHaveBeenCalledWith('/api/users/u1/notifications/dismiss', {
      method: 'PUT',
      body: { ids: ['n1'] },
    });

    // a check that still includes it doesn't bring it back
    userNotificationsChanged.update(n => n + 1);
    await new Promise(resolve => setTimeout(resolve, 50));
    expect(page.getByRole('link', { name: /Apollo/ }).query()).toBeNull();

    await page.getByRole('button', { name: 'Dismiss: Gemini' }).click();
    await expect.element(page.getByText("You're all caught up.")).toBeVisible();
  });

  it('dismisses all selected notifications', async () => {
    const other = { ...invite, id: 'n2', referenceId: 'i2', data: { name: 'Gemini', role: 'MEMBER' } };
    const { xfetch } = setup([invite, other]);
    await expect.element(page.getByTestId('user-notifications-dot')).toBeInTheDocument();
    await page.getByTestId('user-notifications').click();

    await page.getByRole('checkbox', { name: 'Select all' }).click();
    await page.getByRole('button', { name: 'Dismiss', exact: true }).click();

    await expect.element(page.getByText("You're all caught up.")).toBeVisible();
    expect(xfetch).toHaveBeenCalledWith('/api/users/u1/notifications/dismiss', {
      method: 'PUT',
      body: { ids: ['n1', 'n2'] },
    });
  });

  it.each([
    [{ organizationId: 'o1' }, '/organization/o1/team/t1'],
    [{ organizationId: 'o1', departmentId: 'd1' }, '/organization/o1/department/d1/team/t1'],
  ])('offers to view a team the user was added to', async (owner, href) => {
    const added = { ...invite, type: 'TEAM_ADDED', referenceId: 't1', data: { name: 'Apollo', ...owner } };
    const { xfetch } = setup([added]);
    await expect.element(page.getByTestId('user-notifications-dot')).toBeInTheDocument();
    await page.getByTestId('user-notifications').click();

    await expect.element(page.getByText("You have been added to team 'Apollo'")).toBeVisible();
    expect(page.getByText('Apollo', { exact: true }).query()).toBeNull();
    const view = page.getByRole('link', { name: 'View Team: Apollo' });
    await expect.element(view).toHaveAttribute('href', href);

    // keeps the test page from navigating
    document.addEventListener('click', e => e.preventDefault(), { capture: true, once: true });
    await view.click();

    expect(xfetch).toHaveBeenCalledWith('/api/users/u1/notifications/read', { method: 'PUT', body: { ids: ['n1'] } });
    expect(page.getByRole('dialog').query()).toBeNull();
  });

  it.each([
    ['TEAM_AGREEMENT_ACKNOWLEDGE', /read and acknowledge your team's working agreement/, {}, '/team/t1/agreement'],
    [
      'TEAM_AGREEMENT_REVIEW_DUE',
      /working agreement is due for review/,
      { organizationId: 'o1', departmentId: 'd1' },
      '/organization/o1/department/d1/team/t1/agreement',
    ],
  ])('leads to the working agreement of the team from %s', async (type, message, owner, href) => {
    setup([{ ...invite, type, referenceId: 't1', data: { name: 'Apollo', teamId: 't1', ...owner } }]);
    await expect.element(page.getByTestId('user-notifications-dot')).toBeInTheDocument();
    await page.getByTestId('user-notifications').click();

    await expect.element(page.getByRole('link', { name: message })).toHaveAttribute('href', href);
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

describe('support ticket notifications', () => {
  it.each([
    ['SUPPORT_TICKET_NEW', "New support ticket from 'Ada'"],
    ['SUPPORT_TICKET_ASSIGNED', "A support ticket from 'Ada' has been assigned to you"],
  ])('offers to view the ticket of a %s notification', async (type, message) => {
    setup([{ ...invite, type, referenceId: 's1', data: { name: 'Ada' } }], 'ADMIN');
    await expect.element(page.getByTestId('user-notifications-dot')).toBeInTheDocument();
    await page.getByTestId('user-notifications').click();

    await expect.element(page.getByText(message)).toBeVisible();
    await expect
      .element(page.getByRole('link', { name: 'View Ticket: Ada' }))
      .toHaveAttribute('href', '/admin/support-tickets/s1');
  });
});
