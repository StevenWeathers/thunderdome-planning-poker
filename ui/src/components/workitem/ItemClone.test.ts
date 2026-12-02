import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import ItemDetail from './ItemDetail.svelte';
import { user } from '../../stores';

const item = {
  id: 'item-1',
  projectId: 'p1',
  parentId: null,
  parentKey: '',
  itemKey: 'APP-2',
  title: 'Sign in page',
  description: '',
  typeId: 'story',
  statusId: 'todo',
  priorityId: null,
  storyPoints: '3',
  startDate: '',
  endDate: '',
  createdBy: 'author',
  externalReferenceId: '',
  externalReferenceLink: '',
  assignees: [],
  labels: [],
};

const lookups = {
  types: [{ id: 'story', name: 'story', key: 'story', isGlobal: true, hierarchyLevel: 1 }],
  statuses: [{ id: 'todo', name: 'to_do', key: 'to-do', isGlobal: true, category: 'todo' }],
  priorities: [],
};

function setup({ role = 'MEMBER', failure = false } = {}) {
  const responses: Record<string, any> = {
    '/api/projects/p1': { data: { name: 'App' }, meta: { role } },
    '/api/projects/p1/item-options': { data: lookups },
    '/api/projects/p1/assignable-users': { data: [] },
    '/api/projects/p1/item-labels': { data: [] },
    '/api/projects/p1/releases': { data: [] },
    '/api/projects/p1/sprints': { data: [] },
    '/api/projects/p1/items/item-1': { data: item },
    '/api/projects/p1/items?parentId=item-1&limit=1000': { data: [], meta: { count: 0 } },
    '/api/projects/p1/items?limit=1000': { data: [] },
    '/api/projects/p1/items/item-1/comments': { data: [] },
    '/api/projects/p1/items/item-1/links': { data: [] },
    '/api/projects/p1/items/item-1/web-links': { data: [] },
    '/api/projects/p1/items/item-1/attachments': { data: { attachments: [] } },
    '/api/projects/p1/items/item-1/watch': { data: { watching: false } },
    '/api/projects/p1/items/item-1/clone': { data: { ...item, id: 'item-2', itemKey: 'APP-3' } },
  };
  const xfetch = vi.fn((url: string) => {
    if (failure && url.endsWith('/clone')) {
      return Promise.reject([new Error(), { status: 400 }]);
    }
    return Promise.resolve({ json: () => Promise.resolve(responses[url]) } as Response);
  });
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  const onCloned = vi.fn();
  const onChanged = vi.fn();
  render(ItemDetail, {
    projectId: 'p1',
    itemId: 'item-1',
    onDeleted: vi.fn(),
    onCloned,
    onChanged,
    xfetch: xfetch as any,
    notifications,
  });

  return { xfetch, notifications, onCloned, onChanged };
}

beforeEach(() => {
  user.create({ id: 'u1', name: 'Sam', rank: 'REGISTERED' } as any);
});

afterEach(() => {
  user.delete();
});

describe('cloning a work item', () => {
  it('asks the server for a copy named in the language of the person cloning, and hands it over', async () => {
    const { xfetch, notifications, onCloned, onChanged } = setup();

    await userEvent.click(page.getByTestId('item-actions'));
    await userEvent.click(page.getByTestId('item-clone'));

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/items/item-1/clone', {
        method: 'POST',
        body: { title: 'Clone of Sign in page' },
      }),
    );
    await vi.waitFor(() => expect(onCloned).toHaveBeenCalledWith(expect.objectContaining({ id: 'item-2' })));
    expect(onChanged).toHaveBeenCalled();
    expect(notifications.success).toHaveBeenCalledWith('Cloned as APP-3.');
  });

  it('says when it could not be cloned, and stays where it is', async () => {
    const { notifications, onCloned } = setup({ failure: true });

    await userEvent.click(page.getByTestId('item-actions'));
    await userEvent.click(page.getByTestId('item-clone'));

    await vi.waitFor(() => expect(notifications.danger).toHaveBeenCalledWith("Couldn't clone the item."));
    expect(onCloned).not.toHaveBeenCalled();
  });

  it('is not offered to viewers', async () => {
    setup({ role: 'VIEWER' });

    await expect.element(page.getByText('Sign in page').first()).toBeVisible();
    await userEvent.click(page.getByTestId('item-actions'));
    expect(page.getByTestId('item-clone').query()).toBeNull();
  });
});
