import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';

import RiskInitiatives from './RiskInitiatives.svelte';

const initiative = (id: string, title: string) => ({ id, title, status: 'at_risk', organizationId: 'o1' });
const notifications = { success: vi.fn(), danger: vi.fn(), warning: vi.fn(), info: vi.fn() };

const show = (readOnly: boolean) => {
  const xfetch = vi.fn((url: string, options?: { method?: string }) => {
    const data = url.includes('initiative-candidates')
      ? [initiative('i2', 'Move to the cloud')]
      : { items: [initiative('i1', 'Replace billing')], hiddenCount: 2, canLink: true };

    return Promise.resolve({ json: () => Promise.resolve({ data: options?.method ? null : data }) });
  });
  render(RiskInitiatives, { xfetch: xfetch as never, notifications, prefix: '/api/teams/t1/risks/r1', readOnly });

  return xfetch;
};

describe('RiskInitiatives', () => {
  it('links to each initiative, and counts those that cannot be viewed', async () => {
    show(true);

    await expect
      .element(page.getByRole('link', { name: 'Replace billing' }))
      .toHaveAttribute('href', expect.stringContaining('/organization/o1/initiatives/i1'));
    await expect.element(page.getByText('2 hidden initiatives')).toBeInTheDocument();
    expect(page.getByRole('button').query()).toBeNull();
  });

  it('links a found initiative and unlinks one', async () => {
    const xfetch = show(false);

    await page.getByRole('button', { name: 'Link an initiative' }).click();
    await page.getByRole('button', { name: 'Move to the cloud' }).click();
    await page.getByRole('button', { name: 'Unlink Replace billing' }).click();

    expect(xfetch).toHaveBeenCalledWith('/api/teams/t1/risks/r1/initiatives', {
      method: 'POST',
      body: { initiativeId: 'i2' },
    });
    expect(xfetch).toHaveBeenCalledWith('/api/teams/t1/risks/r1/initiatives/i1', { method: 'DELETE' });
  });
});
