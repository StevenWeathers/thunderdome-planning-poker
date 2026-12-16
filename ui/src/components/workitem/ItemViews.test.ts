import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import ItemViews from './ItemViews.svelte';
import { emptyItemFilters } from './itemFilters';
import { defaultLayout, type ItemLayout } from './itemTable';

const saved = [
  { id: 'v1', projectId: 'p1', name: 'My bugs', shared: false, filters: { assigneeId: 'u1', typeId: 'bug' } },
  { id: 'v2', projectId: 'p1', name: 'Flagged', shared: false, filters: { flagged: 'true' } },
];

function setup({
  filters = emptyItemFilters(),
  views = saved as any[],
  failure = '',
  layout = undefined as ItemLayout | undefined,
  canShare = false,
} = {}) {
  const rejection = (code: string) =>
    Promise.reject([new Error(), { status: 409, json: () => Promise.resolve({ error: code }) }]);
  const xfetch = vi.fn((url: string, config?: any) => {
    if (config?.method === 'POST' || config?.method === 'PUT') {
      return failure
        ? rejection(failure)
        : Promise.resolve({ json: () => Promise.resolve({ data: { id: 'v3', ...config.body } }) } as Response);
    }
    if (config?.method === 'DELETE') {
      return Promise.resolve({ json: () => Promise.resolve({}) } as Response);
    }
    return Promise.resolve({ json: () => Promise.resolve({ data: views }) } as Response);
  });
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  const onApply = vi.fn();
  const onApplyLayout = vi.fn();
  const screen = render(ItemViews, {
    filters,
    layout,
    canShare,
    onApplyLayout,
    projectPrefix: '/api/projects/p1',
    xfetch: xfetch as any,
    notifications,
    onApply,
  });

  return { xfetch, notifications, onApply, onApplyLayout, rerender: screen.rerender };
}

describe('saved views', () => {
  it('apply the filters they were saved with', async () => {
    const { onApply } = setup();

    await expect.element(page.getByTestId('item-views-select')).toBeVisible();
    await userEvent.selectOptions(page.getByTestId('item-views-select'), 'v1');

    expect(onApply).toHaveBeenCalledWith({ ...emptyItemFilters(), assigneeId: 'u1', typeId: 'bug' });
  });

  it('show which view the filters are', async () => {
    setup({ filters: { ...emptyItemFilters(), flagged: 'true' } });

    await expect.element(page.getByTestId('item-views-select')).toHaveValue('v2');
    // it is saved already
    expect(page.getByTestId('item-view-new').query()).toBeNull();
  });

  it('can be saved with a name from the filters that are set', async () => {
    const { xfetch, notifications } = setup({ filters: { ...emptyItemFilters(), label: 'api', search: 'login' } });

    await userEvent.click(page.getByTestId('item-view-new'));
    await userEvent.fill(page.getByTestId('item-view-name'), '  Login work ');
    await userEvent.click(page.getByTestId('item-view-save'));

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/item-views', {
        method: 'POST',
        body: { name: 'Login work', shared: false, filters: { search: 'login', label: 'api' } },
      }),
    );
    await vi.waitFor(() => expect(notifications.success).toHaveBeenCalledWith('View saved.'));
  });

  it('are not offered to save when nothing is filtered', async () => {
    setup();

    await expect.element(page.getByTestId('item-views-select')).toBeVisible();
    expect(page.getByTestId('item-view-new').query()).toBeNull();
  });

  it('say when the name is taken', async () => {
    const { notifications } = setup({ filters: { ...emptyItemFilters(), label: 'api' }, failure: 'ITEM_VIEW_EXISTS' });

    await userEvent.click(page.getByTestId('item-view-new'));
    await userEvent.fill(page.getByTestId('item-view-name'), 'My bugs');
    await userEvent.click(page.getByTestId('item-view-save'));

    await vi.waitFor(() =>
      expect(notifications.danger).toHaveBeenCalledWith('You already have a view with that name.'),
    );
  });

  it('can be updated with the filters set now', async () => {
    const { xfetch, notifications, rerender } = setup();
    await userEvent.selectOptions(page.getByTestId('item-views-select'), 'v2');
    // the page applies the view, and then nothing is different
    await rerender({ filters: { ...emptyItemFilters(), flagged: 'true' } });
    expect(page.getByTestId('item-view-update').query()).toBeNull();

    await rerender({ filters: { ...emptyItemFilters(), flagged: 'true', label: 'api' } });
    await userEvent.click(page.getByTestId('item-view-update'));

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/item-views/v2', {
        method: 'PUT',
        body: { name: 'Flagged', shared: false, filters: { label: 'api', flagged: 'true' } },
      }),
    );
    await vi.waitFor(() => expect(notifications.success).toHaveBeenCalledWith('View updated.'));
  });

  it('can be deleted once confirmed', async () => {
    const { xfetch, notifications } = setup({ filters: { ...emptyItemFilters(), flagged: 'true' } });
    await userEvent.selectOptions(page.getByTestId('item-views-select'), 'v2');

    await userEvent.click(page.getByTestId('item-view-delete'));
    await userEvent.click(page.getByTestId('confirm-confirm'));

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/item-views/v2', { method: 'DELETE' }));
    await vi.waitFor(() => expect(notifications.success).toHaveBeenCalledWith('View deleted.'));
  });
});

