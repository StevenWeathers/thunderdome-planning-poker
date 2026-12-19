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
    const key = Object.keys(responses)
      .sort((a, b) => b.length - a.length)
      .find(k => path.includes(k));
    if (path.endsWith('/item-bulk') && !key) return Promise.resolve({ json: () => Promise.resolve({}) });
    if (key && responses[key] instanceof Error)
      return Promise.reject([
        responses[key],
        {
          status: responses[key].message === 'VIEWER_READ_ONLY' ? 403 : 400,
          json: () => Promise.resolve({ error: responses[key].message }),
        },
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

describe('QueryViews bulk edit', () => {
  const lookup = (id: string, key: string, name: string) => ({ id, key, name, isGlobal: true });
  const responses = {
    'item-query-views': { data: system },
    'item-query?': { data: [found('a', 'APP'), found('b', 'WEB')], meta: { count: 2 } },
    'item-options': {
      data: { types: [], priorities: [], statuses: [lookup('s1', 'to-do', 'To Do')] },
    },
  };

  it('edits the chosen items, project by project, and starts the selection over', async () => {
    const { xfetch, notifications } = setup(responses);
    await expect.element(page.getByText('Item a')).toBeVisible();
    expect(page.getByTestId('query-view-bulk-edit').query()).toBeNull();

    await userEvent.click(page.getByRole('checkbox', { name: 'Select all' }));
    await userEvent.click(page.getByTestId('query-view-bulk-edit'));
    await userEvent.selectOptions(page.getByRole('combobox', { name: 'Status' }), 'To Do');
    await userEvent.click(page.getByTestId('bulk-apply'));

    await vi.waitFor(() => expect(notifications.success).toHaveBeenCalled());
    const sent = xfetch.mock.calls.filter(c => c[1]?.method === 'PUT').map(c => c[0]);
    expect(sent).toEqual(['/api/projects/p-APP/item-bulk', '/api/projects/p-WEB/item-bulk']);
    expect(page.getByTestId('query-view-bulk-edit').query()).toBeNull();
    expect(page.getByTestId('query-view-bulk-failures').query()).toBeNull();
  });

  it('names what a project is missing as it was chosen', async () => {
    setup({
      ...responses,
      'p-APP/item-options': {
        data: { types: [], priorities: [], statuses: [lookup('s2', 'in-progress', 'in_progress')] },
      },
      'p-WEB/item-options': { data: { types: [], priorities: [], statuses: [] } },
    });
    await expect.element(page.getByText('Item a')).toBeVisible();

    await userEvent.click(page.getByRole('checkbox', { name: 'Select all' }));
    await userEvent.click(page.getByTestId('query-view-bulk-edit'));
    await userEvent.selectOptions(page.getByRole('combobox', { name: 'Status' }), 'In progress');
    await userEvent.click(page.getByTestId('bulk-apply'));

    await expect
      .element(page.getByTestId('query-view-bulk-failures'))
      .toHaveTextContent('No status is named In progress here.');
  });

  it('lists what could not be changed and why', async () => {
    const { notifications } = setup({ ...responses, 'p-WEB/item-bulk': new Error('VIEWER_READ_ONLY') });
    await expect.element(page.getByText('Item a')).toBeVisible();

    await userEvent.click(page.getByRole('checkbox', { name: 'Select all' }));
    await userEvent.click(page.getByTestId('query-view-bulk-edit'));
    await userEvent.selectOptions(page.getByRole('combobox', { name: 'Status' }), 'To Do');
    await userEvent.click(page.getByTestId('bulk-apply'));

    const failures = page.getByTestId('query-view-bulk-failures');
    await expect.element(failures).toHaveTextContent('1 of 2 work items changed');
    await expect.element(failures).toHaveTextContent('WEB');
    await expect.element(failures).toHaveTextContent('WEB-1');
    await expect.element(failures).toHaveTextContent('You can only read this project.');
    expect(notifications.success).not.toHaveBeenCalled();
  });
});
