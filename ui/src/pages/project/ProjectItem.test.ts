import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import ProjectItem from './ProjectItem.svelte';
import { user } from '../../stores';
import { installLeaveGuard } from '../../leaveGuard';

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

function setup(userId: string, role: string, overrides: Record<string, any> = {}) {
  user.create({ id: userId, name: 'Sam', rank: 'REGISTERED' } as any);
  const responses: Record<string, any> = {
    '/api/projects/p1': { data: { name: 'App' }, meta: { role } },
    '/api/projects/p1/item-options': { data: { types: [], statuses: [], priorities: [] } },
    '/api/projects/p1/assignable-users': { data: [] },
    '/api/projects/p1/item-labels': { data: [] },
    '/api/projects/p1/releases': { data: [] },
    '/api/projects/p1/sprints': { data: [] },
    '/api/projects/p1/items/item-1': { data: item },
    '/api/projects/p1/items?parentId=item-1&limit=1000': { data: [], meta: { count: 0 } },
    '/api/projects/p1/items/item-1/comments': { data: [] },
    '/api/projects/p1/items/item-1/links': { data: [] },
    '/api/projects/p1/items/item-1/watch': { data: { watching: false } },
    ...overrides,
  };
  const xfetch = vi.fn((url: string, _?: any) =>
    Promise.resolve({ json: () => Promise.resolve(responses[url]) } as Response),
  );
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
    await expect.element(page.getByRole('textbox', { name: 'External reference' })).toHaveValue('EXT-9');
    expect(page.getByRole('link', { name: 'EXT-9' }).query()).toBeNull();
    // neither the creator nor a project admin
    await userEvent.click(page.getByTestId('item-actions'));
    expect(page.getByTestId('item-delete').query()).toBeNull();
  });

  it('prints a copy of the item alone', async () => {
    const print = vi.spyOn(window, 'print').mockImplementation(() => {});
    setup('someone', 'MEMBER');
    await expect.element(page.getByTestId('item-title')).toBeVisible();
    expect(page.getByTestId('item-print-copy').query()).toBeNull();

    await userEvent.click(page.getByTestId('item-actions'));
    await userEvent.click(page.getByTestId('item-print'));

    await vi.waitFor(() => expect(print).toHaveBeenCalled());
    const copy = document.querySelector('body > .item-print');
    expect(copy?.textContent).toContain('Sign in page');
    expect(copy?.textContent).toContain('Use a magic link');
    expect(document.title).toBe('APP-2 Sign in page');

    window.dispatchEvent(new Event('afterprint'));

    await vi.waitFor(() => expect(document.querySelector('.item-print')).toBeNull());
    print.mockRestore();
  });

  it('lets the creator delete it', async () => {
    const { xfetch, router } = setup('author', 'MEMBER');

    await userEvent.click(page.getByTestId('item-actions'));
    await userEvent.click(page.getByTestId('item-delete'));
    await userEvent.click(page.getByTestId('confirm-confirm'));

    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/items/item-1', { method: 'DELETE' });
    await vi.waitFor(() => expect(router.route).toHaveBeenCalledWith('/projects/p1/items'));
  });

  it('archives at once without children', async () => {
    const { xfetch } = setup('someone', 'MEMBER', { '/api/projects/p1/items/item-1/archive': {} });

    await userEvent.click(page.getByTestId('item-actions'));
    await userEvent.click(page.getByTestId('item-archive'));

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/items/item-1/archive', { method: 'PUT' }),
    );
  });

  it('confirms before archiving what is under it too', async () => {
    const child = { ...item, id: 'sub-1', itemKey: 'APP-3', title: 'Under it', parentId: 'item-1' };
    const { xfetch } = setup('someone', 'MEMBER', {
      '/api/projects/p1/items?parentId=item-1&limit=1000': { data: [child], meta: { count: 1 } },
      '/api/projects/p1/items/item-1/archive': {},
    });
    await expect.element(page.getByText('Under it')).toBeVisible();

    await userEvent.click(page.getByTestId('item-actions'));
    await userEvent.click(page.getByTestId('item-archive'));
    expect(xfetch).not.toHaveBeenCalledWith('/api/projects/p1/items/item-1/archive', { method: 'PUT' });
    await userEvent.click(page.getByTestId('confirm-confirm'));

    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/items/item-1/archive', { method: 'PUT' });
  });

  it('shows an archived item read only, with a way to restore it', async () => {
    const { xfetch } = setup('author', 'MEMBER', {
      '/api/projects/p1/items/item-1': { data: { ...item, archivedAt: '2026-11-30T10:00:00Z' } },
      '/api/projects/p1/items?parentId=item-1&archived=true&limit=1000': { data: [], meta: { count: 0 } },
      '/api/projects/p1/items/item-1/restore': {},
    });

    await expect.element(page.getByTestId('item-archived')).toBeVisible();
    await userEvent.click(page.getByTestId('item-actions'));
    await expect.element(page.getByTestId('item-delete')).toBeVisible();
    for (const id of ['item-title-edit', 'item-description-edit', 'item-status', 'item-assignees']) {
      expect(page.getByTestId(id).query(), id).toBeNull();
    }
    for (const id of ['item-archive', 'item-add-child', 'item-add-link', 'comment-add']) {
      expect(page.getByTestId(id).query(), id).toBeNull();
    }

    await userEvent.click(page.getByTestId('item-restore'));

    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/items/item-1/restore', { method: 'PUT' });
  });

  it('offers to move what is under it into its new release', async () => {
    const releases = [{ id: 'r1', name: 'Version 1', releasedAt: null }];
    const types = [{ id: 'story', name: 'Feature', key: 'feature', hierarchyLevel: 1 }];
    const child = { ...item, id: 'sub-1', itemKey: 'APP-3', title: 'Under it', parentId: 'item-1' };
    const { xfetch } = setup('someone', 'MEMBER', {
      '/api/projects/p1/releases': { data: releases },
      '/api/projects/p1/item-options': { data: { types, statuses: [], priorities: [] } },
      '/api/projects/p1/items?parentId=item-1&limit=1000': { data: [child], meta: { count: 1 } },
      '/api/projects/p1/items/item-1': { data: { ...item, releaseId: null, releaseName: '' } },
      '/api/projects/p1/items?limit=1000': { data: [] },
      '/api/projects/p1/item-release': {},
    });
    await expect.element(page.getByText('Under it')).toBeVisible();

    // saving answers with the item as it now is
    xfetch.mockImplementationOnce(() =>
      Promise.resolve({
        json: () => Promise.resolve({ data: { ...item, releaseId: 'r1', releaseName: 'Version 1' } }),
      } as Response),
    );
    await userEvent.selectOptions(page.getByRole('combobox', { name: 'Release' }), 'r1');
    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/items/item-1', {
      method: 'PATCH',
      body: { releaseId: 'r1' },
    });

    await expect.element(page.getByText('Move the items under it to Version 1 too?')).toBeVisible();
    await userEvent.click(page.getByTestId('children-include'));
    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/item-release', {
      method: 'PUT',
      body: { itemIds: ['sub-1'], releaseId: 'r1', includeChildren: true },
    });
  });

  it('moves more under it than one request holds', async () => {
    const releases = [{ id: 'r1', name: 'Version 1', releasedAt: null }];
    const types = [{ id: 'story', name: 'Feature', key: 'feature', hierarchyLevel: 1 }];
    const children = Array.from({ length: 1001 }, (_, i) => ({
      ...item,
      id: `sub-${i}`,
      itemKey: `APP-${i + 3}`,
      title: `Under it ${i}`,
      parentId: 'item-1',
    }));
    const under = '/api/projects/p1/items?parentId=item-1&limit=1000';
    const { xfetch } = setup('someone', 'MEMBER', {
      '/api/projects/p1/releases': { data: releases },
      '/api/projects/p1/item-options': { data: { types, statuses: [], priorities: [] } },
      [under]: { data: children.slice(0, 1000), meta: { count: 1001 } },
      [`${under}&offset=1000`]: { data: children.slice(1000), meta: { count: 1001 } },
      '/api/projects/p1/items/item-1': { data: { ...item, releaseId: null, releaseName: '' } },
      '/api/projects/p1/items?limit=1000': { data: [] },
      '/api/projects/p1/item-release': {},
    });
    await expect.element(page.getByText('Under it 1000')).toBeInTheDocument();

    xfetch.mockImplementationOnce(() =>
      Promise.resolve({
        json: () => Promise.resolve({ data: { ...item, releaseId: 'r1', releaseName: 'Version 1' } }),
      } as Response),
    );
    await userEvent.selectOptions(page.getByRole('combobox', { name: 'Release' }), 'r1');
    await userEvent.click(page.getByTestId('children-include'));

    const sent = () =>
      xfetch.mock.calls
        .filter(([url]) => url === '/api/projects/p1/item-release')
        .map(([, config]) => config.body.itemIds.length);
    await expect.poll(sent).toEqual([1000, 1]);
  });

  it('asks before leaving unsaved text for another page', async () => {
    const uninstall = installLeaveGuard();
    const start = window.location.pathname + window.location.search;
    setup('someone', 'MEMBER');
    await userEvent.click(page.getByTestId('item-title-edit'));
    await userEvent.fill(page.getByRole('textbox', { name: 'Title' }), 'Log in page');

    window.history.pushState(null, '', '/projects/p1/board');

    await expect.element(page.getByText('Discard your unsaved changes?')).toBeVisible();
    expect(window.location.pathname + window.location.search).toBe(start);
    await userEvent.click(page.getByTestId('confirm-confirm'));
    expect(window.location.pathname).toBe('/projects/p1/board');

    window.history.replaceState(null, '', start);
    uninstall();
  });

  it('lets a project admin delete it', async () => {
    setup('someone', 'ADMIN');

    await userEvent.click(page.getByTestId('item-actions'));
    await expect.element(page.getByTestId('item-delete')).toBeVisible();
  });
});

describe('ProjectItem for a viewer', () => {
  it('offers watching but nothing that changes the item', async () => {
    const { xfetch } = setup('someone', 'VIEWER');

    await userEvent.click(page.getByTestId('item-watch'));

    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/items/item-1/watch', { method: 'PUT' });
    await expect.element(page.getByTestId('view-only')).toBeVisible();
    await userEvent.click(page.getByTestId('item-actions'));
    for (const testId of ['item-archive', 'item-delete', 'item-title-edit', 'comment-add']) {
      expect(page.getByTestId(testId).query()).toBeNull();
    }
  });
});
