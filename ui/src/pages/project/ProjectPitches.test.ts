import { beforeEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';

import ProjectPitches from './ProjectPitches.svelte';
import { user } from '../../stores';

const answer = (data: unknown, meta: unknown = {}) => Promise.resolve(new Response(JSON.stringify({ data, meta })));

const pitch = (id: string, title: string, state: string) => ({
  id,
  itemKey: `PIT-${id}`,
  title,
  sprintName: '',
  pitch: { solution: '', rabbitHoles: '', noGos: '', appetite: 'big', state },
});

const xfetch = vi.fn((url: string) => {
  if (url.includes('/items?')) {
    return answer([pitch('1', 'Faster checkout', 'ready'), pitch('2', 'New search', 'notBet')], { count: 2 });
  }
  if (url.endsWith('/item-options')) {
    return answer({ types: [{ id: 't1', key: 'pitch', isPitch: true, isGlobal: true }], statuses: [], priorities: [] });
  }
  if (url.endsWith('/projects/p1')) {
    return answer({ name: 'Checkout' }, { role: 'MEMBER', disabledFeatures: [] });
  }

  return answer([]);
});

describe('ProjectPitches', () => {
  beforeEach(() => {
    user.create({ id: 'u1', name: 'Ada', rank: 'REGISTERED' } as any);
  });

  it('groups the pitches by state', async () => {
    render(ProjectPitches, {
      xfetch: xfetch as any,
      router: { route: vi.fn() },
      notifications: { danger: vi.fn() } as any,
      projectId: 'p1',
    });

    await expect.element(page.getByTestId('pitches-ready')).toHaveTextContent('Faster checkout');
    await expect.element(page.getByTestId('pitches-notBet')).toHaveTextContent('New search');
    await page.getByTestId('pitch-row-shaping').click();
    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/items/2/pitch', {
      method: 'PUT',
      body: { state: 'shaping' },
    });
  });
});
