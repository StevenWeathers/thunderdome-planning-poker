import { afterEach, describe, expect, it, vi } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import Retros from './Retros.svelte';
import { user } from '../../stores';
import type { SessionUser } from '../../types/user';

describe('My retros page', () => {
  afterEach(() => user.delete());

  it('links to the Retrospectives guide', async () => {
    user.create({ id: 'u1', name: 'Sam', rank: 'REGISTERED' } as SessionUser);
    const xfetch = vi.fn(() => Promise.resolve(new Response(JSON.stringify({ data: [], meta: { count: 0 } }))));

    render(Retros, { xfetch, notifications: { danger: vi.fn() }, router: { route: vi.fn() } } as any);

    await expect
      .element(page.getByRole('link', { name: 'New to Retrospectives? Read the guide' }))
      .toHaveAttribute('href', '/guides/retrospectives');
  });
});
