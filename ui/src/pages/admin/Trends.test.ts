import { beforeEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';

import Trends from './Trends.svelte';
import { user } from '../../stores';
import { daysThrough } from '../../components/admin/trends/series';

vi.mock('../../config', async importOriginal => {
  const config = await importOriginal<typeof import('../../config')>();
  return {
    ...config,
    AppConfig: {
      ...config.AppConfig,
      OrganizationsEnabled: true,
      FeaturePoker: true,
      FeatureRetro: false,
      FeatureStoryboard: true,
      FeatureProject: false,
      FeatureWiki: false,
    },
  };
});

const [twoDaysAgo, yesterday, today] = daysThrough(new Date(), 3);
const stat = (day: string, metric: string, value: number, estimated = false) => ({ day, metric, value, estimated });

const recorded = [
  stat(twoDaysAgo, 'users_registered_new', 7, true),
  stat(today, 'users_registered_new', 4),
  stat(today, 'users_guest_new', 2),
  stat(today, 'active_users_1d', 12),
];

function setup(stats: unknown[] | 'fail' = recorded) {
  const xfetch = vi.fn((_url: string) =>
    stats === 'fail'
      ? Promise.reject([new Error('boom'), { status: 500 }])
      : Promise.resolve({ json: () => Promise.resolve({ data: stats }) }),
  );
  const notifications = { danger: vi.fn(), success: vi.fn() };
  const router = { route: vi.fn() };

  render(Trends, { xfetch, router, notifications } as any);

  return { xfetch, notifications, router };
}

const lastQuery = (xfetch: ReturnType<typeof setup>['xfetch']) =>
  new URL(xfetch.mock.calls.at(-1)![0], 'http://localhost').searchParams;

describe('Admin trends page', () => {
  beforeEach(() => {
    user.create({ id: 'admin-id', name: 'Admin', rank: 'ADMIN' } as any);
  });

  it('asks for the last 30 days of the features that are on, and another range when picked', async () => {
    const { xfetch } = setup();
    await expect.poll(() => xfetch.mock.calls.length).toBe(1);

    expect(lastQuery(xfetch).get('from')).toBe(daysThrough(new Date(), 30)[0]);
    expect(lastQuery(xfetch).get('to')).toBe(today);
    expect(lastQuery(xfetch).get('metrics')!.split(',')).toEqual([
      'users_registered_new',
      'users_guest_new',
      'active_users_1d',
      'active_users_7d',
      'active_users_30d',
      'organizations_new',
      'teams_new',
      'games_new',
      'storyboards_new',
    ]);

    await page.getByRole('button', { name: '365 days' }).click();

    await expect.poll(() => lastQuery(xfetch).get('from')).toBe(daysThrough(new Date(), 365)[0]);
    await expect.element(page.getByRole('button', { name: '365 days' })).toHaveAttribute('aria-pressed', 'true');
  });

  it('charts sign-ups, active users and new items, leaving out turned off features', async () => {
    setup();

    await expect.element(page.getByRole('img', { name: 'Sign-ups' })).toBeInTheDocument();
    await expect.element(page.getByRole('img', { name: 'Active registered users' })).toBeInTheDocument();
    await expect.element(page.getByRole('img', { name: 'New games' })).toBeInTheDocument();
    expect(page.getByRole('img', { name: 'New retros' }).query()).toBeNull();
    expect(page.getByRole('img', { name: 'New work items' }).query()).toBeNull();
    expect(page.getByRole('img', { name: 'New wiki pages' }).query()).toBeNull();
  });

  it('gives the figures as a table that marks estimates and gaps', async () => {
    setup();
    await expect.element(page.getByTestId('trend-signups')).toBeInTheDocument();

    const rows = [...page.getByTestId('trend-signups').element().querySelectorAll('tbody tr')].map(row =>
      [...row.querySelectorAll('td')].map(cell => cell.textContent!.trim()),
    );

    // newest first
    expect(rows).toHaveLength(30);
    expect(rows[0].slice(1)).toEqual(['4', '2']);
    // nothing was made, going by the records that still existed
    expect(rows[1].slice(1)).toEqual(['0 (estimated)', '0 (estimated)']);
    expect(rows[2].slice(1)).toEqual(['7 (estimated)', '0 (estimated)']);
    expect(rows[3].slice(1)).toEqual(['No data', 'No data']);
    expect(yesterday).toBeDefined();
  });

  it('draws estimates apart from what was recorded', async () => {
    setup();
    await expect.element(page.getByTestId('trend-signups')).toBeInTheDocument();

    const chart = page.getByTestId('trend-signups').element();
    expect(chart.querySelectorAll('polyline[stroke-dasharray]').length).toBeGreaterThan(0);
    expect(chart.querySelectorAll('[data-estimated="true"]').length).toBeGreaterThan(0);
  });

  it('says when there is too little to show a trend', async () => {
    setup([stat(today, 'users_registered_new', 1)]);

    await expect.element(page.getByTestId('trends-empty')).toBeInTheDocument();
    expect(page.getByRole('img', { name: 'Sign-ups' }).query()).toBeNull();
  });

  it('says when the trends cannot be read', async () => {
    const { notifications } = setup('fail');

    await expect.poll(() => notifications.danger.mock.calls.length).toBe(1);
    expect(page.getByTestId('trends-empty').query()).toBeNull();
  });

  it('is only for admins', () => {
    user.create({ id: 'user-id', name: 'User', rank: 'REGISTERED' } as any);
    const { router, xfetch } = setup();

    expect(router.route).toHaveBeenCalled();
    expect(xfetch).not.toHaveBeenCalled();
  });
});
