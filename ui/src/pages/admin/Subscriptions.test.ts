import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';

import Subscriptions from './Subscriptions.svelte';
import { user } from '../../stores';

const startingAddress = window.location.pathname + window.location.search;

function setup(query = '') {
  window.history.replaceState(null, '', `/admin/subscriptions${query}`);
  const xfetch = vi.fn((_url: string) =>
    Promise.resolve({ json: () => Promise.resolve({ data: [], meta: { count: 60 } }) } as Response),
  );
  const notifications = { danger: vi.fn(), success: vi.fn() };
  render(Subscriptions, { xfetch, notifications, router: { route: vi.fn() } } as any);

  return { xfetch };
}

const lastURL = (xfetch: ReturnType<typeof setup>['xfetch']) => xfetch.mock.calls.at(-1)?.[0];

describe('Admin subscriptions page filters', () => {
  beforeEach(() => {
    user.create({ id: 'admin-id', name: 'Admin', rank: 'ADMIN' } as any);
  });
  afterEach(() => window.history.replaceState(null, '', startingAddress));

  it('asks for everything when the address has no filters', async () => {
    const { xfetch } = setup();

    await expect.poll(() => lastURL(xfetch)).toBe('/api/subscriptions?limit=25&offset=0');
  });

  it('starts from the filters in the address', async () => {
    const { xfetch } = setup('?status=expired&type=team');

    await expect.poll(() => lastURL(xfetch)).toBe('/api/subscriptions?limit=25&offset=0&status=expired&type=team');
    await expect.element(page.getByLabelText('Status')).toHaveValue('expired');
    await expect.element(page.getByLabelText('Type')).toHaveValue('team');
  });

  it('ignores filters it does not have', async () => {
    const { xfetch } = setup('?status=nope&type=nope');

    await expect.poll(() => lastURL(xfetch)).toBe('/api/subscriptions?limit=25&offset=0');
  });

  it('filters from the first page and keeps the filters in the address', async () => {
    const { xfetch } = setup();
    await page.getByRole('button', { name: '2', exact: true }).click();
    await expect.poll(() => lastURL(xfetch)).toBe('/api/subscriptions?limit=25&offset=25');

    await page.getByLabelText('Status').selectOptions('expiring');
    await expect.poll(() => lastURL(xfetch)).toBe('/api/subscriptions?limit=25&offset=0&status=expiring');
    expect(window.location.search).toBe('?status=expiring');

    await page.getByLabelText('Type').selectOptions('organization');
    await expect
      .poll(() => lastURL(xfetch))
      .toBe('/api/subscriptions?limit=25&offset=0&status=expiring&type=organization');
    expect(window.location.search).toBe('?status=expiring&type=organization');

    await page.getByLabelText('Status').selectOptions('');
    await expect.poll(() => lastURL(xfetch)).toBe('/api/subscriptions?limit=25&offset=0&type=organization');
    expect(window.location.search).toBe('?type=organization');
  });
});
