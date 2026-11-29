import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';

import AddExistingSession from './AddExistingSession.svelte';

function setup(link: () => Promise<Response>) {
  const notifications = {
    show: vi.fn(),
    success: vi.fn(),
    danger: vi.fn(),
    warning: vi.fn(),
    info: vi.fn(),
    removeToast: vi.fn(),
  };
  const xfetch = vi.fn((url: string) =>
    url.startsWith('/api/users')
      ? Promise.resolve(
          new Response(
            JSON.stringify({
              data: [
                { id: 'g1', name: 'Linked game' },
                { id: 'g2', name: 'Other game' },
              ],
            }),
          ),
        )
      : link(),
  );
  const onAdded = vi.fn();
  render(AddExistingSession, {
    xfetch,
    notifications,
    sessionsEndpoint: '/api/users/u1/battles',
    linkPrefix: '/api/projects/p1/poker',
    linkedIds: ['g1'],
    toggleClose: vi.fn(),
    onAdded,
  });

  return { xfetch, notifications, onAdded };
}

describe('AddExistingSession', () => {
  it('links a session that is not already on the project', async () => {
    const { xfetch, onAdded } = setup(() => Promise.resolve(new Response()));

    await expect.element(page.getByText('Other game')).toBeVisible();
    expect(page.getByText('Linked game').query()).toBeNull();
    await page.getByRole('button', { name: 'Add', exact: true }).click();

    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/poker/g2', { method: 'POST' });
    await vi.waitFor(() => expect(onAdded).toHaveBeenCalled());
  });

  it('explains that only a facilitator can link', async () => {
    const { notifications } = setup(() => Promise.reject(['Forbidden', new Response(null, { status: 403 })]));

    await page.getByRole('button', { name: 'Add', exact: true }).click();

    await vi.waitFor(() =>
      expect(notifications.danger).toHaveBeenCalledWith('Only a facilitator can add this to a project.'),
    );
  });
});
