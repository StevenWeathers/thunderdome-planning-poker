import { beforeEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';

import Admin from './Admin.svelte';
import { user } from '../../stores';

// switched by a test, and back before the next
const features = vi.hoisted(() => ({ off: false }));

vi.mock('../../config', async importOriginal => {
  const config = await importOriginal<typeof import('../../config')>();
  const on = (value: boolean) => ({ enumerable: true, get: () => !features.off && value });
  return {
    ...config,
    AppConfig: Object.defineProperties(
      { ...config.AppConfig, OrganizationsEnabled: true, SubscriptionsEnabled: false, FeatureStoryboard: false },
      {
        AllowGuests: on(true),
        FeaturePoker: on(true),
        FeatureRetro: on(true),
        FeatureSprintReview: on(true),
        FeatureProject: on(true),
        FeatureWiki: on(true),
      },
    ),
  };
});

const overview = {
  registeredUserCount: 1234,
  unregisteredUserCount: 56,
  organizationCount: 7,
  teamCount: 8,
  projectCount: 9,
  activeSubscriptionCount: 3,
  openSupportTicketCount: 0,
  active: {
    poker: { sessions: 2, users: 5 },
    retro: { sessions: 1, users: 1 },
    sprintReview: { sessions: 4, users: 3 },
    storyboard: { sessions: 9, users: 9 },
  },
};

const job = {
  enabled: true,
  disabledReason: '',
  lastError: '',
  lastErrorAt: null,
  lastStartedAt: '2026-12-21T10:00:00Z',
  lastFinishedAt: '2026-12-21T10:00:05Z',
  late: false,
};

const quiet = {
  overview,
  delivery: { smtpEnabled: true, queues: [{ queue: 'invite', pending: 4, failed: 0 }] },
  system: { smtpEnabled: true, jobRunsRead: true, jobs: [{ ...job, name: 'daily_stats' }] },
  storage: { nearLimitCount: 0 },
};

type Source = keyof typeof quiet;

const sources: Record<string, Source> = {
  '/api/admin/stats/overview': 'overview',
  '/api/admin/delivery': 'delivery',
  '/api/admin/system': 'system',
  '/api/admin/storage/limits?limit=1': 'storage',
};

function setup(data: Partial<Record<Source, unknown>> = {}, failing: Source[] = []) {
  const state = { data: { ...quiet, ...data }, failing };
  const xfetch = vi.fn((url: string) => {
    const source = sources[url];
    if (state.failing.includes(source)) return Promise.reject([new Error('nope')]);
    const answer = state.data[source];
    return Promise.resolve({
      json: () => (source === 'storage' ? { data: [], meta: answer } : { data: answer }),
    });
  });
  render(Admin, { xfetch, notifications: { danger: vi.fn() }, router: { route: vi.fn() } } as any);

  return { xfetch, state };
}

const headline = (key: string) => page.getByTestId(`headline-${key}`);
const link = (name: RegExp) => page.getByRole('link', { name });
const allClear = () => page.getByText('Nothing needs attention.');

describe('Admin dashboard', () => {
  beforeEach(() => {
    features.off = false;
    user.create({ id: 'admin-id', name: 'Admin', rank: 'ADMIN' } as any);
  });

  it('says when nothing needs attention', async () => {
    const { xfetch } = setup();

    await expect.element(allClear()).toBeVisible();
    expect(xfetch.mock.calls.map(([url]) => url).sort()).toEqual(Object.keys(sources).sort());
  });

  it('lists what needs attention, each linking to its page', async () => {
    setup({
      overview: { ...overview, openSupportTicketCount: 2 },
      delivery: {
        smtpEnabled: false,
        queues: [
          { queue: 'invite', pending: 3, failed: 0 },
          { queue: 'webhook', pending: 6, failed: 4 },
        ],
      },
      system: {
        jobRunsRead: true,
        jobs: [
          { ...job, name: 'daily_stats', late: true },
          {
            ...job,
            name: 'invite_emails',
            lastError: 'boom',
            lastErrorAt: '2026-12-21T10:00:05Z',
          },
          // failed once, worked since
          { ...job, name: 'file_sweep', lastError: 'old', lastErrorAt: '2026-12-20T10:00:00Z' },
          { ...job, name: 'team_digests', enabled: false, late: true },
        ],
      },
      storage: { nearLimitCount: 1 },
    });

    await expect.element(link(/2 open support tickets/)).toHaveAttribute('href', '/admin/support-tickets');
    await expect.element(link(/Webhooks: 4 failed/)).toHaveAttribute('href', '/admin/delivery?queue=webhook');
    await expect.element(link(/3 emails are waiting/)).toHaveAttribute('href', '/admin/delivery?queue=invite');
    await expect.element(link(/Background job late: Daily/)).toHaveAttribute('href', '/admin/system');
    await expect.element(link(/Background job failed: Invite/)).toBeVisible();
    await expect.element(link(/1 project or wiki owner is near/)).toHaveAttribute('href', '/admin/storage');
    expect(page.getByTestId('attention').getByRole('link').elements()).toHaveLength(6);
    expect(allClear().query()).toBeNull();
  });

  it('names a check that fails rather than saying all is well', async () => {
    setup({ system: { ...quiet.system, jobRunsRead: false } }, ['storage']);

    await expect.element(page.getByText("Couldn't check storage limits.")).toBeVisible();
    await expect.element(page.getByText("Couldn't check background jobs.")).toBeVisible();
    await expect.element(headline('teamCount')).toBeVisible();
    expect(allClear().query()).toBeNull();
  });

  it('leads with what is active now, by feature, leaving out features that are off', async () => {
    setup();

    const active = headline('active');
    await expect.element(active).toHaveTextContent(/7\s*sessions/);
    await expect.element(active).toHaveTextContent(/9 people connected/);
    await expect.element(active).toHaveTextContent(/Planning Poker: 2 sessions, 5 people/);
    await expect.element(active).toHaveTextContent(/Retrospectives: 1 session, 1 person/);
    await expect.element(active).toHaveTextContent(/Sprint Reviews: 4 sessions, 3 people/);
    await expect.element(active).not.toHaveTextContent(/Story Mapping/);
    await expect.element(headline('registeredUserCount')).toHaveTextContent(/1,234/);
    await expect.element(headline('registeredUserCount')).toHaveTextContent(/56 guests/);
    await expect.element(headline('organizationCount')).toHaveTextContent(/7/);
    await expect.element(headline('projectCount')).toHaveTextContent(/9/);
    expect(headline('activeSubscriptionCount').query()).toBeNull();
  });

  it('says nothing of what is turned off', async () => {
    features.off = true;
    setup({ storage: { nearLimitCount: 4 } });

    await expect.element(allClear()).toBeVisible();
    await expect.element(headline('registeredUserCount')).not.toHaveTextContent(/guest/);
    expect(headline('active').query()).toBeNull();
    expect(headline('projectCount').query()).toBeNull();
  });

  it('reads everything again when refreshed, and only then', async () => {
    const { xfetch, state } = setup({}, ['overview']);

    await expect.element(page.getByText('The headline numbers could not be read.')).toBeVisible();
    await expect.element(page.getByText("Couldn't check support tickets.")).toBeVisible();
    expect(xfetch).toHaveBeenCalledTimes(4);

    state.failing = [];
    await page.getByRole('button', { name: 'Refresh' }).click();

    await expect.element(headline('teamCount')).toHaveTextContent(/8/);
    await expect.element(allClear()).toBeVisible();
    expect(xfetch).toHaveBeenCalledTimes(8);
  });
});
