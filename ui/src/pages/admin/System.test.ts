import { beforeEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';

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

const respond = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) });

function setup({ data = status, send = () => respond({ email: 'admin@example.com' }) } = {}) {
  const xfetch = vi.fn((_url: string, config?: { method?: string }) => (config?.method ? send() : respond(data)));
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
});
