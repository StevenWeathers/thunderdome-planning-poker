import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import ProjectWebhooks from './ProjectWebhooks.svelte';

const base = '/api/projects/p1/outbound-webhooks';

const hook = {
  id: 'w1',
  projectId: 'p1',
  url: 'https://example.com/hook',
  events: ['item.created', 'item.status_changed'],
  active: true,
  disabledReason: '',
  failingSince: null,
  createdAt: '2027-01-01T00:00:00Z',
  updatedAt: '2027-01-01T00:00:00Z',
};

function setup(options: { webhooks?: object[]; paid?: boolean; failWith?: string } = {}) {
  let created = false;
  const xfetch = vi.fn((url: string, init?: { method?: string; body?: any }) => {
    const reply = (data: unknown, meta?: unknown) =>
      Promise.resolve({ json: () => Promise.resolve({ data, meta }) } as Response);
    if (options.failWith && init?.method) {
      return Promise.reject([new Error(), { status: 400, json: () => Promise.resolve({ error: options.failWith }) }]);
    }
    if (url === base && !init?.method) {
      return reply(created ? [hook] : (options.webhooks ?? []));
    }
    if (url === base && init?.method === 'POST') {
      created = true;
      return reply({ ...hook, secret: 'whsec_abc' });
    }
    if (url === `${base}/w1/secret`) {
      return reply({ ...hook, secret: 'whsec_new' });
    }
    if (url.startsWith(`${base}/w1/deliveries?`)) {
      return reply(
        [
          {
            id: 'd1',
            webhookId: 'w1',
            event: 'item.created',
            attempts: 1,
            lastStatus: 200,
            lastError: '',
            deliveredAt: '2027-01-02T00:00:00Z',
            failedAt: null,
            nextAttemptAt: '2027-01-02T00:00:00Z',
            createdAt: '2027-01-02T00:00:00Z',
          },
          {
            id: 'd2',
            webhookId: 'w1',
            event: 'item.updated',
            attempts: 8,
            lastStatus: 500,
            lastError: 'HTTP 500: boom',
            deliveredAt: null,
            failedAt: '2027-01-02T00:00:00Z',
            nextAttemptAt: '2027-01-02T00:00:00Z',
            createdAt: '2027-01-02T00:00:00Z',
          },
        ],
        { count: 2 },
      );
    }

    return reply(null);
  });
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  render(ProjectWebhooks, { xfetch, notifications, projectId: 'p1', paid: options.paid ?? true });

  return { xfetch, notifications };
}

