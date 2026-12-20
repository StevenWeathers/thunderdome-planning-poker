import { describe, it, expect, vi, beforeEach } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import TeamCheckin from './TeamCheckin.svelte';
import { user } from '../../stores';
import { getTimezoneName } from '../../dateUtils';

vi.mock('../../lib/sockette', () => ({
  default: class {
    close() {}
    send() {}
  },
}));

// a zone the test browser is unlikely to be in
const teamTimezone = 'Pacific/Chatham';

function renderPage(teamRole: string, checkinTimezone?: string, members: unknown[] = [], checkins: unknown[] = []) {
  const xfetch = vi.fn().mockImplementation((url: string) => {
    let body: any = { data: [], meta: { count: 0 } };
    if (url === '/api/teams/team-1') {
      body = { data: { team: { id: 'team-1', name: 'Squad', checkinTimezone }, teamRole } };
    }

    if (url.startsWith('/api/teams/team-1/checkins?')) {
      body = { data: checkins };
    }

    if (url.startsWith('/api/teams/team-1/users')) {
      body = { data: members, meta: { count: members.length } };
    }

    return Promise.resolve(new Response(JSON.stringify(body)));
  });
  const notifications = { danger: vi.fn(), success: vi.fn() };

  render(TeamCheckin, {
    xfetch,
    router: { route: vi.fn() },
    notifications: notifications as any,
    teamId: 'team-1',
  });

  const urls = () => xfetch.mock.calls.map(([url]) => url as string);

  return { xfetch, notifications, urls };
}

describe('TeamCheckin page time zone', () => {
  beforeEach(() => {
    user.create({ id: 'user-1', name: 'Thor', rank: 'REGISTERED' } as any);
  });

  it('loads check-ins in the team time zone', async () => {
    const { urls } = renderPage('MEMBER', teamTimezone);

    await expect.element(page.getByTestId('team-timezone')).toHaveTextContent(teamTimezone);
    await vi.waitFor(() => expect(urls().some(url => url.includes(`tz=${teamTimezone}`))).toBe(true));
    expect(urls().filter(url => url.includes('tz=') && !url.includes(`tz=${teamTimezone}`))).toEqual([]);
    expect(page.getByRole('button', { name: 'Set as team default' }).query()).toBeNull();
    expect(page.getByRole('button', { name: 'Remove team default' }).query()).toBeNull();
  });

  it('uses the browser time zone when the team has none', async () => {
    const { urls } = renderPage('MEMBER');

    await vi.waitFor(() => expect(urls().some(url => url.includes(`tz=${getTimezoneName()}`))).toBe(true));
    expect(page.getByTestId('team-timezone').query()).toBeNull();
    expect(page.getByRole('button', { name: 'Set as team default' }).query()).toBeNull();
  });

  it('lets an admin set and remove the team time zone', async () => {
    const { xfetch, notifications } = renderPage('ADMIN');

    await page.getByRole('button', { name: 'Set as team default' }).click();
    expect(xfetch).toHaveBeenCalledWith('/api/teams/team-1/checkin-timezone', {
      method: 'PUT',
      body: { timeZone: getTimezoneName() },
    });
    await expect.element(page.getByTestId('team-timezone')).toHaveTextContent(getTimezoneName());

    await page.getByRole('button', { name: 'Remove team default' }).click();
    expect(xfetch).toHaveBeenCalledWith('/api/teams/team-1/checkin-timezone', {
      method: 'PUT',
      body: { timeZone: '' },
    });
    await vi.waitFor(() => expect(page.getByTestId('team-timezone').query()).toBeNull());
    expect(notifications.success).toHaveBeenCalledTimes(2);
  });
});

describe('TeamCheckin page disabled members', () => {
  beforeEach(() => {
    user.create({ id: 'user-1', name: 'Thor', rank: 'REGISTERED' } as any);
  });

  it('does not wait on them to check in', async () => {
    const member = (id: string, disabled?: boolean) => ({ id, name: id, role: 'MEMBER', disabled });

    renderPage('MEMBER', undefined, [member('user-1'), member('gone', true)]);

    await expect.element(page.getByText('0 / 1').first()).toBeVisible();
  });
});

describe('TeamCheckin page blockers named only as work items', () => {
  beforeEach(() => {
    user.create({ id: 'user-1', name: 'Thor', rank: 'REGISTERED' } as any);
  });

  it('counts them as blocked and keeps them when showing what needs discussion', async () => {
    const checkin = (id: string, name: string, workItems: unknown[]) => ({
      id,
      user: { id, name },
      yesterday: '',
      today: '',
      blockers: '',
      discuss: '',
      goalsMet: true,
      comments: [],
      workItems,
    });
    const item = { id: 'i1', itemKey: 'APP-1', title: 'Stuck', projectId: 'p1', restricted: false };

    renderPage(
      'MEMBER',
      undefined,
      [
        { id: 'user-1', name: 'Thor', role: 'MEMBER' },
        { id: 'user-2', name: 'Loki', role: 'MEMBER' },
      ],
      [checkin('user-1', 'Thor', [{ field: 'blockers', item }]), checkin('user-2', 'Loki', [])],
    );

    const names = () =>
      page
        .getByTestId('checkin-username')
        .elements()
        .map(el => el.textContent?.trim());
    await vi.waitFor(() => expect(names()).toEqual(['Thor', 'Loki']));
    await expect.element(page.getByText('1 / 2').first()).toBeVisible();

    await page.getByRole('button', { name: /requiring discussion/i }).click();
    await vi.waitFor(() => expect(names()).toEqual(['Thor']));
  });
});
