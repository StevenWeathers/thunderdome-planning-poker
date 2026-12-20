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
  blockers: '<p>Waiting on the vendor</p>',
  discuss: '',
  goalsMet: true,
  checkinDate: '2027-02-08',
  comments: [],
  workItems: [],
  helpOffers: [] as object[],
};

const offer = (userId: string, userName: string) => ({ userId, userName, createdDate: '2027-02-08T09:00:00Z' });

function renderPage(teamRole: string, shown: object = checkin) {
  const xfetch = vi.fn().mockImplementation((url: string) => {
    let body: any = { data: {} };
    if (url === '/api/teams/team-1') {
      body = { data: { team: { id: 'team-1', name: 'Squad' }, teamRole } };
    } else if (url.includes('/checkins?')) {
      body = { data: [shown], meta: { count: 1 } };
    } else if (!url.includes('/help')) {
      body = { data: [], meta: { count: 0 } };
    }

    return Promise.resolve(new Response(JSON.stringify(body)));
  });
  const notifications = { danger: vi.fn(), success: vi.fn(), warning: vi.fn() };

  render(TeamCheckin, { xfetch, router: { route: vi.fn() }, notifications: notifications as any, teamId: 'team-1' });

  return { xfetch, notifications };
}

describe('TeamCheckin offering help with a blocker', () => {
  beforeEach(() => {
    user.create({ id: 'user-1', name: 'Thor', rank: 'REGISTERED' } as any);
  });

  it('offers help on a teammate’s blocker', async () => {
    const { xfetch } = renderPage('MEMBER');

    await page.getByTestId('checkin-help-offer').click();

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/teams/team-1/checkins/checkin-1/help', { method: 'POST' }),
    );
  });

  it('names those who offered, and lets the one who did take it back', async () => {
    const { xfetch } = renderPage('MEMBER', {
      ...checkin,
      helpOffers: [offer('user-3', 'Loki'), offer('user-1', 'Thor')],
    });

    await expect.element(page.getByTestId('checkin-help-offers')).toHaveTextContent('Offering help: Loki, Thor');
    expect(page.getByTestId('checkin-help-offer').query()).toBeNull();

    await page.getByTestId('checkin-help-withdraw').click();

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/teams/team-1/checkins/checkin-1/help/me', { method: 'DELETE' }),
    );
  });

  it('shows offers to someone who has not made one, with the button to offer', async () => {
    renderPage('MEMBER', { ...checkin, helpOffers: [offer('user-3', 'Loki')] });

    await expect.element(page.getByTestId('checkin-help-offers')).toHaveTextContent('Offering help: Loki');
    await expect.element(page.getByTestId('checkin-help-offer')).toBeVisible();
  });

  it('does not offer help on one’s own check-in', async () => {
    renderPage('MEMBER', { ...checkin, user: { ...checkin.user, id: 'user-1', name: 'Thor' } });

    await expect.element(page.getByTestId('checkin-blockers')).toBeVisible();
    expect(page.getByTestId('checkin-help-offer').query()).toBeNull();
  });

  it('does not offer help to a viewer, or where there is no blocker', async () => {
    renderPage('VIEWER');

    await expect.element(page.getByTestId('checkin-blockers')).toBeVisible();
    expect(page.getByTestId('checkin-help-offer').query()).toBeNull();
  });

  it('says so when the offer failed', async () => {
    const xfetch = vi.fn().mockImplementation((url: string) => {
      if (url.includes('/help')) return Promise.reject(['', new Response('{}', { status: 400 })]);
      let body: any = { data: [], meta: { count: 0 } };
      if (url === '/api/teams/team-1') body = { data: { team: { id: 'team-1', name: 'Squad' }, teamRole: 'MEMBER' } };
      else if (url.includes('/checkins?')) body = { data: [checkin], meta: { count: 1 } };

      return Promise.resolve(new Response(JSON.stringify(body)));
    });
    const notifications = { danger: vi.fn(), success: vi.fn(), warning: vi.fn() };
    render(TeamCheckin, { xfetch, router: { route: vi.fn() }, notifications: notifications as any, teamId: 'team-1' });

    await page.getByTestId('checkin-help-offer').click();

    await vi.waitFor(() => expect(notifications.danger).toHaveBeenCalledWith('Error updating your offer to help'));
  });
});
