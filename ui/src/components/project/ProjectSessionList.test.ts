import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';

import ProjectSessionList from './ProjectSessionList.svelte';
import { user } from '../../stores';

const notificationsStub = () => ({
  show: vi.fn(),
  success: vi.fn(),
  danger: vi.fn(),
  warning: vi.fn(),
  info: vi.fn(),
  removeToast: vi.fn(),
});

function setup(kind: 'poker' | 'retros' | 'storyboards', remove: () => Promise<Response>) {
  user.create({ id: 'me', name: 'Sam', rank: 'REGISTERED' } as any);
  const notifications = notificationsStub();
  const xfetch = vi.fn((url: string, config?: any) =>
    config?.method === 'DELETE'
      ? remove()
      : Promise.resolve(new Response(JSON.stringify({ data: [{ id: 's1', name: 'Sprint 12' }] }))),
  );
  render(ProjectSessionList, {
    kind,
    projectId: 'p1',
    project: { teamId: 't1' },
    teams: [],
    isAdmin: true,
    xfetch,
    notifications,
    router: { route: vi.fn() },
  });

  return { xfetch, notifications };
}

describe('ProjectSessionList', () => {
  it.each(['poker', 'retros', 'storyboards'] as const)(
    'says removing a %s only takes it off the project',
    async kind => {
      const { xfetch, notifications } = setup(kind, () => Promise.resolve(new Response()));

      await expect.element(page.getByText('Sprint 12')).toBeVisible();
      await page.getByRole('button', { name: 'Remove', exact: true }).click();

      await expect
        .element(page.getByText('Remove this from the project? It is kept and only taken off the project.'))
        .toBeVisible();
      // not the wording of deleting
      expect(page.getByText(/Are you sure you want to remove/).query()).toBeNull();

      await page.getByRole('button', { name: 'Remove from project' }).click();

      expect(xfetch).toHaveBeenCalledWith(`/api/projects/p1/${kind}/s1`, { method: 'DELETE' });
      await vi.waitFor(() => expect(notifications.success).toHaveBeenCalledWith('Removed from the project.'));
    },
  );

  it('says when it could not be taken off the project', async () => {
    const { notifications } = setup('poker', () => Promise.reject(new Error('nope')));

    await page.getByRole('button', { name: 'Remove', exact: true }).click();
    await page.getByRole('button', { name: 'Remove from project' }).click();

    await vi.waitFor(() => expect(notifications.danger).toHaveBeenCalledWith("Couldn't remove it from the project."));
  });
});
