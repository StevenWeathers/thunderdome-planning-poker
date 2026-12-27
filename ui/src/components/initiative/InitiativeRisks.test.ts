import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';

import InitiativeRisks from './InitiativeRisks.svelte';

const risk = (id: string, title: string) => ({
  id,
  title,
  likelihood: 4,
  impact: 3,
  score: 12,
  band: 'medium',
  closed: false,
  source: { kind: 'team', id: 't1', name: 'Platform' },
});
const notifications = { success: vi.fn(), danger: vi.fn(), warning: vi.fn(), info: vi.fn() };

const show = (canManage: boolean) => {
  const linked = [risk('r1', 'Vendor slips')];
  const xfetch = vi.fn((url: string, options?: { method?: string }) => {
    if (options?.method === 'POST') {
      linked.push(risk('r2', 'Data is lost'));
    }
    let data: unknown = [...linked];
    if (url === '/api/teams/t1/risks?state=open') {
      data = { risks: [risk('r1', 'Vendor slips'), risk('r2', 'Data is lost')] };
    }

    return Promise.resolve({ json: () => Promise.resolve({ data: options?.method ? null : data }) });
  });
  render(InitiativeRisks, {
    xfetch: xfetch as never,
    notifications,
    apiPrefix: '/api/teams/t1',
    initiativeId: 'i1',
    canManage,
  });

  return xfetch;
};

describe('InitiativeRisks', () => {
  it('lists the linked risks, with nothing to change for those who do not manage it', async () => {
    show(false);

    await expect.element(page.getByRole('link', { name: 'Vendor slips' })).toBeInTheDocument();
    expect(page.getByRole('button').query()).toBeNull();
  });

  it('offers the open risks not yet linked, and links the one picked', async () => {
    const xfetch = show(true);

    await page.getByRole('button', { name: 'Link a risk' }).click();
    await page.getByRole('button', { name: /Data is lost/ }).click();

    expect(xfetch).toHaveBeenCalledWith('/api/teams/t1/initiatives/i1/risks', {
      method: 'POST',
      body: { riskId: 'r2' },
    });
    await expect.element(page.getByText('No open risks to link')).toBeInTheDocument();
  });

  it('unlinks a risk', async () => {
    const xfetch = show(true);

    await page.getByRole('button', { name: 'Unlink Vendor slips' }).click();

    expect(xfetch).toHaveBeenCalledWith('/api/teams/t1/initiatives/i1/risks/r1', { method: 'DELETE' });
  });
});
