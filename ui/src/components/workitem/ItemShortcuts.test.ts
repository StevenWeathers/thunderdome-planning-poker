import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { get } from 'svelte/store';
import ItemDetail from './ItemDetail.svelte';
import { itemTrail } from './itemModal';
import { recentItems } from '../work/recentItems';
import { pageActions, setSingleKeys } from '../work/shortcuts';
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
  storyPoints: '',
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

function setup({ role = 'MEMBER', onStep = undefined as any } = {}) {
  const responses: Record<string, any> = {
    '/api/projects/p1': { data: { name: 'App' }, meta: { role } },
    '/api/projects/p1/item-options': { data: lookups },
    '/api/projects/p1/assignable-users': { data: [{ id: 'u1', name: 'Sam', avatar: '', gravatarHash: '' }] },
    '/api/projects/p1/item-labels': { data: [] },
    '/api/projects/p1/custom-fields': { data: [] },
    '/api/projects/p1/items/item-1/custom-fields': { data: {} },
    '/api/projects/p1/releases': { data: [] },
    '/api/projects/p1/sprints': { data: [] },
    '/api/projects/p1/items/item-1': { data: item },
    '/api/projects/p1/items?parentId=item-1&limit=1000': { data: [], meta: { count: 0 } },
    '/api/projects/p1/items?limit=1000': { data: [] },
    '/api/projects/p1/items/item-1/comments': { data: [] },
    '/api/projects/p1/items/item-1/links': { data: [] },
    '/api/projects/p1/items/item-1/web-links': { data: [] },
    '/api/projects/p1/items/item-1/worklog': { data: { entries: [], totalMinutes: 0, remainingMinutes: null } },
    '/api/projects/p1/items/item-1/attachments': { data: { attachments: [] } },
    '/api/projects/p1/items/item-1/watch': { data: { watching: false } },
  };
  const xfetch = vi.fn((url: string, _options?: { method?: string; body?: unknown }) =>
    Promise.resolve({ json: () => Promise.resolve(responses[url] ?? { data: item }) } as Response),
  );
  render(ItemDetail, {
    projectId: 'p1',
    itemId: 'item-1',
    onDeleted: vi.fn(),
    onStep,
    xfetch: xfetch as any,
    notifications: { success: vi.fn(), danger: vi.fn() } as any,
  });

  return { xfetch };
}

const loaded = async () => {
  await expect.element(page.getByTestId('item-watch')).toBeVisible();
  await expect.element(page.getByTestId('comment-add').or(page.getByTestId('item-title')).first()).toBeVisible();
};
const offered = () => get(pageActions).map(action => action.key);

beforeEach(() => {
  user.create({ id: 'u1', name: 'Sam', rank: 'REGISTERED' } as any);
});

afterEach(() => {
  setSingleKeys(true);
  itemTrail.set([]);
  user.delete();
});

describe('keys on an open item', () => {
  it('edits the title with E', async () => {
    setup();
    await loaded();

    await userEvent.keyboard('e');

    await expect.element(page.getByRole('textbox', { name: 'Title' })).toHaveFocus();
  });

  it('assigns it to whoever presses I', async () => {
    const { xfetch } = setup();
    await loaded();
    await vi.waitFor(() => expect(offered()).toContain('i'));

    await userEvent.keyboard('i');

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/items/item-1', {
        method: 'PATCH',
        body: { assigneeIds: ['u1'] },
      }),
    );
  });

  it('opens the assignees with A and the status with S', async () => {
    setup();
    await loaded();

    await userEvent.keyboard('a');
    await expect.element(page.getByRole('checkbox', { name: 'Sam' })).toHaveFocus();
    await userEvent.keyboard('{Escape}');

    (document.activeElement as HTMLElement).blur();
    await userEvent.keyboard('s');
    await expect.element(page.getByTestId('item-status')).toHaveFocus();
  });

  it('starts a comment with M and watches with W', async () => {
    const { xfetch } = setup();
    await loaded();

    await userEvent.keyboard('w');
    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/items/item-1/watch', { method: 'PUT' }),
    );

    await userEvent.keyboard('m');
    await expect.element(page.getByTestId('comment-editor')).toBeInTheDocument();
  });

  it('steps through the list it was opened from with J and K', async () => {
    const onStep = vi.fn();
    itemTrail.set(['item-0', 'item-1', 'item-2'].map(itemId => ({ projectId: 'p1', itemId })));
    setup({ onStep });
    await loaded();

    await userEvent.keyboard('j');
    await userEvent.keyboard('k');

    expect(onStep.mock.calls).toEqual([
      [{ projectId: 'p1', itemId: 'item-2' }],
      [{ projectId: 'p1', itemId: 'item-0' }],
    ]);
  });

  it('offers a viewer only what they can do', async () => {
    setup({ role: 'VIEWER' });
    await expect.element(page.getByTestId('item-watch')).toBeVisible();

    await vi.waitFor(() => expect(offered()).toContain('w'));
    for (const key of ['e', 'm', 'a', 'i', 's', 'p', 'l', 'f', 'q']) {
      expect(offered()).not.toContain(key);
    }
  });

  it('leaves the keys alone when single key shortcuts are turned off', async () => {
    setSingleKeys(false);
    setup();
    await loaded();

    await userEvent.keyboard('e');

    expect(page.getByRole('textbox', { name: 'Title' }).query()).toBeNull();
  });

  it('remembers the item as recently opened', async () => {
    setup();
    await loaded();

    await vi.waitFor(() =>
      expect(recentItems('u1')).toEqual([{ projectId: 'p1', id: 'item-1', itemKey: 'APP-2', title: 'Sign in page' }]),
    );
  });
});
