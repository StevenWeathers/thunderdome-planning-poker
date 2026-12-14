import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { get } from 'svelte/store';
import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';

import TeamCheckin from './TeamCheckin.svelte';
import { user } from '../../stores';
import { pageActions, setSingleKeys, showShortcutHelp } from '../../components/work/shortcuts';
import { formatDayForInput, getTimezoneName, subtractDays } from '../../dateUtils';

vi.mock('../../lib/sockette', () => ({
  default: class {
    close() {}
    send() {}
  },
}));

const checkin = (id: string, userId: string, blockers = '') => ({
  id,
  user: { id: userId, name: userId, avatar: '', gravatarHash: '' },
  yesterday: `<p>yesterday of ${userId}</p>`,
  today: `<p>today of ${userId}</p>`,
  blockers,
  discuss: '',
  goalsMet: true,
  comments: [],
  workItems: [],
});

const all = [checkin('a', 'user-1'), checkin('b', 'user-2'), checkin('c', 'user-3', '<p>stuck</p>')];

function renderPage(teamRole = 'MEMBER', checkins = all) {
  const xfetch = vi.fn().mockImplementation((url: string) => {
    let body: any = { data: [], meta: { count: 0 } };
    if (url === '/api/teams/team-1') {
      body = { data: { team: { id: 'team-1', name: 'Squad' }, teamRole } };
    } else if (url.startsWith('/api/teams/team-1/checkins?')) {
      body = { data: checkins };
    } else if (url.startsWith('/api/teams/team-1/users')) {
      // with members the gauges hold their popovers of who is who, which are dialogs kept out of sight
      body = {
        data: [{ id: 'user-1', name: 'Thor', avatar: '', gravatarHash: '', role: 'MEMBER' }],
        meta: { count: 1 },
      };
    }

    return Promise.resolve(new Response(JSON.stringify(body)));
  });

  const view = render(TeamCheckin, {
    xfetch: xfetch as any,
    router: { route: vi.fn() },
    notifications: { danger: vi.fn(), success: vi.fn(), warning: vi.fn() } as any,
    teamId: 'team-1',
  });
  const urls = () => xfetch.mock.calls.map(([url]) => url as string);

  return { ...view, urls };
}

const today = () => formatDayForInput(new Date(), getTimezoneName());
const yesterday = () => formatDayForInput(subtractDays(new Date(), 1), getTimezoneName());
const press = (keys: string) => userEvent.keyboard(keys);
const loaded = async () => {
  await expect.element(page.getByTestId('checkin').first()).toBeVisible();
  await vi.waitFor(() => expect(document.querySelector('[id^="gauge-details-"]')).not.toBeNull());
};
const focusedName = () =>
  document.activeElement?.matches('[data-checkin-stop]')
    ? document.activeElement.querySelector('[data-testid="checkin-username"]')?.textContent?.trim()
    : undefined;
// not the gauges' popovers, which open wherever an earlier test left the pointer
const dialog = () => document.querySelector('[role="dialog"]:not([data-popover])');
const dialogSays = (text: string) => vi.waitFor(() => expect(dialog()?.textContent).toContain(text));
const dayAsked = (urls: string[]) =>
  urls
    .filter(url => url.includes('/checkins?date='))
    .at(-1)
    ?.match(/date=([\d-]+)/)?.[1];

beforeEach(() => {
  user.create({ id: 'user-1', name: 'Thor', rank: 'REGISTERED', locale: 'en' } as any);
});

afterEach(() => {
  setSingleKeys(true);
  user.delete();
});

