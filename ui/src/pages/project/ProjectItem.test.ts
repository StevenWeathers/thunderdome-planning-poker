import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import ProjectItem from './ProjectItem.svelte';
import { user } from '../../stores';

const item = {
  id: 'item-1',
  projectId: 'p1',
  parentId: 'epic-1',
  parentKey: 'APP-1',
  itemKey: 'APP-2',
  title: 'Sign in page',
  description: '<p>Use a magic link</p>',
  typeId: 'story',
  statusId: 'todo',
  priorityId: null,
  storyPoints: '',
  rank: 'a0',
  startDate: '2026-01-02',
  endDate: '',
  createdBy: 'author',
  externalReferenceId: 'EXT-9',
  externalReferenceLink: 'javascript:alert(1)',
  assignees: [],
};

function setup(userId: string, role: string) {
  user.create({ id: userId, name: 'Sam', rank: 'REGISTERED' } as any);
  const responses: Record<string, any> = {
    '/api/projects/p1': { data: { name: 'App' }, meta: { role } },
    '/api/projects/p1/item-options': { data: { types: [], statuses: [], priorities: [] } },
    '/api/projects/p1/assignable-users': { data: [] },
    '/api/projects/p1/item-labels': { data: [] },
    '/api/projects/p1/items/item-1': { data: item },
    '/api/projects/p1/items?parentId=item-1&limit=1000': { data: [] },
    '/api/projects/p1/items/item-1/comments': { data: [] },
  };
  const xfetch = vi.fn((url: string) => Promise.resolve({ json: () => Promise.resolve(responses[url]) } as Response));
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  const router = { route: vi.fn() };
  render(ProjectItem, { xfetch, notifications, router, projectId: 'p1', itemId: 'item-1' });

  return { xfetch, router };
}

describe('ProjectItem', () => {
  it('shows the item, linking only web addresses', async () => {
    setup('someone', 'MEMBER');

    await expect.element(page.getByTestId('item-title')).toHaveTextContent('APP-2 Sign in page');
    await expect.element(page.getByText('Use a magic link')).toBeVisible();
    await expect.element(page.getByRole('link', { name: 'APP-1' })).toBeVisible();
    await expect.element(page.getByText('EXT-9')).toBeVisible();
    expect(page.getByRole('link', { name: 'EXT-9' }).query()).toBeNull();
    // neither the creator nor a project admin
    expect(page.getByTestId('item-delete').query()).toBeNull();
  });

  it('lets the creator delete it', async () => {
    const { xfetch, router } = setup('author', 'MEMBER');

    await userEvent.click(page.getByTestId('item-delete'));
    await userEvent.click(page.getByTestId('confirm-confirm'));

    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/items/item-1', { method: 'DELETE' });
    await vi.waitFor(() => expect(router.route).toHaveBeenCalledWith('/projects/p1/items'));
  });

  it('lets a project admin delete it', async () => {
    setup('someone', 'ADMIN');

    await expect.element(page.getByTestId('item-delete')).toBeVisible();
  });
});
