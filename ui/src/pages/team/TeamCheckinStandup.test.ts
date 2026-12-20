import { describe, it, expect, vi, beforeEach } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import TeamCheckin from './TeamCheckin.svelte';
import { user } from '../../stores';

const socket = vi.hoisted(() => ({ send: (_type: string) => {} }));
vi.mock('../../lib/sockette', () => ({
  default: class {
    constructor(_url: string, options: { onmessage: (event: { data: string }) => void }) {
      socket.send = type => options.onmessage({ data: JSON.stringify({ type }) });
    }
    close() {}
    send() {}
  },
}));

const member = (id: string, name: string) => ({ id, name, role: 'MEMBER', avatar: 'identicon', gravatarHash: '' });
const members = [member('a', 'Absent Ada'), member('q', 'Quiet Quinn'), member('b', 'Blocked Blake')];
const checkin = (user: object, blockers = '') => ({
  id: 'c-' + (user as { id: string }).id,
  user,
  yesterday: '',
  today: '',
  blockers,
  discuss: '',
  goalsMet: true,
  comments: [],
  workItems: [],
});

function renderPage() {
  let standup: object | null = null;
  const xfetch = vi.fn().mockImplementation((url: string, options?: { method?: string; body?: any }) => {
    let body: any = { data: [], meta: { count: 3 } };
    if (url === '/api/teams/team-1') {
      body = { data: { team: { id: 'team-1', name: 'Squad' }, teamRole: 'MEMBER' } };
    } else if (url.startsWith('/api/teams/team-1/users')) {
      body = { data: members, meta: { count: 3 } };
    } else if (url.startsWith('/api/teams/team-1/checkins?')) {
      body = { data: [checkin(members[1]), checkin(members[2], '<p>Keys</p>')] };
    } else if (url === '/api/teams/team-1/standup') {
      if (options?.method === 'POST') {
        standup = { ...options.body, position: 0, elapsedSeconds: 0 };
      }
      body = { data: standup };
    }

    return Promise.resolve(new Response(JSON.stringify(body)));
  });

  render(TeamCheckin, {
    xfetch,
    router: { route: vi.fn() },
    notifications: { danger: vi.fn(), success: vi.fn() } as any,
    teamId: 'team-1',
  });

  return { xfetch, end: () => (standup = null) };
}

describe('TeamCheckin stand-up', () => {
  beforeEach(() => {
    localStorage.clear();
    user.create({ id: 'q', name: 'Quiet Quinn', rank: 'REGISTERED' } as any);
  });

  it('takes the blocked first, lets a person leave and join, and ends when told', async () => {
    const { xfetch, end } = renderPage();

    await expect.element(page.getByTestId('standup-start')).toBeEnabled();
    await page.getByTestId('standup-start').click();
    await page.getByTestId('standup-begin').click();

    await expect.element(page.getByTestId('standup-person')).toHaveTextContent('Blocked Blake');
    expect(xfetch).toHaveBeenCalledWith('/api/teams/team-1/standup', {
      method: 'POST',
      body: expect.objectContaining({ userIds: ['b', 'q', 'a'], timerSeconds: 120 }),
    });

    await page.getByTestId('standup-leave').click();
    expect(page.getByTestId('standup').query()).toBeNull();
    await page.getByTestId('standup-join').click();
    await expect.element(page.getByTestId('standup')).toBeVisible();

    end();
    socket.send('standup_updated');
    await expect.element(page.getByTestId('standup-start')).toBeVisible();
    expect(page.getByTestId('standup').query()).toBeNull();
  });
});
