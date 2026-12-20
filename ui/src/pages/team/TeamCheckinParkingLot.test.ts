import { describe, it, expect, vi, beforeEach } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import TeamCheckin from './TeamCheckin.svelte';
import { user } from '../../stores';

vi.mock('../../lib/sockette', () => ({
  default: class {
    close() {}
    send() {}
  },
}));

const checkin = {
  id: 'checkin-1',
  user: { id: 'user-2', name: 'Robin', avatar: 'identicon', gravatarHash: 'x', role: 'MEMBER' },
  yesterday: '<p>did things</p>',
  today: '<p>doing things</p>',
  blockers: '<p>Waiting on the <strong>vendor</strong></p>',
  discuss: '<p>Rethink the release train</p>',
  goalsMet: true,
  checkinDate: '2027-02-08',
  comments: [],
  workItems: [],
};

function renderPage(teamRole: string, shown: object = checkin, refuseLinks = false) {
  const xfetch = vi.fn().mockImplementation((url: string, options?: any) => {
    let body: any = { data: [], meta: { count: 0 } };
    if (url === '/api/teams/team-1') {
      body = { data: { team: { id: 'team-1', name: 'Squad' }, teamRole } };
    } else if (url.includes('/checkins?')) {
      body = { data: [shown], meta: { count: 1 } };
    } else if (refuseLinks && options?.body?.workItemId) {
      return Promise.reject(['', new Response('{}', { status: 400 })]);
    } else if (options?.method === 'POST') {
      body = { data: {} };
    }

    return Promise.resolve(new Response(JSON.stringify(body)));
  });
  const notifications = { danger: vi.fn(), success: vi.fn(), warning: vi.fn() };

  render(TeamCheckin, { xfetch, router: { route: vi.fn() }, notifications: notifications as any, teamId: 'team-1' });

  return { xfetch, notifications };
}

describe('TeamCheckin parking lot', () => {
  beforeEach(() => {
    user.create({ id: 'user-1', name: 'Thor', rank: 'REGISTERED' } as any);
  });

  it('shows the parking lot to the team', async () => {
    const { xfetch } = renderPage('MEMBER');

    await expect.element(page.getByTestId('parking-lot')).toBeVisible();
    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledWith('/api/teams/team-1/parking-lot'));
  });

  it('parks what is written under discuss, as medium severity, tied to the check-in', async () => {
    const { xfetch, notifications } = renderPage('MEMBER');

    await page.getByTestId('checkin-park-discuss').click();

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/teams/team-1/parking-lot', {
        method: 'POST',
        body: {
          title: 'Rethink the release train',
          description: '<p>Rethink the release train</p>',
          severity: 'medium',
          checkinId: 'checkin-1',
        },
      }),
    );
    await vi.waitFor(() => expect(notifications.success).toHaveBeenCalledWith('Parked in the parking lot.'));
  });

  it('parks the blockers as high severity, with their text as the title', async () => {
    const { xfetch } = renderPage('MEMBER');

    await page.getByTestId('checkin-park-blockers').click();

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/teams/team-1/parking-lot', {
        method: 'POST',
        body: {
          title: 'Waiting on the vendor',
          description: '<p>Waiting on the <strong>vendor</strong></p>',
          severity: 'high',
          checkinId: 'checkin-1',
        },
      }),
    );
  });

  it('does not offer parking to a viewer', async () => {
    renderPage('VIEWER');

    await expect.element(page.getByTestId('checkin')).toBeVisible();
    expect(page.getByTestId('checkin-park-discuss').query()).toBeNull();
    expect(page.getByTestId('parking-lot-add-form').query()).toBeNull();
  });
});

describe('TeamCheckin parking blockers with work items', () => {
  beforeEach(() => {
    user.create({ id: 'user-1', name: 'Thor', rank: 'REGISTERED' } as any);
  });

  const named = (id: string, itemKey: string, title: string, restricted = false) => ({
    field: 'blockers',
    item: { id, itemKey, title, projectId: 'p1', status: {}, archived: false, restricted },
  });
  const blockedBy = (blockers: string, ...workItems: object[]) => ({ ...checkin, blockers, discuss: '', workItems });
  const parked = (xfetch: ReturnType<typeof vi.fn>) =>
    xfetch.mock.calls.filter(([, options]) => options?.method === 'POST').map(([, options]) => options.body);

  it('links the only one, and names it by key alone when nothing is written', async () => {
    const { xfetch } = renderPage(
      'MEMBER',
      blockedBy('', named('i1', 'APP-1', 'Secret plans'), named('', 'SEC-9', '', true)),
    );

    await page.getByTestId('checkin-park-blockers').click();

    await vi.waitFor(() =>
      expect(parked(xfetch)).toEqual([
        { title: 'Blocked on APP-1', description: '', severity: 'high', checkinId: 'checkin-1', workItemId: 'i1' },
      ]),
    );
  });

  it('asks which one when several are named', async () => {
    const { xfetch } = renderPage(
      'MEMBER',
      blockedBy('<p>Both stuck</p>', named('i1', 'APP-1', 'First'), named('i2', 'APP-2', 'Second')),
    );

    await page.getByTestId('checkin-park-blockers').click();
    expect(parked(xfetch)).toEqual([]);
    await page.getByTestId('checkin-park-choices').getByRole('button', { name: /APP-2/ }).click();

    await vi.waitFor(() =>
      expect(parked(xfetch)).toEqual([expect.objectContaining({ title: 'Both stuck', workItemId: 'i2' })]),
    );
    expect(page.getByTestId('checkin-park-choices').query()).toBeNull();
  });

  it('parks without an item that is refused, and says so', async () => {
    const { xfetch, notifications } = renderPage(
      'MEMBER',
      blockedBy('<p>Stuck</p>', named('i1', 'APP-1', 'Old')),
      true,
    );

    await page.getByTestId('checkin-park-blockers').click();

    await vi.waitFor(() => expect(notifications.warning).toHaveBeenCalled());
    expect(parked(xfetch).map(body => body.workItemId)).toEqual(['i1', undefined]);
    expect(notifications.danger).not.toHaveBeenCalled();
  });

  it('is not offered when the only item named is one the person cannot open', async () => {
    renderPage('MEMBER', blockedBy('', named('', 'SEC-9', '', true)));

    await expect.element(page.getByTestId('checkin')).toBeVisible();
    expect(page.getByTestId('checkin-park-blockers').query()).toBeNull();
  });
});
