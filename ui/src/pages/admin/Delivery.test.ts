import { beforeEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';

import Delivery from './Delivery.svelte';
import { user } from '../../stores';

const failedInvite = {
  id: 'i1',
  recipient: 'ada@example.com',
  type: 'TEAM',
  attempts: 5,
  failed: true,
  lastAttemptDate: '2026-12-20T10:00:00Z',
  error: '535 authentication failed',
  createdDate: '2026-12-19T10:00:00Z',
};

const feedbackEmail = { ...failedInvite, id: 'f1', recipient: 'bob@example.com', type: 'planned', failed: false };

const failedJob = {
  ...failedInvite,
  id: 'j1',
  recipient: 'acme.atlassian.net',
  type: 'poker_estimate',
  error: 'Field is read only',
  provider: 'jira',
  reason: 'refused',
  owner: 'Apollo',
  ownerType: 'project',
};

const runningJob = {
  ...failedJob,
  id: 'j2',
  recipient: 'github.com',
  provider: 'github',
  failed: false,
  state: 'running',
};

const respond = (data: unknown, count = 0) => Promise.resolve({ json: () => ({ data, meta: { count } }) });

function setup({ smtpEnabled = true, queues = ['invite', 'feedback'], change = () => respond({}) } = {}) {
  const xfetch = vi.fn((url: string, config?: { method?: string }) => {
    if (config?.method) return change();
    if (url === '/api/admin/delivery') {
      return respond({ smtpEnabled, queues: queues.map(queue => ({ queue, pending: 2, failed: 1 })) });
    }
    if (url.startsWith('/api/admin/delivery/integration')) return respond([failedJob, runningJob], 2);
    return url.startsWith('/api/admin/delivery/invite') ? respond([failedInvite], 1) : respond([feedbackEmail], 1);
  });
  const notifications = { success: vi.fn(), danger: vi.fn() };
  render(Delivery, { xfetch, notifications, router: { route: vi.fn() } } as any);

  return { xfetch, notifications };
}

describe('Admin delivery page', () => {
  beforeEach(() => {
    user.create({ id: 'admin-id', name: 'Admin', rank: 'ADMIN' } as any);
  });

  it('shows a tab for each queue that is on, with its failed email', async () => {
    setup();

    await expect.element(page.getByRole('tab', { name: /Invites/ })).toHaveTextContent('1 failed, 2 pending');
    await expect.element(page.getByRole('tab', { name: /Feedback updates/ })).toBeVisible();
    expect(page.getByRole('tab', { name: /Notification emails/ }).query()).toBeNull();
    await expect.element(page.getByText('ada@example.com')).toBeVisible();
    await expect.element(page.getByText('535 authentication failed')).toBeVisible();
    expect(page.getByText(/Email is turned off/).query()).toBeNull();

    await page.getByRole('tab', { name: /Feedback updates/ }).click();
    await expect.element(page.getByText('bob@example.com')).toBeVisible();
  });

  it('opens on the queue the address names', async () => {
    window.history.replaceState(null, '', '?queue=feedback');
    try {
      setup();

      await expect
        .element(page.getByRole('tab', { name: /Feedback updates/ }))
        .toHaveAttribute('aria-selected', 'true');
    } finally {
      window.history.replaceState(null, '', window.location.pathname);
    }
  });

  it('has a tab for other emails', async () => {
    const { xfetch } = setup({ queues: ['invite', 'email'] });

    await page.getByRole('tab', { name: /Other emails/ }).click();

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledWith('/api/admin/delivery/email?limit=25&offset=0'));
  });

  it('says when email is turned off', async () => {
    setup({ smtpEnabled: false });

    await expect.element(page.getByText(/Email is turned off/)).toBeVisible();
  });

  it('lists the jobs of other tools, and leaves those running alone', async () => {
    const { xfetch } = setup({ smtpEnabled: false, queues: ['invite', 'integration'] });

    await page.getByRole('tab', { name: /Integrations/ }).click();

    await expect.element(page.getByText('acme.atlassian.net')).toBeVisible();
    await expect.element(page.getByText('Project: Apollo').first()).toBeVisible();
    await expect.element(page.getByText('refused').first()).toBeVisible();
    await expect.element(page.getByText('Running')).toBeVisible();
    expect(page.getByText(/Email is turned off/).query()).toBeNull();
    expect(page.getByRole('button', { name: 'Retry poker_estimate to github.com' }).query()).toBeNull();

    await page.getByRole('button', { name: 'Retry poker_estimate to acme.atlassian.net' }).click();
    expect(xfetch).toHaveBeenCalledWith('/api/admin/delivery/integration/j1/retry', { method: 'POST' });
  });

  it('retries an email', async () => {
    const { xfetch, notifications } = setup();

    await page.getByRole('button', { name: 'Retry email to ada@example.com' }).click();

    expect(xfetch).toHaveBeenCalledWith('/api/admin/delivery/invite/i1/retry', { method: 'POST' });
    await vi.waitFor(() => expect(notifications.success).toHaveBeenCalled());
  });

  it('discards an email only once confirmed', async () => {
    const { xfetch } = setup();

    await page.getByRole('button', { name: 'Discard email to ada@example.com' }).click();
    expect(xfetch).not.toHaveBeenCalledWith('/api/admin/delivery/invite/i1', { method: 'DELETE' });

    await page.getByTestId('confirm-confirm').click();
    expect(xfetch).toHaveBeenCalledWith('/api/admin/delivery/invite/i1', { method: 'DELETE' });
  });

  it('says when the email is no longer waiting', async () => {
    const { notifications } = setup({ change: () => Promise.reject([null, { status: 404 }]) });

    await page.getByRole('button', { name: 'Retry email to ada@example.com' }).click();

    await vi.waitFor(() => expect(notifications.danger).toHaveBeenCalledWith('This is no longer waiting to be sent.'));
  });
});
