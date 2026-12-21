import { describe, it, expect, vi, beforeEach } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import TeamCheckin from './TeamCheckin.svelte';
import { user } from '../../stores';
import { AppConfig } from '../../config';
import { getTimezoneName } from '../../dateUtils';

vi.mock('../../lib/sockette', () => ({
  default: class {
    close() {}
    send() {}
  },
}));

// a zone the test browser is unlikely to be in
const teamTimezone = 'Pacific/Chatham';

function renderPage(
  teamRole: string,
  checkinTimezone?: string,
  members: unknown[] = [],
  checkins: unknown[] = [],
  away: object = {},
) {
  const xfetch = vi.fn().mockImplementation((url: string) => {
    let body: any = { data: [], meta: { count: 0 } };
    if (url === '/api/teams/team-1') {
      body = { data: { team: { id: 'team-1', name: 'Squad', checkinTimezone }, teamRole } };
    }

    if (url.startsWith('/api/teams/team-1/checkins?')) {
      body = { data: checkins };
    }

    for (const [path, data] of Object.entries(away)) {
      if (url === `/api/teams/team-1/${path}` || url.startsWith(`/api/teams/team-1/${path}?`)) {
        body = { data };
      }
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

describe('TeamCheckin page people who are out', () => {
  beforeEach(() => {
    // availability is part of Projects
    (AppConfig as any).FeatureProject = true;
    user.create({ id: 'user-1', name: 'Thor', rank: 'REGISTERED' } as any);
  });

  const everyDay = [0, 1, 2, 3, 4, 5, 6];
  const member = (id: string, name: string) => ({ id, name, role: 'MEMBER' });
  const members = [member('user-1', 'Thor'), member('user-2', 'Loki'), member('user-3', 'Odin')];
  const checkinBy = (id: string) => ({
    id: `checkin-${id}`,
    user: { id, name: id },
    yesterday: '',
    today: '',
    blockers: '',
    discuss: '',
    goalsMet: true,
    comments: [],
    workItems: [],
  });
  const always = { startDate: '2000-01-01', endDate: '2100-01-01' };
  const works = (id: string, workingDays = everyDay) => ({ user: { id }, workingDays });

  function render_(away: object, checkins: unknown[] = []) {
    return renderPage('MEMBER', undefined, members, checkins, away);
  }

  it('lists those on time off or not working the day, and does not wait on them', async () => {
    render_({
      availability: [works('user-1'), works('user-2', []), works('user-3')],
      'time-off': [{ user: { id: 'user-3' }, ...always }],
    });

    const out = page.getByTestId('checkin-out');
    await expect.element(out).toHaveTextContent('Loki');
    await expect.element(out).toHaveTextContent('Odin');
    await expect.element(out).not.toHaveTextContent('Thor');
    await expect.element(page.getByText('0 / 1').first()).toBeVisible();
  });

  it('counts someone who checks in anyway as usual', async () => {
    render_({ availability: members.map(m => works(m.id)), 'time-off': [{ user: { id: 'user-2' }, ...always }] }, [
      checkinBy('user-2'),
    ]);

    await expect.element(page.getByText('1 / 3').first()).toBeVisible();
    expect(page.getByTestId('checkin-out').query()).toBeNull();
  });

  it('shows no one as out where Projects are off', async () => {
    (AppConfig as any).FeatureProject = false;
    render_({ availability: members.map(m => works(m.id, [])) });

    await expect.element(page.getByText('0 / 3').first()).toBeVisible();
    expect(page.getByTestId('checkin-out').query()).toBeNull();
  });

  it('has everyone out on a holiday', async () => {
    const today = new Intl.DateTimeFormat('en-CA', { timeZone: getTimezoneName() }).format(new Date());
    render_({ availability: members.map(m => works(m.id)), holidays: [{ date: today }] });

    await expect.element(page.getByTestId('checkin-out')).toHaveTextContent('Thor');
    await expect.element(page.getByText('0 / 0').first()).toBeVisible();
  });
});

describe('TeamCheckin page guide', () => {
  beforeEach(() => {
    user.create({ id: 'user-1', name: 'Thor', rank: 'REGISTERED' } as any);
  });

  it('links to the Daily Standup guide', async () => {
    renderPage('MEMBER');

    await expect
      .element(page.getByRole('link', { name: 'New to the daily standup? Read the guide' }))
      .toHaveAttribute('href', '/guides/daily-standup');
  });
});
