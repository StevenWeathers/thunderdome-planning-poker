import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import ProjectBoard from './ProjectBoard.svelte';
import { user } from '../../stores';
import type { ItemLookup } from '../../types/workitem';

function entry(overrides: Partial<ItemLookup>): ItemLookup {
  return {
    id: 'id',
    name: 'name',
    key: 'key',
    description: '',
    color: '',
    sortOrder: 10,
    category: '',
    hierarchyLevel: 1,
    isGlobal: false,
    inherited: false,
    hidden: false,
    hiddenByParent: false,
    ...overrides,
  };
}

const lookups = {
  types: [entry({ id: 'story', name: 'Feature' })],
  statuses: [
    entry({ id: 'ready', name: 'Ready', category: 'todo' }),
    entry({ id: 'building', name: 'Building', category: 'in_progress', hidden: true }),
    entry({ id: 'shipped', name: 'Shipped', category: 'done' }),
    entry({ id: 'dropped', name: 'Dropped', category: 'done' }),
  ],
  priorities: [],
};

const item = (id: string, statusId: string) => ({
  id,
  itemKey: `APP-${id}`,
  title: `Item ${id}`,
  typeId: 'story',
  statusId,
  priorityId: null,
  assignees: [],
});

const items = [item('1', 'ready'), item('2', 'building'), item('3', 'shipped')];

function setup({ count = items.length, failMove = false } = {}) {
  const xfetch = vi.fn((url: string, config?: any) => {
    if (config?.method === 'PUT') {
      return failMove
        ? Promise.reject([new Error(), { status: 400 }])
        : Promise.resolve({ json: () => Promise.resolve({}) } as Response);
    }
    const responses: Record<string, any> = {
      '/api/projects/p1': { data: { name: 'App' }, meta: {} },
      '/api/projects/p1/item-options': { data: lookups },
      '/api/projects/p1/assignable-users': { data: [{ id: 'u1', name: 'Sam' }] },
    };
    const body = responses[url] ?? { data: items, meta: { count } };

    return Promise.resolve({ json: () => Promise.resolve(body) } as Response);
  });
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  render(ProjectBoard, { xfetch, notifications, router: { route: vi.fn() }, projectId: 'p1' });
  const column = (category: string) => page.getByTestId(`board-column-${category}`);

  return { xfetch, notifications, column };
}

describe('ProjectBoard', () => {
  beforeEach(() => {
    user.create({ id: 'u1', name: 'Sam', rank: 'REGISTERED' } as any);
  });

  it('puts each item in the column of its status category', async () => {
    const { xfetch, column } = setup();

    await expect.element(column('todo').getByRole('link', { name: 'APP-1 Item 1' })).toBeVisible();
    // an item keeps its place when its status is hidden
    await expect.element(column('in_progress').getByRole('link', { name: 'APP-2 Item 2' })).toBeVisible();
    await expect.element(column('done').getByRole('link', { name: 'APP-3 Item 3' })).toBeVisible();
    await expect.element(column('in_progress').getByText('No status is offered here.')).toBeVisible();
    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/items?limit=1000');
    expect(page.getByText('Showing the first').query()).toBeNull();
  });

  it('changes a status from its card, offering hidden ones only to the card using one', async () => {
    const { xfetch } = setup();
    const select = page.getByRole('combobox', { name: 'Status of APP-1' });
    await expect.element(select).toBeVisible();
    expect(select.getByRole('option', { name: 'Building' }).query()).toBeNull();

    await userEvent.selectOptions(select, 'dropped');

    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/items/1/move', {
      method: 'PUT',
      body: { statusId: 'dropped', afterId: '', beforeId: '' },
    });
  });

  it('reloads and says so when a move fails', async () => {
    const { xfetch, notifications } = setup({ failMove: true });
    const select = page.getByRole('combobox', { name: 'Status of APP-1' });
    await expect.element(select).toBeVisible();
    const loads = () => xfetch.mock.calls.filter(([url]) => url.includes('/items?')).length;
    const before = loads();

    await userEvent.selectOptions(select, 'shipped');

    await vi.waitFor(() => expect(notifications.danger).toHaveBeenCalledWith("Couldn't move the work item."));
    expect(loads()).toBe(before + 1);
    await expect.element(select).toHaveValue('ready');
  });

  it('filters by type and assignee only', async () => {
    const { xfetch } = setup();
    await expect.element(page.getByRole('combobox', { name: 'All assignees' })).toBeVisible();
    expect(page.getByRole('combobox', { name: 'All statuses' }).query()).toBeNull();
    expect(page.getByRole('searchbox').query()).toBeNull();

    await userEvent.selectOptions(page.getByRole('combobox', { name: 'All assignees' }), 'u1');

    expect(xfetch).toHaveBeenLastCalledWith('/api/projects/p1/items?limit=1000&assigneeId=u1');
  });

  it('says when there are more items than it shows', async () => {
    setup({ count: 1200 });

    await expect.element(page.getByText('Showing the first 3 work items. Filter to see others.')).toBeVisible();
  });
});
