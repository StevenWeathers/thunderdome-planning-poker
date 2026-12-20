import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';

import TeamCheckin from './TeamCheckin.svelte';
import { user } from '../../stores';
import { formatDayForInput, getTimezoneName, subtractDays } from '../../dateUtils';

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

const day = (ago: number) => formatDayForInput(subtractDays(new Date(), ago), getTimezoneName());

function renderPage(standup: () => object | null = () => null) {
  const xfetch = vi.fn().mockImplementation((url: string) => {
    let body: any = { data: [], meta: { count: 0 } };
    if (url === '/api/teams/team-1') {
      body = { data: { team: { id: 'team-1', name: 'Squad' }, teamRole: 'MEMBER' } };
    } else if (url === '/api/teams/team-1/standup') {
      body = { data: standup() };
    }

    return Promise.resolve(new Response(JSON.stringify(body)));
  });

  const view = render(TeamCheckin, {
    xfetch: xfetch as any,
    router: { route: vi.fn() },
    notifications: { danger: vi.fn(), success: vi.fn(), warning: vi.fn() } as any,
    teamId: 'team-1',
  });
  const asked = () =>
    xfetch.mock.calls
      .map(([url]) => url as string)
      .filter(url => url.includes('/checkins?date='))
      .map(url => url.match(/date=([\d-]+)/)?.[1]);

  return { ...view, asked, shown: () => asked().at(-1) };
}

const open = (query: string) => window.history.replaceState(null, '', `${window.location.pathname}${query}`);
const params = () => new URLSearchParams(window.location.search);
const previous = () => page.getByRole('button', { name: 'Previous day' });
const next = () => page.getByRole('button', { name: 'Next day' });

let start = '';

beforeEach(() => {
  start = window.location.pathname + window.location.search;
  user.create({ id: 'user-1', name: 'Thor', rank: 'REGISTERED', locale: 'en' } as any);
});

afterEach(() => {
  window.history.replaceState(null, '', start);
  user.delete();
});

describe('Team check-in date in the address', () => {
  it('shows the day the address names, and keeps it there', async () => {
    open(`?date=${day(3)}&other=1`);
    const { shown, asked } = renderPage();

    await vi.waitFor(() => expect(shown()).toBe(day(3)));
    expect(asked()).not.toContain(day(0));
    expect(params().get('date')).toBe(day(3));
    expect(params().get('other')).toBe('1');
  });

  it.each([
    ['nothing', ''],
    ['nonsense', '?date=soon'],
    ['a day that does not exist', '?date=2026-02-31'],
    ['a day to come', `?date=${day(-1)}`],
    ['a day before the picker goes', `?date=${day(61)}`],
  ])('shows today when the address has %s', async (_, query) => {
    open(query);
    const { shown } = renderPage();

    await vi.waitFor(() => expect(shown()).toBe(day(0)));
    expect(params().get('date')).toBeNull();
  });

  it('opens a linked check-in of any age, keeping the day but not the check-in', async () => {
    open(`?date=${day(90)}&checkin=c-1`);
    const { shown } = renderPage();

    await vi.waitFor(() => expect(shown()).toBe(day(90)));
    expect(params().get('date')).toBe(day(90));
    expect(params().get('checkin')).toBeNull();
  });

  it('steps back and forth with the buttons by the date, without adding history', async () => {
    const { shown } = renderPage();
    await vi.waitFor(() => expect(shown()).toBe(day(0)));
    const entries = window.history.length;
    await expect.element(next()).toBeDisabled();

    await previous().click();
    await vi.waitFor(() => expect(shown()).toBe(day(1)));
    expect(params().get('date')).toBe(day(1));

    await next().click();
    await vi.waitFor(() => expect(shown()).toBe(day(0)));
    expect(params().get('date')).toBe(day(0));
    expect(window.history.length).toBe(entries);
  });

  it('stops stepping back where the picker does', async () => {
    open(`?date=${day(60)}`);
    const { shown } = renderPage();
    await vi.waitFor(() => expect(shown()).toBe(day(60)));

    await expect.element(previous()).toBeDisabled();
    await expect.element(next()).toBeEnabled();
  });

  it('keeps the day chosen by the keys and the picker', async () => {
    const { shown } = renderPage();
    await vi.waitFor(() => expect(shown()).toBe(day(0)));

    await userEvent.keyboard('[[');
    await vi.waitFor(() => expect(params().get('date')).toBe(day(1)));

    const picker = document.querySelector<HTMLInputElement>('#checkindate')!;
    expect(picker.max).toBe(day(0));
    picker.value = day(5);
    picker.dispatchEvent(new Event('change', { bubbles: true }));
    await vi.waitFor(() => expect(shown()).toBe(day(5)));
    expect(params().get('date')).toBe(day(5));
  });

  it('follows the address when the browser goes elsewhere on the same page', async () => {
    open(`?date=${day(3)}`);
    const { shown } = renderPage();
    await vi.waitFor(() => expect(shown()).toBe(day(3)));

    window.history.pushState(null, '', window.location.pathname);
    window.dispatchEvent(new PopStateEvent('popstate'));
    await vi.waitFor(() => expect(shown()).toBe(day(0)));

    window.history.back();
    await vi.waitFor(() => expect(shown()).toBe(day(3)));
  });

  it('still follows a stand-up that starts after moving around the page', async () => {
    const standup = { date: day(0), userIds: ['user-1'], position: 0 };
    let running: object | null = null;
    const { shown, asked } = renderPage(() => running);
    await vi.waitFor(() => expect(shown()).toBe(day(0)));

    // as the router does for a link to the page shown
    open(`?date=${day(3)}`);
    window.dispatchEvent(new Event('replacestate'));
    await vi.waitFor(() => expect(shown()).toBe(day(3)));

    running = standup;
    const before = asked().length;
    socket.send('standup_updated');
    await vi.waitFor(() => expect(asked().slice(before)).toContain(day(0)));
    expect(params().get('date')).toBe(day(0));
  });

  it('stays on the day the address names during a stand-up of another day', async () => {
    open(`?date=${day(3)}`);
    const { shown, asked } = renderPage(() => ({ date: day(0), userIds: ['user-1'], position: 0 }));

    await expect.element(page.getByTestId('standup-banner')).toBeVisible();
    socket.send('standup_updated');
    expect(shown()).toBe(day(3));
    expect(asked()).not.toContain(day(0));

    await page.getByTestId('standup-join').click();
    await vi.waitFor(() => expect(shown()).toBe(day(0)));
    expect(params().get('date')).toBe(day(0));
  });
});
