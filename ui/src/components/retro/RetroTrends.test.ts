import { describe, it, expect } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import RetroTrends from './RetroTrends.svelte';
import type { RetroTrends as Trends } from '../../types/retro';

const point = (n: number, over: Partial<Trends['retros'][number]> = {}) => ({
  retroId: `retro-${n}`,
  name: `Retro ${n}`,
  date: `2026-0${n}-10T10:00:00Z`,
  participants: n + 1,
  joined: n + 2,
  itemsByColumn: { worked: n, improve: 1 },
  actionsTotal: 4,
  actionsDone: n,
  rotiAverage: 3.5,
  rotiCount: 2,
  ...over,
});

describe('RetroTrends component', () => {
  it('should say so when no retro has been completed', async () => {
    render(RetroTrends, { trends: { retros: [], tags: [], teamMembers: 3 } });

    await expect.element(page.getByText('Complete a retro to see the trends of the team.')).toBeVisible();
  });

  it('should chart each trend', async () => {
    const { container } = render(RetroTrends, {
      trends: { retros: [point(1), point(2), point(3)], tags: [], teamMembers: 5 },
    });

    for (const id of ['trend-participation', 'trend-completion', 'trend-roti', 'trend-columns']) {
      expect(container.querySelector(`[data-testid="${id}"] svg`)).toBeTruthy();
    }
    expect(container.querySelectorAll('[data-testid="trend-roti"] circle').length).toBe(3);
  });

  it('should leave a gap for a retro nobody scored', () => {
    const { container } = render(RetroTrends, {
      trends: { retros: [point(1), point(2, { rotiCount: 0, rotiAverage: 0 }), point(3)], tags: [], teamMembers: 5 },
    });

    expect(container.querySelectorAll('[data-testid="trend-roti"] circle').length).toBe(2);
    expect(container.querySelectorAll('[data-testid="trend-roti"] polyline').length).toBe(2);
  });

  it('should list the recurring tags', async () => {
    render(RetroTrends, {
      trends: { retros: [point(1), point(2)], tags: [{ tag: 'ci', retros: 2, items: 3 }], teamMembers: 5 },
    });

    await expect.element(page.getByTestId('trend-tags').getByText('ci')).toBeVisible();
    await expect.element(page.getByText('2 retros')).toBeVisible();
  });
});
