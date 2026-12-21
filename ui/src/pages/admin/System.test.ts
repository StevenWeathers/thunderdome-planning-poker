import { beforeEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';

import System from './System.svelte';
import { user } from '../../stores';

const job = {
  name: 'team_digests',
  enabled: true,
  disabledReason: '',
  lastStartedAt: '2026-12-20T10:00:00Z',
  lastFinishedAt: '2026-12-20T10:00:01Z',
  lastError: '',
  lastErrorAt: null,
  late: false,
};

const status = {
  version: '5.0.0',
  databaseReachable: true,
  migrationVersion: 20261221161511,
  websocketBus: 'redis',
  storageBackend: 's3',
  smtpEnabled: true,
  jobRunsRead: true,
  jobs: [
    job,
    {
      ...job,
      name: 'daily_stats',
      late: true,
      lastError: 'record daily stats: timeout',
      lastErrorAt: job.lastStartedAt,
    },
    { ...job, name: 'wiki_reviews', enabled: false, disabledReason: 'wiki_disabled', lastStartedAt: null },
    { ...job, name: 'a_new_job' },
  ],
};

const config = [
  {
    key: 'features',
    settings: [
      { name: 'feature.poker', value: true },
      { name: 'feature.retro', value: false },
      { name: 'feature.mcp', value: true, inactiveReason: 'external_api_disabled' },
      { name: 'feature.wiki_embed_services', value: ['youtube', 'figma'] },
    ],
  },
  {
    key: 'data_and_defaults',
    settings: [
      { name: 'config.cleanup_guests_days_old', value: 180 },
      { name: 'config.default_locale', value: '' },
    ],
  },
];

const respond = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) });

function setup({
  data = status,
  send = () => respond({ email: 'admin@example.com' }),
  getConfig = () => respond(config),
} = {}) {
  const xfetch = vi.fn((url: string, options?: { method?: string }) => {
    if (options?.method) return send();
    return url === '/api/admin/config' ? getConfig() : respond(data);
  });
  const notifications = { success: vi.fn(), danger: vi.fn() };
  render(System, { xfetch, notifications, router: { route: vi.fn() } } as any);

  return { xfetch, notifications };
}

const rejected = (code: number, error: string) => () =>
  Promise.reject([null, { status: code, json: () => Promise.resolve({ error }) }]);

describe('Admin system page', () => {
  beforeEach(() => {
    user.create({ id: 'admin-id', name: 'Admin', rank: 'ADMIN' } as any);
  });

  it('shows how the instance is doing', async () => {
    setup();

    await expect.element(page.getByText('5.0.0')).toBeVisible();
    await expect.element(page.getByText('20261221161511')).toBeVisible();
    await expect.element(page.getByText('redis')).toBeVisible();
    await expect.element(page.getByText('s3', { exact: true })).toBeVisible();
    await expect.element(page.getByText('Reachable', { exact: true })).toBeVisible();
  });

  it('lists the jobs, with what is wrong with them', async () => {
    setup();

    await expect.element(page.getByRole('row', { name: /Team digests/ })).toHaveTextContent('On');
    await expect.element(page.getByRole('row', { name: /Daily statistics/ })).toHaveTextContent('Late');
    await expect.element(page.getByText('record daily stats: timeout')).toBeVisible();
    const off = page.getByRole('row', { name: /Wiki review reminders/ });
    await expect.element(off).toHaveTextContent('Off');
    await expect.element(off).toHaveTextContent('Wiki is turned off');
    await expect.element(off).toHaveTextContent('Never');
    await expect.element(page.getByText('a_new_job')).toBeVisible();
  });

  it('says when the job runs could not be read', async () => {
    setup({ data: { ...status, jobRunsRead: false } });

    await expect.element(page.getByText(/could not be read/)).toBeVisible();
  });

  it('sends a test email', async () => {
    const { xfetch, notifications } = setup();

    await page.getByRole('button', { name: 'Send test email' }).click();

    expect(xfetch).toHaveBeenCalledWith('/api/admin/system/test-email', { method: 'POST' });
    await vi.waitFor(() => expect(notifications.success).toHaveBeenCalledWith('Test email sent to admin@example.com.'));
  });

  it('shows what the mail server said', async () => {
    setup({ send: rejected(502, '535 authentication failed') });

    await page.getByRole('button', { name: 'Send test email' }).click();

    await expect.element(page.getByRole('alert')).toHaveTextContent('535 authentication failed');
  });

  it('says when too many test emails were sent', async () => {
    setup({ send: rejected(429, 'RATE_LIMITED') });

    await page.getByRole('button', { name: 'Send test email' }).click();

    await expect.element(page.getByRole('alert')).toHaveTextContent('Too many test emails');
  });

  it('offers no test email while email is turned off', async () => {
    setup({ data: { ...status, smtpEnabled: false } });

    await expect.element(page.getByRole('button', { name: 'Send test email' })).toBeDisabled();
  });

  it('shows how the instance is configured, by setting name', async () => {
    setup();

    const row = (name: string) => page.getByRole('row', { name: new RegExp(name.replace('.', '\\.')) });
    await expect.element(page.getByRole('heading', { name: 'Feature flags' })).toBeVisible();
    await expect.element(row('feature.poker')).toHaveTextContent('On');
    await expect.element(row('feature.retro')).toHaveTextContent('Off');
    await expect.element(row('feature.mcp')).toHaveTextContent('Not in effect');
    await expect.element(row('feature.poker')).not.toHaveTextContent('Not in effect');
    await expect.element(row('feature.wiki_embed_services')).toHaveTextContent('youtube, figma');
    await expect.element(row('config.cleanup_guests_days_old')).toHaveTextContent('180');
    await expect.element(row('config.default_locale')).toHaveTextContent('Not set');
  });

  it('says when the configuration could not be read, and shows the rest', async () => {
    const { notifications } = setup({ getConfig: () => Promise.reject([null, { status: 500 }]) });

    await expect.element(page.getByText('5.0.0')).toBeVisible();
    await vi.waitFor(() => expect(notifications.danger).toHaveBeenCalledWith('Could not get the configuration.'));
  });

  it.each(['hover', 'focus'])('says why a setting is not in effect on %s', async how => {
    setup();
    const badge = page.getByRole('button', { name: 'Not in effect' });
    const why = page.getByText('Needs config.allow_external_api to be on.');
    await expect.element(badge).toHaveAccessibleDescription('Needs config.allow_external_api to be on.');
    // the pointer may still be where an earlier test left it
    await badge.unhover();
    await expect.element(why).not.toBeVisible();

    if (how === 'hover') await badge.hover();
    else (badge.element() as HTMLElement).focus();

    await expect.element(why).toBeVisible();
  });

  it('puts the reason away with Escape', async () => {
    setup();
    const why = page.getByText('Needs config.allow_external_api to be on.');

    await page.getByRole('button', { name: 'Not in effect' }).click();
    await expect.element(why).toBeVisible();
    await userEvent.keyboard('{Escape}');

    await expect.element(why).not.toBeVisible();
  });
});
