import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import MyRetroActions from './MyRetroActions.svelte';
import { user } from '../../stores';

const action = (id: string, teamId = 't1') => ({
  id,
  retroId: 'r1',
  teamId,
  teamName: teamId === 't1' ? 'Web team' : 'Viewed team',
  content: `Action ${id}`,
  completed: false,
  dueDate: null,
  assignees: [],
  comments: [],
});

function setup(actions = [action('1')]) {
  const xfetch = vi.fn((path: string) => {
    const body = path.includes('/teams?')
      ? {
          data: [
            { id: 't1', role: 'MEMBER' },
            { id: 't2', role: 'VIEWER' },
          ],
        }
      : { data: actions, meta: { count: actions.length } };
    return Promise.resolve({ json: () => Promise.resolve(body) } as Response);
  });
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  render(MyRetroActions, { xfetch, notifications });

  return { xfetch };
}

describe('MyRetroActions', () => {
  beforeEach(() => {
    user.create({ id: 'u1', name: 'Sam', rank: 'REGISTERED' } as any);
  });

  it('lists the open action items assigned to the person', async () => {
    setup([action('1'), action('2')]);

    await expect.element(page.getByRole('heading', { name: 'Open action items assigned to you (2)' })).toBeVisible();
    await expect.element(page.getByText('Action 1')).toBeVisible();
    await expect.element(page.getByText('Action 2')).toBeVisible();
  });

  it('offers no changes to items of a team the person only views', async () => {
    setup([action('1'), action('2', 't2')]);

    await expect.element(page.getByText('Action 2')).toBeVisible();
    await vi.waitFor(() =>
      expect(page.getByRole('button', { name: 'Action item actions' }).elements()).toHaveLength(1),
    );
  });

  it('says when nothing is waiting', async () => {
    setup([]);

    await expect.element(page.getByText('No open action items are assigned to you right now.')).toBeVisible();
  });
});
