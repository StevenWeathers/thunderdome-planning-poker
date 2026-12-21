import { afterEach, describe, expect, it, vi } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import Storyboards from './Storyboards.svelte';
import { user } from '../../stores';
import type { SessionUser } from '../../types/user';

describe('Storyboards page', () => {
  afterEach(() => user.delete());

  it('links to the Story Mapping guide', async () => {
    user.create({ id: 'u1', name: 'Sam', rank: 'REGISTERED' } as SessionUser);
    const xfetch = vi.fn(() => Promise.resolve(new Response(JSON.stringify({ data: [], meta: { count: 0 } }))));

    render(Storyboards, { xfetch, notifications: { danger: vi.fn() }, router: { route: vi.fn() } } as any);

    await expect
      .element(page.getByRole('link', { name: 'New to Story Mapping? Read the guide' }))
      .toHaveAttribute('href', '/guides/story-mapping');
  });
});
