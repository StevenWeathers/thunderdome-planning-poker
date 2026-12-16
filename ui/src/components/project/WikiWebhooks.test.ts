import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import ProjectWebhooks from './ProjectWebhooks.svelte';
import { wikiWebhookEvents } from './projectWebhookEvents';

// the webhooks of a team, department or organization are the project's, under the owner's wiki
const apiPrefix = '/api/organizations/o1/wiki';
const base = `${apiPrefix}/outbound-webhooks`;

const hook = {
  id: 'w1',
  organizationId: 'o1',
  url: 'https://example.com/hook',
  events: ['wiki.page_created'],
  active: true,
  disabledReason: '',
  failingSince: null,
  createdAt: '2027-01-01T00:00:00Z',
  updatedAt: '2027-01-01T00:00:00Z',
};

function setup(paid = true) {
  let created = false;
  const xfetch = vi.fn((url: string, init?: { method?: string; body?: any }) => {
    const reply = (data: unknown, meta?: unknown) =>
      Promise.resolve({ json: () => Promise.resolve({ data, meta }) } as Response);
    if (url === base && !init?.method) {
      return reply(created ? [hook] : []);
    }
    if (url === base && init?.method === 'POST') {
      created = true;
      return reply({ ...hook, secret: 'whsec_abc' });
    }
    if (url === `${base}/w1/ping`) {
      return reply(null);
    }

    return reply(null);
  });
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  render(ProjectWebhooks, {
    xfetch,
    notifications,
    apiPrefix,
    eventChoices: wikiWebhookEvents,
    defaultEvents: ['wiki.page_created', 'wiki.page_updated'],
    title: 'Wiki webhooks',
    description: 'Tell another tool about the wiki.',
    subscribe: 'Wiki webhooks are for subscribed teams and organizations.',
    none: 'This wiki has no outbound webhooks yet.',
    paid,
  });

  return { xfetch, notifications };
}

describe('wiki webhooks', () => {
  it('lists the owner\u2019s webhooks under its wiki, with its own words', async () => {
    const { xfetch } = setup();

    await expect.element(page.getByText('Wiki webhooks')).toBeVisible();
    await expect.element(page.getByText('This wiki has no outbound webhooks yet.')).toBeVisible();
    expect(xfetch).toHaveBeenCalledWith(base);
  });

  it('offers only the events of a wiki, starting with created and changed pages', async () => {
    const { xfetch } = setup();

    await page.getByTestId('webhook-add').click();
    await expect.element(page.getByLabelText('Wiki page moved')).toBeVisible();
    await expect.element(page.getByLabelText('Wiki sign-off decided')).toBeVisible();
    expect(page.getByLabelText('Work item created').elements()).toHaveLength(0);
    expect(page.getByLabelText('Sprint started').elements()).toHaveLength(0);

    await page.getByTestId('webhook-url').fill('https://example.com/hook');
    await page.getByTestId('webhook-save').click();

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith(base, {
        method: 'POST',
        body: { url: 'https://example.com/hook', events: ['wiki.page_created', 'wiki.page_updated'] },
      }),
    );
    await expect.element(page.getByTestId('webhook-secret')).toHaveValue('whsec_abc');
  });

  it('asks for a subscription before one can be added', async () => {
    setup(false);

    await expect.element(page.getByText('Wiki webhooks are for subscribed teams and organizations.')).toBeVisible();
    expect(page.getByTestId('webhook-add').elements()).toHaveLength(0);
  });
});
