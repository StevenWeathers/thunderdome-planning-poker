import { describe, it, expect, vi, beforeEach } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import TeamCheckin from './TeamCheckin.svelte';
import { user } from '../../stores';

vi.mock('../../lib/sockette', () => ({
  default: class {
    close() {}
    send() {}
  },
}));

const checkin = (id: string, name: string, extra: object = {}) => ({
  id,
  user: { id: 'u-' + id, name, avatar: 'identicon', gravatarHash: '' },
  yesterday: '<p>' + name + ' yesterday</p>',
  today: '',
  blockers: '',
  discuss: '',
  goalsMet: true,
  comments: [],
  workItems: [],
  ...extra,
});

const checkins = [
  checkin('1', 'Quiet Quinn'),
  checkin('2', 'Missed Morgan', { goalsMet: false }),
  checkin('3', 'Blocked Blake', { blockers: '<p>Waiting on <b>keys</b></p>' }),
];

function renderPage() {
  const xfetch = vi.fn().mockImplementation((url: string) => {
    let body: any = { data: [], meta: { count: 0 } };
    if (url === '/api/teams/team-1') {
      body = { data: { team: { id: 'team-1', name: 'Squad' }, teamRole: 'MEMBER' } };
    }
    if (url.startsWith('/api/teams/team-1/checkins?')) {
      body = { data: checkins };
    }

    return Promise.resolve(new Response(JSON.stringify(body)));
  });

  return render(TeamCheckin, {
    xfetch,
    router: { route: vi.fn() },
    notifications: { danger: vi.fn(), success: vi.fn() } as any,
    teamId: 'team-1',
  });
}

const rows = () => page.getByTestId('checkin-row');
const showTable = () => page.getByRole('button', { name: 'Table', exact: true }).click();

describe('TeamCheckin table view', () => {
  beforeEach(() => {
    localStorage.clear();
    user.create({ id: 'user-1', name: 'Thor', rank: 'REGISTERED' } as any);
  });

  it('starts as cards and remembers the table', async () => {
    const first = renderPage();
    await expect.element(page.getByTestId('checkin').first()).toBeVisible();
    expect(rows().query()).toBeNull();

    await showTable();
    await expect.element(rows().first()).toBeVisible();
    first.unmount();

    renderPage();
    await expect.element(rows().first()).toBeVisible();
    expect(page.getByTestId('checkin').query()).toBeNull();
  });

  it('lists what to discuss first and collapses those with nothing to raise', async () => {
    renderPage();
    await showTable();

    await expect.element(rows().nth(0)).toHaveTextContent('Blocked Blake');
    await expect.element(rows().nth(0)).toHaveTextContent('Waiting on keys');
    await expect.element(rows().nth(1)).toHaveTextContent('Missed Morgan');
    expect(rows().elements()).toHaveLength(2);
    await expect.element(page.getByTestId('checkin-quiet')).toHaveTextContent('Nothing to raise (1): Quiet Quinn');

    await page.getByTestId('checkin-quiet').click();
    await expect.element(rows().nth(2)).toHaveTextContent('Quiet Quinn');
  });

  it('expands a row into the whole check-in', async () => {
    renderPage();
    await showTable();

    await page.getByRole('button', { name: 'Blocked Blake' }).click();

    await expect.element(page.getByTestId('checkin-yesterday')).toHaveTextContent('Blocked Blake yesterday');
    await expect.element(page.getByTestId('checkin-comments-toggle')).toBeVisible();
    await expect.element(page.getByTestId('checkin-park-blockers')).toBeVisible();
  });

  it('is moved through and expanded from the keyboard', async () => {
    renderPage();
    await showTable();
    await expect.element(rows().first()).toBeVisible();

    (rows().first().element() as HTMLElement).focus();
    await userEvent.keyboard('{Enter}');

    await expect.element(page.getByTestId('checkin-yesterday')).toBeVisible();
    expect(document.querySelectorAll('[data-checkin-stop] [data-checkin-stop]')).toHaveLength(0);
  });

  it('opens comments from a collapsed row with the key for it', async () => {
    renderPage();
    await showTable();
    await expect.element(rows().first()).toBeVisible();

    (rows().first().element() as HTMLElement).focus();
    await userEvent.keyboard('m');

    await expect.element(page.getByRole('dialog')).toBeVisible();
  });
});
