import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import MyWork from './MyWork.svelte';
import { user } from '../../stores';

const item = (id: string, extra: Record<string, any> = {}) => ({
  id,
  projectId: 'p1',
  projectName: 'Web checkout',
  itemKey: `APP-${id}`,
  title: `Item ${id}`,
  type: { name: 'story', key: 'story', isGlobal: true, color: '' },
  status: { name: 'to_do', key: 'to-do', isGlobal: true, color: '', category: 'todo' },
  priority: null,
  sprintName: '',
  endDate: '',
  archived: false,
  ...extra,
});

function setup({ items = [item('1', { sprintName: 'Sprint 4', endDate: '2027-01-02' })], count = items.length } = {}) {
  const xfetch = vi.fn((_: string) =>
    Promise.resolve({ json: () => Promise.resolve({ data: items, meta: { count } }) } as Response),
  );
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  render(MyWork, { xfetch, notifications });

  return { xfetch };
}

describe('MyWork', () => {
  beforeEach(() => {
    user.create({ id: 'u1', name: 'Sam', rank: 'REGISTERED' } as any);
  });

  it('shows a few on the dashboard with a way to the rest', async () => {
    const { xfetch } = setup({ count: 12 });

    await expect.element(page.getByRole('link', { name: 'View all (12)' })).toHaveAttribute('href', '/my-work');
    const url = new URL(xfetch.mock.calls[0][0], 'http://localhost');
    expect(url.pathname).toBe('/api/users/u1/item-query');
    expect(url.searchParams.get('query')).toContain('assigned = me()');
    expect(url.searchParams.get('limit')).toBe('5');
    expect(page.getByRole('button', { name: 'Watching' }).query()).toBeNull();
  });

  it('leaves the dashboard alone when there is nothing assigned', async () => {
    const { xfetch } = setup({ items: [] });

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalled());
    expect(page.getByTestId('my-work').query()).toBeNull();
  });
});
