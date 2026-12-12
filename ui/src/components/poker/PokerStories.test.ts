import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';

import PokerStories from './PokerStories.svelte';

const plan = (id: string, overrides = {}) => ({
  id,
  name: `Story ${id}`,
  type: 'Story',
  referenceId: '',
  link: '',
  description: '',
  acceptanceCriteria: '',
  priority: 99,
  points: '',
  active: false,
  skipped: false,
  votes: [],
  ...overrides,
});

const setup = (props = {}) =>
  render(PokerStories, {
    plans: [plan('a', { active: true }), plan('b'), plan('c')],
    notifications: { success: vi.fn(), danger: vi.fn() } as any,
    xfetch: vi.fn() as any,
    gameId: 'g1',
    ...props,
  });

describe('PokerStories', () => {
  it('marks only the story that is next to point', async () => {
    setup();

    await expect.element(page.getByTestId('plan-next')).toHaveTextContent('Next');
    expect(page.getByTestId('plan-next').elements()).toHaveLength(1);
    await expect.element(page.getByTestId('plan').nth(1).getByTestId('plan-next')).toBeVisible();
  });

  it('marks the story being pointed, to find it in the list', async () => {
    setup();

    await expect.element(page.getByTestId('plan').nth(0).getByTestId('plan-active')).toHaveTextContent('Active');
    expect(page.getByTestId('plan-active').elements()).toHaveLength(1);
    expect(page.getByTestId('plan').nth(1).getByTestId('plan-active').elements()).toHaveLength(0);
  });

  it('outlines the active and the next row, each with a tab of its colour in the top border', async () => {
    setup();

    const rows = page.getByTestId('plan');
    const active = rows.nth(0).element();
    const next = rows.nth(1).element();
    const other = rows.nth(2).element();

    expect(active.className).toContain('ring-green-500');
    expect(active.querySelector('[data-testid="plan-active"]')?.className).toContain('bg-green-500');
    expect(next.className).toContain('ring-amber-500');
    expect(next.querySelector('[data-testid="plan-next"]')?.className).toContain('bg-amber-500');
    expect(other.className).not.toContain('ring-');
    expect(other.querySelector('[data-testid="plan-active"], [data-testid="plan-next"]')).toBeNull();
  });

  it('shows the same to a facilitator and to everyone else', async () => {
    for (const isFacilitator of [true, false]) {
      const view = setup({ isFacilitator });

      await expect.element(page.getByTestId('plan-active')).toBeVisible();
      await expect.element(page.getByTestId('plan-next')).toBeVisible();
      view.unmount();
    }
  });

  it('marks no story once the game is over', async () => {
    setup({ gameOver: true });

    expect(page.getByTestId('plan-active').elements()).toHaveLength(0);
    expect(page.getByTestId('plan-next').elements()).toHaveLength(0);
  });
});