describe('ProjectWebhooks', () => {
  it('says there are none and offers to add one', async () => {
    setup();

    await expect.element(page.getByText('This project has no outbound webhooks yet.')).toBeVisible();
    await expect.element(page.getByTestId('webhook-add')).toBeVisible();
  });

  it('adds a webhook and shows its secret once', async () => {
    const { xfetch, notifications } = setup();

    await page.getByTestId('webhook-add').click();
    await page.getByTestId('webhook-url').fill(' https://example.com/hook ');
    await page.getByTestId('webhook-save').click();

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith(base, {
        method: 'POST',
        body: { url: 'https://example.com/hook', events: ['item.created', 'item.status_changed'] },
      }),
    );
    expect(notifications.success).toHaveBeenCalledWith('The webhook was saved');
    await expect.element(page.getByTestId('webhook-secret')).toHaveValue('whsec_abc');
  });

  it('offers the wiki page events and sends the ones chosen', async () => {
    const { xfetch } = setup();

    await page.getByTestId('webhook-add').click();
    await page.getByTestId('webhook-url').fill('https://example.com/hook');
    await page.getByLabelText('Wiki page created').click();
    await page.getByLabelText('Wiki page changed').click();
    await expect.element(page.getByLabelText('Wiki page moved')).toBeVisible();
    await expect.element(page.getByLabelText('Wiki page deleted')).toBeVisible();
    await expect.element(page.getByLabelText('Wiki page restored')).toBeVisible();
    await page.getByTestId('webhook-save').click();

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith(base, {
        method: 'POST',
        body: {
          url: 'https://example.com/hook',
          events: ['item.created', 'item.status_changed', 'wiki.page_created', 'wiki.page_updated'],
        },
      }),
    );
  });

  it('keeps the form from saving without an address or an event', async () => {
    setup();

    await page.getByTestId('webhook-add').click();
    await expect.element(page.getByTestId('webhook-save')).toBeDisabled();

    await page.getByTestId('webhook-url').fill('https://example.com/hook');
    await expect.element(page.getByTestId('webhook-save')).toBeEnabled();
    await page.getByLabelText('Work item created').click();
    await page.getByLabelText('Work item status changed').click();
    await expect.element(page.getByTestId('webhook-save')).toBeDisabled();
  });

  it('tells what the server refused', async () => {
    const { notifications } = setup({ failWith: 'OUTBOUND_WEBHOOK_INVALID' });

    await page.getByTestId('webhook-add').click();
    await page.getByTestId('webhook-url').fill('ftp://example.com/hook');
    await page.getByTestId('webhook-save').click();

    await vi.waitFor(() =>
      expect(notifications.danger).toHaveBeenCalledWith(
        'Enter an http or https address, and choose at least one event.',
      ),
    );
  });

  it('lists webhooks, and why one was turned off', async () => {
    setup({
      webhooks: [hook, { ...hook, id: 'w2', url: 'https://example.com/gone', active: false, disabledReason: 'gone' }],
    });

    await expect
      .element(page.getByTestId('webhook-row').first())
      .toContainElement(page.getByText('https://example.com/hook'));
    await expect.element(page.getByTestId('webhook-off')).toHaveTextContent('410 Gone');
  });

  it('replaces the secret and shows the new one', async () => {
    const { xfetch } = setup({ webhooks: [hook] });

    await page.getByTestId('webhook-rotate').click();

    expect(xfetch).toHaveBeenCalledWith(`${base}/w1/secret`, { method: 'POST' });
    await expect.element(page.getByTestId('webhook-secret')).toHaveValue('whsec_new');
  });

  it('sends a test event', async () => {
    const { xfetch, notifications } = setup({ webhooks: [hook] });

    await page.getByTestId('webhook-ping').click();

    expect(xfetch).toHaveBeenCalledWith(`${base}/w1/ping`, { method: 'POST' });
    await vi.waitFor(() => expect(notifications.success).toHaveBeenCalledWith('A test event was queued'));
  });

  it('shows how each delivery ended and sends one again', async () => {
    const { xfetch } = setup({ webhooks: [hook] });

    await page.getByTestId('webhook-deliveries-open').click();

    const outcomes = page.getByTestId('webhook-delivery-outcome');
    await expect.element(outcomes.first()).toHaveTextContent('Delivered');
    await expect.element(outcomes.last()).toHaveTextContent('Failed');
    await expect.element(page.getByTestId('webhook-deliveries')).toHaveTextContent('HTTP 500: boom');

    await page.getByTestId('webhook-redeliver').first().click();
    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith(`${base}/w1/deliveries/d1/redeliver`, { method: 'POST' }),
    );
  });

  it('deletes a webhook after it is confirmed', async () => {
    const { xfetch } = setup({ webhooks: [hook] });

    await page.getByTestId('webhook-delete').click();
    expect(xfetch).not.toHaveBeenCalledWith(`${base}/w1`, { method: 'DELETE' });
    await page.getByRole('button', { name: 'Delete' }).last().click();

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledWith(`${base}/w1`, { method: 'DELETE' }));
  });

  it('asks a project without a subscription to subscribe, but lets it look after what it has', async () => {
    setup({ webhooks: [hook], paid: false });

    await expect.element(page.getByText('Outbound webhooks are for subscribed projects.')).toBeVisible();
    await expect.element(page.getByTestId('webhook-delete')).toBeVisible();
    expect(page.getByTestId('webhook-add').query()).toBeNull();
    expect(page.getByTestId('webhook-ping').query()).toBeNull();
  });
});
