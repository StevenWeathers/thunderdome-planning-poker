import { afterEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';

import MyProjects from './MyProjects.svelte';
import { user } from '../../stores';
import type { SessionUser } from '../../types/user';

function show(data: object[], count = data.length) {
  user.create({ id: 'user-1', rank: 'REGISTERED' } as SessionUser);
  render(MyProjects, {
    xfetch: vi.fn(() => Promise.resolve({ json: () => Promise.resolve({ data, meta: { count } }) })) as any,
    notifications: { danger: vi.fn(), success: vi.fn() } as any,
  });
}

describe('MyProjects on the dashboard', () => {
  afterEach(() => user.delete());

  it('points to the Projects page when there are none yet', async () => {
    show([]);

    await expect.element(page.getByText('You have no projects yet.')).toBeVisible();
    await expect.element(page.getByTestId('my-projects-link')).toHaveAttribute('href', '/projects');
  });

  it('always offers view all, even when every project is shown', async () => {
    show([{ id: 'p1', name: 'App', projectKey: 'APP' }]);

    await expect.element(page.getByTestId('my-projects-link')).toHaveTextContent('View all (1)');
  });
});
