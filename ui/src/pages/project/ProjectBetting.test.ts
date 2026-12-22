import { beforeEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';

import ProjectBetting from './ProjectBetting.svelte';
import { user } from '../../stores';

const answer = (data: unknown, meta: unknown = {}) => Promise.resolve(new Response(JSON.stringify({ data, meta })));

const pitch = (id: string, title: string, state: string, sprintId: string | null = null) => ({
  id,
  itemKey: `PIT-${id}`,
  title,
  sprintId,
  pitch: { solution: '', rabbitHoles: '', noGos: '', appetite: 'big', state },
});

const sprint = { id: 's1', name: 'Autumn', state: 'planned', teamId: null, teamName: '' };

const setup = (role = 'MEMBER') => {
  const xfetch = vi.fn((url: string) => {
    if (url.includes('/items?')) {
      return answer([pitch('1', 'Faster checkout', 'ready'), pitch('2', 'New search', 'bet', 's1')], { count: 2 });
    }
    if (url.endsWith('/item-options')) {
      return answer({
        types: [{ id: 't1', key: 'pitch', isPitch: true, isGlobal: true }],
        statuses: [],
        priorities: [],
      });
    }
    if (url.endsWith('/sprints')) {
      return answer([sprint]);
    }
    if (url.endsWith('/capacity')) {
      return answer({ points: 30, hours: 120 });
    }
    if (url.endsWith('/projects/p1')) {
      return answer({ name: 'Checkout' }, { role, disabledFeatures: [] });
    }

    return answer([]);
  });
  render(ProjectBetting, {
    xfetch: xfetch as any,
    router: { route: vi.fn() },
    notifications: { danger: vi.fn() } as any,
    projectId: 'p1',
  });

  return xfetch;
};

describe('ProjectBetting', () => {
  beforeEach(() => {
    user.create({ id: 'u1', name: 'Ada', rank: 'REGISTERED' } as any);
  });

  it('bets on a ready pitch, or passes it over', async () => {
    const xfetch = setup();

    await expect.element(page.getByTestId('betting-ready')).toHaveTextContent('Faster checkout');
    await expect.element(page.getByTestId('betting-summary')).toHaveTextContent('Big batches: 1, small batches: 0');
    await expect.element(page.getByTestId('betting-summary')).toHaveTextContent('30 points, 120 hours');

    await page.getByTestId('betting-bet').click();
    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/item-sprint', {
      method: 'PUT',
      body: { itemIds: ['1'], sprintId: 's1' },
    });
    await page.getByTestId('betting-not-bet').click();
    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/items/1/pitch', { method: 'PUT', body: { state: 'notBet' } });
  });

  it('withdraws a bet', async () => {
    const xfetch = setup();

    await page.getByTestId('betting-withdraw').click();

    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/item-sprint', {
      method: 'PUT',
      body: { itemIds: ['2'], sprintId: '' },
    });
  });

  it('offers a viewer nothing to change', async () => {
    setup('VIEWER');

    await expect.element(page.getByTestId('betting-ready')).toHaveTextContent('Faster checkout');
    expect(page.getByTestId('betting-bet').query()).toBeNull();
    expect(page.getByTestId('betting-withdraw').query()).toBeNull();
  });
});
