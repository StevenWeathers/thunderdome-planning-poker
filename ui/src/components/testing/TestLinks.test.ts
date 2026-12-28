import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';

import TestCaseItems from './TestCaseItems.svelte';
import ItemTestCases from './ItemTestCases.svelte';

const answer = (data: unknown) => Promise.resolve(new Response(JSON.stringify({ data })));
const notifications = () => ({ danger: vi.fn() }) as any;

describe('TestCaseItems', () => {
  it('links a work item found by searching', async () => {
    const xfetch = vi.fn((url: string, _options?: unknown) =>
      url.includes('/items?') ? answer([{ id: 'i1', itemKey: 'SHOP-1', title: 'Pay by card' }]) : answer([]),
    );
    render(TestCaseItems, {
      xfetch: xfetch as any,
      notifications: notifications(),
      projectPrefix: '/api/projects/p1',
      projectId: 'p1',
      caseId: 'c1',
    });

    await page.getByRole('textbox').fill('card');
    await page.getByTestId('test-item-option').click();

    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/test-cases/c1/items', {
      method: 'POST',
      body: { itemId: 'i1' },
    });
  });
});

describe('ItemTestCases', () => {
  const xfetch = () =>
    vi.fn((url: string, _options?: unknown) =>
      url.endsWith('/items/i1/test-cases') ? answer([{ id: 'c1', title: 'Pay', archivedAt: null }]) : answer([]),
    );
  const props = (fetch: ReturnType<typeof xfetch>) => ({
    xfetch: fetch as any,
    notifications: notifications(),
    projectPrefix: '/api/projects/p1',
    projectId: 'p1',
    itemId: 'i1',
  });

  it('shows and unlinks the cases of an item', async () => {
    const fetch = xfetch();
    render(ItemTestCases, props(fetch));

    await expect.element(page.getByRole('link', { name: 'Pay' })).toHaveAttribute('href', '/projects/p1/tests/c1');
    await page.getByRole('button', { name: 'Unlink Pay' }).click();

    expect(fetch).toHaveBeenCalledWith('/api/projects/p1/test-cases/c1/items/i1', { method: 'DELETE' });
  });

  it('only lists them when it can’t be changed', async () => {
    render(ItemTestCases, { ...props(xfetch()), readOnly: true });

    await expect.element(page.getByRole('link', { name: 'Pay' })).toBeInTheDocument();
    expect(page.getByTestId('item-test-link').query()).toBeNull();
    expect(page.getByRole('button', { name: 'Unlink Pay' }).query()).toBeNull();
  });
});
