import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import RetroActionsPreview from './RetroActionsPreview.svelte';
import { user } from '../../stores';

const action = (id: string) => ({
  id,
  retroId: 'r1',
  teamId: 't1',
  teamName: 'Web team',
  content: `Action ${id}`,
  completed: false,
  dueDate: null,
  assignees: [],
  comments: [],
});

function setup({ actions = [action('1')], count = actions.length, teamId = '' } = {}) {
  const xfetch = vi.fn((_: string) =>
    Promise.resolve({ json: () => Promise.resolve({ data: actions, meta: { count } }) } as Response),
  );
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  render(RetroActionsPreview, { xfetch, notifications, teamId });

  return { xfetch, notifications };
}

describe('RetroActionsPreview', () => {
  beforeEach(() => {
    user.create({ id: 'u1', name: 'Sam', rank: 'REGISTERED' } as any);
  });

  it('shows a few open action items with a way to the rest', async () => {
    const { xfetch } = setup({ count: 12 });

    await expect.element(page.getByText('Action 1')).toBeVisible();
    await expect.element(page.getByRole('link', { name: 'View all (12)' })).toHaveAttribute('href', '/my-work');
    const url = new URL(xfetch.mock.calls[0][0], 'http://localhost');
    expect(url.pathname).toBe('/api/users/u1/retro-actions');
    expect(url.searchParams.get('completed')).toBe('false');
    expect(url.searchParams.get('limit')).toBe('5');
    expect(url.searchParams.get('teamId')).toBeNull();
  });

  it('keeps to the team the dashboard is filtered by', async () => {
    const { xfetch } = setup({ teamId: 't1', count: 12 });

    // My Work lists all teams, so the link must not promise this team's count
    await expect.element(page.getByRole('link', { name: 'My work' })).toHaveAttribute('href', '/my-work');

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalled());
    expect(new URL(xfetch.mock.calls[0][0], 'http://localhost').searchParams.get('teamId')).toBe('t1');
  });

  it('leaves the dashboard alone when nothing is waiting', async () => {
    const { xfetch } = setup({ actions: [] });

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalled());
    expect(page.getByTestId('retro-actions-preview').query()).toBeNull();
  });

  it('does not fetch or notify after the user signs out', async () => {
    const { xfetch, notifications } = setup();
    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledTimes(1));

    user.delete();
    await new Promise(resolve => setTimeout(resolve, 50));

    expect(xfetch).toHaveBeenCalledTimes(1);
    expect(notifications.danger).not.toHaveBeenCalled();
  });
});
