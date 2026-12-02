import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import ItemDetail from './ItemDetail.svelte';
import { remoteItemsChanged } from './itemModal';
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
  updatedAt: '2026-12-01T10:00:00Z',
};

const lookups = {
  types: [{ id: 'story', name: 'story', key: 'story', isGlobal: true, hierarchyLevel: 1 }],
  statuses: [{ id: 'todo', name: 'to_do', key: 'to-do', isGlobal: true, category: 'todo' }],
  priorities: [],
};

function setup() {
  const current = { ...item };
  const responses: Record<string, any> = {
    '/api/projects/p1': { data: { name: 'App' }, meta: { role: 'MEMBER' } },
    '/api/projects/p1/item-options': { data: lookups },
    '/api/projects/p1/assignable-users': { data: [] },
    '/api/projects/p1/item-labels': { data: [] },
    '/api/projects/p1/releases': { data: [] },
    '/api/projects/p1/sprints': { data: [] },
    '/api/projects/p1/items?parentId=item-1&limit=1000': { data: [], meta: { count: 0 } },
    '/api/projects/p1/items?limit=1000': { data: [] },
    '/api/projects/p1/items/item-1/comments': { data: [] },
    '/api/projects/p1/items/item-1/links': { data: [] },
    '/api/projects/p1/items/item-1/web-links': { data: [] },
    '/api/projects/p1/items/item-1/attachments': { data: { attachments: [] } },
    '/api/projects/p1/items/item-1/watch': { data: { watching: false } },
  };
  const xfetch = vi.fn((url: string) => {
    const data = url === '/api/projects/p1/items/item-1' ? { data: current } : responses[url];
    return Promise.resolve({ json: () => Promise.resolve(data) } as Response);
  });
  render(ItemDetail, {
    projectId: 'p1',
    itemId: 'item-1',
    onDeleted: vi.fn(),
    xfetch: xfetch as any,
    notifications: { success: vi.fn(), danger: vi.fn() } as any,
  });

  return { xfetch, current };
}

const calls = (xfetch: ReturnType<typeof vi.fn>, url: string) =>
  xfetch.mock.calls.filter(call => call[0] === url).length;

beforeEach(() => {
  user.create({ id: 'u1', name: 'Sam', rank: 'REGISTERED' } as any);
});

afterEach(() => {
  user.delete();
});

describe('an open work item when someone else changes things', () => {
  it('shows what they changed, and their comments', async () => {
    const { xfetch, current } = setup();
    await expect.element(page.getByText('Sign in page').first()).toBeVisible();

    current.title = 'Sign in with a passkey';
    current.updatedAt = '2026-12-01T10:05:00Z';
    remoteItemsChanged();

    await expect.element(page.getByText('Sign in with a passkey').first()).toBeVisible();
    await vi.waitFor(() => expect(calls(xfetch, '/api/projects/p1/items/item-1/comments')).toBe(2));
  });
});