describe('Team check-in shortcuts', () => {
  it('moves between the check-ins and opens and closes them', async () => {
    renderPage();
    await loaded();

    await press('j');
    expect(focusedName()).toBe('user-1');
    await press('{ArrowDown}');
    expect(focusedName()).toBe('user-2');
    // two stand in the first column, the third in the second
    await press('{ArrowRight}');
    expect(focusedName()).toBe('user-3');
    await press('{ArrowLeft}');
    expect(focusedName()).toBe('user-1');

    const toggle = (document.activeElement as HTMLElement).querySelector('[data-checkin-toggle]')!;
    expect(toggle.getAttribute('aria-expanded')).toBe('true');
    await press('{Enter}');
    await vi.waitFor(() => expect(toggle.getAttribute('aria-expanded')).toBe('false'));
  });

  it('keeps its keys while a gauge shows who is who under the pointer', async () => {
    renderPage();
    await loaded();
    await page.getByRole('button', { name: 'Participation' }).hover();
    await expect.element(page.getByRole('dialog', { name: 'Participation details' })).toBeVisible();

    await press('j');
    expect(focusedName()).toBe('user-1');
  });

  it('starts a comment on the focused check-in', async () => {
    renderPage();
    await loaded();

    await press('jm');

    await vi.waitFor(() => expect(dialog()).not.toBeNull());
    await vi.waitFor(() => expect((document.activeElement as HTMLElement).isContentEditable).toBe(true));
  });

  it('checks in', async () => {
    renderPage('MEMBER', [all[1]]);
    await loaded();

    await press('c');

    await dialogSays('Share your daily progress');
  });

  it('edits the check-in already made', async () => {
    renderPage();
    await loaded();

    await press('c');

    await dialogSays('Update your progress');
  });

  it('steps through the days, and stops at today', async () => {
    const { urls } = renderPage();
    await loaded();
    expect(dayAsked(urls())).toBe(today());

    await press(']');
    await press('[[');
    await vi.waitFor(() => expect(dayAsked(urls())).toBe(yesterday()));
    expect(urls().filter(url => url.includes('/checkins?date=')).length).toBe(2);

    await press('t');
    await vi.waitFor(() => expect(dayAsked(urls())).toBe(today()));
  });

  it('shows only what has blockers or a discussion, and opens kudos', async () => {
    renderPage();
    await loaded();

    await press('b');
    await vi.waitFor(() => expect(page.getByTestId('checkin').elements()).toHaveLength(1));

    await press('u');
    await expect.element(page.getByRole('dialog', { name: 'Team kudos' })).toBeVisible();
  });

  it('starts a parking lot item, and leaves the field with Escape', async () => {
    renderPage();
    await loaded();
    await page.getByTestId('parking-lot-toggle').click();
    (document.activeElement as HTMLElement).blur();

    await press('p');
    await vi.waitFor(() => expect(document.activeElement?.id).toBe('parking-lot-new-title'));
    await press('c');
    expect((document.activeElement as HTMLInputElement).value).toBe('c');

    await press('{Escape}');
    expect(document.activeElement).toBe(document.body);
  });

  it('offers a viewer nothing they cannot do', async () => {
    renderPage('VIEWER');
    await loaded();

    await vi.waitFor(() => expect(get(pageActions).some(action => action.id === 'checkin-check-in')).toBe(false));
    const ids = get(pageActions).map(action => action.id);
    expect(ids).not.toContain('checkin-comment');
    expect(ids).not.toContain('checkin-park');
    expect(ids).toContain('checkin-next');
    expect(ids).toContain('checkin-kudos');

    await press('cp');
    expect(dialog()).toBeNull();
  });

  it('lists the shortcuts from the key and the button, and drops them on leaving', async () => {
    const view = renderPage();
    await loaded();

    await press('?');
    expect(get(showShortcutHelp)).toBe(true);
    showShortcutHelp.set(false);
    await page.getByTestId('checkin-shortcuts').click();
    expect(get(showShortcutHelp)).toBe(true);

    view.unmount();
    expect(get(showShortcutHelp)).toBe(false);
    expect(get(pageActions)).toEqual([]);
  });

  it('leaves single keys alone when they are turned off', async () => {
    setSingleKeys(false);
    renderPage();
    await loaded();

    await press('cj?');

    expect(dialog()).toBeNull();
    expect(document.activeElement).toBe(document.body);
    expect(get(showShortcutHelp)).toBe(false);
  });
});
