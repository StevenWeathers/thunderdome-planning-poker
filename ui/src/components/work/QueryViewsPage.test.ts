import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import QueryViews from './QueryViews.svelte';
import { user } from '../../stores';

const system = ['assigned', 'reported', 'watching'].map(id => ({
  id,
  name: id,
  query: `${id} = me()`,
  groupBy: 'project',
  includeArchivedProjects: false,
  scope: 'personal',
  system: true,
  canEdit: false,
}));
const found = (id: string, project: string) => ({
  id,
  projectId: `p-${project}`,
  projectName: project,
  itemKey: `${project}-1`,
  title: `Item ${id}`,
  type: { name: 'bug', key: 'bug', isGlobal: true, color: 'red' },
  status: { name: 'done', key: 'done', isGlobal: true, color: 'green', category: 'done' },
  priority: null,
  assignees: [{ name: 'Ada' }],
  updatedAt: '2026-01-02T00:00:00Z',
});

function setup(responses: Record<string, any> = {}) {
  user.create({ id: 'u1', name: 'Ada', rank: 'REGISTERED' } as any);
  const xfetch = vi.fn((path: string, options?: any) => {
    const key = Object.keys(responses).find(k => path.includes(k));
    if (key && responses[key] instanceof Error)
      return Promise.reject([
        responses[key],
        { status: 400, json: () => Promise.resolve({ error: responses[key].message }) },
      ]);
    const body = key ? responses[key] : { data: [] };
    return Promise.resolve({ json: () => Promise.resolve(body), options });
  });
  const notifications = { success: vi.fn(), danger: vi.fn() };
  render(QueryViews, { xfetch: xfetch as any, notifications: notifications as any });
  return { xfetch, notifications };
}

describe('QueryViews', () => {
  it('opens the first view, My work, and lists its items with their project', async () => {
    const { xfetch } = setup({
      'item-query-views': { data: system },
      'item-query?': { data: [found('a', 'APP'), found('b', 'WEB')], meta: { count: 2 } },
    });

    await expect.element(page.getByText('Item a')).toBeVisible();
    expect(page.getByTestId('query-view-row').elements()).toHaveLength(2);
    expect(page.getByTestId('query-view-group-row').elements()).toHaveLength(2);
    const call = xfetch.mock.calls.map(c => c[0] as string).find(p => p.includes('/item-query?'))!;
    expect(call).toContain('query=assigned+%3D+me%28%29');
    expect(call).toContain('groupBy=project');
    expect(call).toContain('tz=');
  });

  it('shows where a query went wrong and no items', async () => {
    setup({
      'item-query-views': { data: system },
      'item-query?': new Error('No status is named "Nope" (at position 9)'),
    });

    await expect.element(page.getByTestId('item-query-error')).toHaveTextContent('at position 9');
    expect(page.getByTestId('query-view-row').elements()).toHaveLength(0);
  });

  it('saves the query as a view of its own', async () => {
    const { xfetch } = setup({
      'item-query-views': { data: system },
      'item-query?': { data: [], meta: { count: 0 } },
    });
    await expect.element(page.getByTestId('query-view-new')).toBeEnabled();

    await userEvent.click(page.getByTestId('query-view-new'));
    await userEvent.fill(page.getByTestId('query-view-name'), 'Mine');
    await userEvent.click(page.getByTestId('query-view-save'));

    await vi.waitFor(() => {
      const post = xfetch.mock.calls.find(c => c[1]?.method === 'POST');
      expect(post?.[1].body).toMatchObject({
        name: 'Mine',
        scope: 'personal',
        scopeId: '',
        query: expect.stringContaining('assigned = me()'),
      });
    });
  });

  it('does not offer to change the views of My work', async () => {
    setup({ 'item-query-views': { data: system }, 'item-query?': { data: [], meta: { count: 0 } } });

    await expect.element(page.getByTestId('query-view-select')).toBeVisible();
    expect(page.getByTestId('query-view-delete').query()).toBeNull();
    expect(page.getByTestId('query-view-update').query()).toBeNull();
  });
});
