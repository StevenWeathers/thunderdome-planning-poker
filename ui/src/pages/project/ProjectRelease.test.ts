import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import ProjectRelease from './ProjectRelease.svelte';
import { user } from '../../stores';

const progress = { toDo: 2, inProgress: 0, done: 1, points: 0, donePoints: 0, unestimated: 3 };
const release = (id: string, name: string, extra: Record<string, any> = {}) => ({
  id,
  name,
  description: 'Ships soon',
  startDate: '',
  targetDate: '',
  releasedAt: null,
  progress,
  ...extra,
});

const lookups = {
  types: [],
  statuses: [
    { id: 'todo', name: 'Ready', key: 'ready', category: 'todo' },
    { id: 'done', name: 'Shipped', key: 'shipped', category: 'done' },
  ],
  priorities: [],
};

const item = (id: string, statusId: string, parentId: string | null = null, releaseId: string | null = 'r1') => ({
  id,
  itemKey: `APP-${id}`,
  title: `Item ${id}`,
  typeId: 'story',
  statusId,
  priorityId: null,
  assignees: [],
  parentId,
  releaseId,
  releaseName: releaseId ? 'Version 1' : '',
});

function setup({ role = 'ADMIN', current = release('r1', 'Version 1'), overrides = {} as Record<string, any> } = {}) {
  const xfetch = vi.fn((url: string, config?: any) => {
    const responses: Record<string, any> = {
      '/api/projects/p1': { data: { name: 'App' }, meta: { role } },
      '/api/projects/p1/item-options': { data: lookups },
      '/api/projects/p1/assignable-users': { data: [] },
      '/api/projects/p1/item-labels': { data: [] },
      '/api/projects/p1/releases': { data: [current, release('r2', 'Version 2')] },
      '/api/projects/p1/sprints': { data: [] },
      '/api/projects/p1/items?releaseId=r1&limit=1000': {
        data: [item('1', 'todo'), item('2', 'todo', '1'), item('3', 'done')],
        meta: { count: 3 },
      },
      ...overrides,
    };
    const body = config ? {} : (responses[url] ?? { data: [item('9', 'todo', null, null)], meta: { count: 1 } });

    return Promise.resolve({ json: () => Promise.resolve(body) } as Response);
  });
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  render(ProjectRelease, { xfetch, notifications, router: { route: vi.fn() }, projectId: 'p1', releaseId: 'r1' });

  return { xfetch };
}

describe('ProjectRelease', () => {
  beforeEach(() => {
    user.create({ id: 'u1', name: 'Sam', rank: 'REGISTERED' } as any);
  });

  it('shows the release with its items by category', async () => {
    setup({ role: 'MEMBER' });

    await expect.element(page.getByTestId('release-title')).toHaveTextContent('Version 1');
    await expect.element(page.getByText('Ships soon')).toBeVisible();
    await expect
      .element(page.getByTestId('release-items-todo').getByRole('link', { name: /APP-1/ }).first())
      .toBeVisible();
    await expect.element(page.getByTestId('release-items-done').getByRole('link', { name: /APP-3/ })).toBeVisible();
    // members add and remove items, only admins manage the release
    await expect.element(page.getByTestId('release-add')).toBeVisible();
    for (const id of ['release-ship', 'release-edit', 'release-delete']) {
      expect(page.getByTestId(id).query(), id).toBeNull();
    }
  });

  it('asks what to do with unfinished items when releasing', async () => {
    const { xfetch } = setup();

    await userEvent.click(page.getByTestId('release-ship'));
    await expect.element(page.getByText("2 items aren't done. What should happen to them?")).toBeVisible();
    await userEvent.click(page.getByTestId('release-ship-confirm'));

    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/releases/r1/release', {
      method: 'POST',
      body: { unfinished: 'move', targetReleaseId: 'r2', publishReleaseNotes: false },
    });
  });

  it('offers to remove what is under an item too', async () => {
    const { xfetch } = setup();

    await userEvent.click(page.getByRole('button', { name: 'Remove APP-1 from the release' }));
    await userEvent.click(page.getByTestId('children-include'));

    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/item-release', {
      method: 'PUT',
      body: { itemIds: ['1'], releaseId: '', includeChildren: true },
    });
  });

  const firstPage = '/api/projects/p1/items?releaseId=r1&limit=1000';
  const long = { [firstPage]: { data: [item('1', 'todo')], meta: { count: 1001 } } };

  it('loads the items past the first page on request', async () => {
    const { xfetch } = setup({
      current: release('r1', 'Version 1', { progress: { ...progress, toDo: 1000 } }),
      overrides: { ...long, [`${firstPage}&offset=1000`]: { data: [item('4', 'done')], meta: { count: 1001 } } },
    });

    await expect.element(page.getByText('Showing the first 1 items.')).toBeVisible();
    // the count is of the whole release, not only what is loaded
    await expect.element(page.getByTestId('release-items-todo').getByRole('heading')).toHaveTextContent('1000');
    await userEvent.click(page.getByTestId('load-more'));

    await expect.element(page.getByTestId('release-items-done').getByRole('link', { name: /APP-4/ })).toBeVisible();
    expect(xfetch).toHaveBeenCalledWith(`${firstPage}&offset=1000`);
  });

  it('asks about items under one that are not loaded', async () => {
    const children = '/api/projects/p1/items?releaseId=r1&parentId=1&limit=1';
    const { xfetch } = setup({
      overrides: { ...long, [children]: { data: [item('2', 'todo', '1')], meta: { count: 1 } } },
    });

    await userEvent.click(page.getByRole('button', { name: 'Remove APP-1 from the release' }));
    await userEvent.click(page.getByTestId('children-include'));

    expect(xfetch).toHaveBeenCalledWith(children);
    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/item-release', {
      method: 'PUT',
      body: { itemIds: ['1'], releaseId: '', includeChildren: true },
    });
  });

  it('adds the items chosen', async () => {
    const { xfetch } = setup();

    await userEvent.click(page.getByTestId('release-add'));
    await userEvent.click(page.getByRole('checkbox', { name: /APP-9/ }));
    await userEvent.click(page.getByTestId('release-add-selected'));

    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/item-release', {
      method: 'PUT',
      body: { itemIds: ['9'], releaseId: 'r1', includeChildren: true },
    });
  });

  it('takes nothing new once released, and can be reopened', async () => {
    const { xfetch } = setup({ current: release('r1', 'Version 1', { releasedAt: '2026-05-01T10:00:00Z' }) });

    await userEvent.click(page.getByTestId('release-reopen'));

    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/releases/r1/reopen', { method: 'POST', body: undefined });
    expect(page.getByTestId('release-add').query()).toBeNull();
    expect(page.getByTestId('release-ship').query()).toBeNull();
    await expect.element(page.getByRole('button', { name: 'Remove APP-1 from the release' })).toBeVisible();
  });

  it('leaves taking items out of a released release to admins', async () => {
    setup({ role: 'MEMBER', current: release('r1', 'Version 1', { releasedAt: '2026-05-01T10:00:00Z' }) });

    await expect.element(page.getByTestId('release-items-done').getByRole('link', { name: /APP-3/ })).toBeVisible();
    expect(page.getByRole('button', { name: /from the release/ }).query()).toBeNull();
  });
});
