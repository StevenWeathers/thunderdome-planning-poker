import { beforeEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';

import RiskItems from './RiskItems.svelte';

const work = { id: 'i1', key: 'APP-1', title: 'Add a fallback', project: 'Apollo', projectId: 'p1' };
const other = { id: 'i2', key: 'APP-2', title: 'Write the runbook', project: 'Apollo', projectId: 'p1' };
const response = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) });

describe('RiskItems', () => {
  const xfetch = vi.fn();
  const notifications = { success: vi.fn(), danger: vi.fn(), warning: vi.fn(), info: vi.fn() };
  let canLink = true;

  beforeEach(() => {
    canLink = true;
    xfetch.mockReset();
    xfetch.mockImplementation((url: string) =>
      url.includes('item-candidates') ? response([other]) : response({ items: [work], hiddenCount: 2, canLink }),
    );
  });

  const show = () => render(RiskItems, { xfetch, notifications, prefix: '/api/teams/t1/risks/r1' });

  it('lists the linked work, and counts what cannot be opened', async () => {
    show();

    await expect
      .element(page.getByRole('link', { name: /Add a fallback/ }))
      .toHaveAttribute('href', '/projects/p1/items/i1');
    await expect.element(page.getByText('2 hidden items')).toBeInTheDocument();
  });

  it('links work found by searching, and unlinks it', async () => {
    show();
    await page.getByTestId('risk-item-add').click();
    await page.getByTestId('risk-item-candidate').click();
    expect(xfetch).toHaveBeenCalledWith('/api/teams/t1/risks/r1/items', { method: 'POST', body: { itemId: 'i2' } });

    await page.getByRole('button', { name: 'Unlink APP-1' }).click();
    expect(xfetch).toHaveBeenCalledWith('/api/teams/t1/risks/r1/items/i1', { method: 'DELETE' });
  });

  it('offers no linking to those who may not', async () => {
    canLink = false;
    show();

    await expect.element(page.getByRole('link', { name: /Add a fallback/ })).toBeInTheDocument();
    expect(page.getByTestId('risk-item-add').query()).toBeNull();
    expect(page.getByRole('button', { name: 'Unlink APP-1' }).query()).toBeNull();
  });
});
