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

function setup({
  items = [item('1', { sprintName: 'Sprint 4', endDate: '2027-01-02' })],
  count = items.length,
  fullPage = true,
} = {}) {
  const xfetch = vi.fn((_: string) =>
    Promise.resolve({ json: () => Promise.resolve({ data: items, meta: { count } }) } as Response),
  );
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  render(MyWork, { xfetch, notifications, fullPage });

  return { xfetch };
}

describe('MyWork', () => {
  beforeEach(() => {
    user.create({ id: 'u1', name: 'Sam', rank: 'REGISTERED' } as any);
  });

  it('lists assigned work first, with where it is', async () => {
    const { xfetch } = setup();

    await expect
      .element(page.getByRole('link', { name: 'APP-1 Item 1' }))
      .toHaveAttribute('href', '/projects/p1/items/1');
    await expect.element(page.getByText('Web checkout')).toBeVisible();
    await expect.element(page.getByText('Sprint 4')).toBeVisible();
    await expect.element(page.getByText(/^Due /)).toBeVisible();
    expect(xfetch).toHaveBeenCalledWith('/api/users/u1/work-items?view=assigned&limit=50&offset=0');
  });

  it('switches views, includes done items and loads more', async () => {
    const { xfetch } = setup({ count: 3 });

    await userEvent.click(page.getByRole('button', { name: 'Watching' }));
    expect(xfetch).toHaveBeenLastCalledWith('/api/users/u1/work-items?view=watching&limit=50&offset=0');

    await userEvent.click(page.getByRole('checkbox', { name: 'Include done items' }));
    expect(xfetch).toHaveBeenLastCalledWith('/api/users/u1/work-items?view=watching&limit=50&offset=0&done=true');

    await userEvent.click(page.getByRole('button', { name: 'Load more' }));
    expect(xfetch).toHaveBeenLastCalledWith('/api/users/u1/work-items?view=watching&limit=50&offset=1&done=true');
  });

  it('says when there is nothing', async () => {
    setup({ items: [] });

    await expect.element(page.getByText('Nothing here.')).toBeVisible();
  });

  it('shows a few on the dashboard with a way to the rest', async () => {
    const { xfetch } = setup({ fullPage: false, count: 12 });

    await expect.element(page.getByRole('link', { name: 'View all (12)' })).toHaveAttribute('href', '/my-work');
    expect(xfetch).toHaveBeenCalledWith('/api/users/u1/work-items?view=assigned&limit=5&offset=0');
    expect(page.getByRole('button', { name: 'Watching' }).query()).toBeNull();
  });

  it('leaves the dashboard alone when there is nothing assigned', async () => {
    const { xfetch } = setup({ items: [], fullPage: false });

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalled());
    expect(page.getByTestId('my-work').query()).toBeNull();
  });
});