describe('saved views with a layout', () => {
  const table: ItemLayout = {
    layout: 'table',
    sort: 'points',
    order: 'desc',
    groupBy: 'status',
    columns: ['key', 'title'],
  };
  const tableView = {
    id: 'v9',
    projectId: 'p1',
    name: 'Big first',
    filters: { typeId: 'bug', layout: 'table', sort: 'points', order: 'desc', groupBy: 'status', columns: 'key,title' },
  };

  it('keep the table, its sort, grouping and columns with the filters', async () => {
    const { xfetch } = setup({ filters: { ...emptyItemFilters(), typeId: 'bug' }, layout: table });

    await userEvent.click(page.getByTestId('item-view-new'));
    await userEvent.fill(page.getByTestId('item-view-name'), 'Big first');
    await userEvent.click(page.getByTestId('item-view-save'));

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/item-views', {
        method: 'POST',
        body: { name: 'Big first', shared: false, filters: tableView.filters },
      }),
    );
  });

  it('can be saved with no filters at all, as a table', async () => {
    setup({ layout: { ...defaultLayout(), layout: 'table' } });

    await expect.element(page.getByTestId('item-view-new')).toBeVisible();
  });

  it('bring their layout when chosen, then their filters', async () => {
    const { onApply, onApplyLayout } = setup({ views: [tableView] });

    await userEvent.selectOptions(page.getByTestId('item-views-select'), 'v9');

    expect(onApplyLayout).toHaveBeenCalledWith(table);
    expect(onApply).toHaveBeenCalledWith({ ...emptyItemFilters(), typeId: 'bug' });
    expect(onApplyLayout.mock.invocationCallOrder[0]).toBeLessThan(onApply.mock.invocationCallOrder[0]);
  });

  it('are the view shown only when the layout is the same too', async () => {
    const filters = { ...emptyItemFilters(), typeId: 'bug' };
    setup({ filters, views: [tableView], layout: table });
    await expect.element(page.getByTestId('item-views-select')).toHaveValue('v9');
  });

  it('can be updated when only the layout changed', async () => {
    setup({
      filters: { ...emptyItemFilters(), typeId: 'bug' },
      views: [tableView],
      layout: { ...table, sort: 'title' },
    });
    await userEvent.selectOptions(page.getByTestId('item-views-select'), 'v9');
    // the chosen view is now the current one, and the page's layout differs from it
    await expect.element(page.getByTestId('item-view-update')).toBeVisible();
  });

  it('are shared by project admins', async () => {
    const { xfetch } = setup({ canShare: true, filters: { ...emptyItemFilters(), label: 'api' } });

    await userEvent.click(page.getByTestId('item-view-new'));
    await userEvent.fill(page.getByTestId('item-view-name'), 'Release bugs');
    await userEvent.click(page.getByLabelText('Share with the project'));
    await userEvent.click(page.getByTestId('item-view-save'));

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/item-views', {
        method: 'POST',
        body: { name: 'Release bugs', shared: true, filters: { label: 'api' } },
      }),
    );
  });

  it('are shared with the project only by admins', async () => {
    setup({ filters: { ...emptyItemFilters(), label: 'api' } });

    await userEvent.click(page.getByTestId('item-view-new'));
    await expect.element(page.getByTestId('item-view-name')).toBeVisible();
    expect(page.getByLabelText('Share with the project').query()).toBeNull();
  });

  it('list the shared ones under their own heading', async () => {
    const team = { id: 'v7', projectId: 'p1', name: 'Release bugs', shared: true, filters: { label: 'bug' } };
    setup({ views: [team, ...saved] });

    await expect.element(page.getByTestId('item-views-select')).toBeVisible();
    const groups = [...document.querySelectorAll('optgroup')].map(group => group.label);
    expect(groups).toEqual(['Shared with the project', 'My views']);
  });

  it('are changed only by admins', async () => {
    const team = { id: 'v7', projectId: 'p1', name: 'Release bugs', shared: true, filters: { label: 'bug' } };
    const member = setup({ views: [team] });
    await userEvent.selectOptions(page.getByTestId('item-views-select'), 'v7');
    expect(page.getByTestId('item-view-delete').query()).toBeNull();
    expect(page.getByTestId('item-view-share-toggle').query()).toBeNull();
    expect(member.xfetch).toHaveBeenCalledTimes(1);
  });

  it('can stop being shared', async () => {
    const team = { id: 'v7', projectId: 'p1', name: 'Release bugs', shared: true, filters: { label: 'bug' } };
    const { xfetch } = setup({ views: [team], canShare: true });
    await userEvent.selectOptions(page.getByTestId('item-views-select'), 'v7');
    await userEvent.click(page.getByTestId('item-view-share-toggle'));

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/item-views/v7', {
        method: 'PUT',
        body: { name: 'Release bugs', shared: false, filters: { label: 'bug' } },
      }),
    );
  });
});
