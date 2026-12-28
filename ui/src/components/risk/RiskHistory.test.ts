import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';

import RiskHistory from './RiskHistory.svelte';

const rating = (likelihood: number, impact: number, userName: string) => ({
  likelihood,
  impact,
  score: likelihood * impact,
  band: 'medium',
  userName,
  createdAt: '2027-03-01T10:00:00Z',
});
const notifications = { success: vi.fn(), danger: vi.fn(), warning: vi.fn(), info: vi.fn() };

const show = (ratings: ReturnType<typeof rating>[]) => {
  const xfetch = vi.fn(() => Promise.resolve({ json: () => Promise.resolve({ data: ratings }) }));
  render(RiskHistory, { xfetch: xfetch as never, notifications, prefix: '/api/teams/t1/risks/r1', updatedAt: '' });

  return xfetch;
};

describe('RiskHistory', () => {
  it('says the score has gone up, and who set each rating', async () => {
    const xfetch = show([rating(4, 3, 'Freya'), rating(2, 3, '')]);

    await expect.element(page.getByText('Up from 6')).toBeInTheDocument();
    await expect.element(page.getByText('Freya')).toBeInTheDocument();
    await expect.element(page.getByTestId('risk-rating').nth(1)).toHaveTextContent('6');
    expect(xfetch).toHaveBeenCalledWith('/api/teams/t1/risks/r1/history');
  });

  it('says the score has gone down', async () => {
    show([rating(1, 3, 'Freya'), rating(2, 3, '')]);

    await expect.element(page.getByText('Down from 6')).toBeInTheDocument();
  });

  it('says nothing of a trend for a risk rated once', async () => {
    show([rating(2, 3, 'Freya')]);

    await expect.element(page.getByText('Freya')).toBeInTheDocument();
    expect(page.getByTestId('risk-trend').query()).toBeNull();
  });
});
