import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import ItemViews from './ItemViews.svelte';
import { emptyItemFilters } from './itemFilters';

const saved = [
  { id: 'v1', projectId: 'p1', name: 'My bugs', filters: { assigneeId: 'u1', typeId: 'bug' } },
  { id: 'v2', projectId: 'p1', name: 'Flagged', filters: { flagged: 'true' } },
];

function setup({ filters = emptyItemFilters(), views = saved, failure = '' } = {}) {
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
  const screen = render(ItemViews, {
    filters,
    projectPrefix: '/api/projects/p1',
    xfetch: xfetch as any,
    notifications,
    onApply,
  });

  return { xfetch, notifications, onApply, rerender: screen.rerender };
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
        body: { name: 'Login work', filters: { search: 'login', label: 'api' } },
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
        body: { name: 'Flagged', filters: { label: 'api', flagged: 'true' } },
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
