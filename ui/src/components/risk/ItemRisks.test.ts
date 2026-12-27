import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';

import ItemRisks from './ItemRisks.svelte';

const risk = {
  id: 'r1',
  title: 'Provider outage',
  score: 16,
  band: 'high',
  closedAt: '2027-01-01T00:00:00Z',
  source: { kind: 'team', id: 't1', name: 'Platform' },
};

describe('ItemRisks', () => {
  const notifications = { success: vi.fn(), danger: vi.fn(), warning: vi.fn(), info: vi.fn() };
  const show = (data: unknown) => {
    const xfetch = vi.fn().mockResolvedValue({ json: () => Promise.resolve({ data }) });
    render(ItemRisks, { xfetch, notifications, projectPrefix: '/api/projects/p1', itemId: 'i1' });

    return xfetch;
  };

  it('lists the risks the item mitigates, leading to their registers', async () => {
    const xfetch = show([risk]);

    await expect
      .element(page.getByRole('link', { name: 'Provider outage' }))
      .toHaveAttribute('href', '/team/t1/risks/r1');
    await expect.element(page.getByText('16 · High')).toBeInTheDocument();
    await expect.element(page.getByText('Closed')).toBeInTheDocument();
    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/items/i1/risks');
  });

  it('shows nothing for an item that mitigates none', async () => {
    const xfetch = show([]);

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalled());
    expect(page.getByTestId('item-risks').query()).toBeNull();
  });
});
