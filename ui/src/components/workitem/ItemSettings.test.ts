import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import ItemSettings from './ItemSettings.svelte';
import type { ItemLookup, ItemLookups } from '../../types/workitem';

function entry(overrides: Partial<ItemLookup>): ItemLookup {
  return {
    id: 'id',
    name: 'name',
    key: 'key',
    description: '',
    color: '',
    sortOrder: 10,
    category: '',
    hierarchyLevel: 1,
    isGlobal: false,
    inherited: false,
    hidden: false,
    hiddenByParent: false,
    ...overrides,
  };
}

const lookups: ItemLookups = {
  types: [entry({ id: 'global', name: 'sub_task', key: 'sub-task', isGlobal: true, inherited: true })],
  statuses: [
    entry({ id: 'parent', name: 'From the org', inherited: true, hidden: true, hiddenByParent: true }),
    entry({ id: 'own', name: 'QA', sortOrder: 40, category: 'in_progress' }),
  ],
  priorities: [],
};

function setup(isEntityAdmin: boolean, failure?: string) {
  const xfetch = vi.fn((url: string, config?: any) => {
    if (failure && config?.method) {
      return Promise.reject([new Error(), { status: 409, json: () => Promise.resolve({ error: failure }) }]);
    }

    return Promise.resolve({ json: () => Promise.resolve({ data: lookups }) } as Response);
  });
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  render(ItemSettings, { xfetch, notifications, isEntityAdmin, apiPrefix: '/api/teams/1' });

  return { xfetch, notifications };
}

describe('ItemSettings', () => {
  it('translates global entries and explains where each comes from', async () => {
    const { xfetch } = setup(false);

    await expect.element(page.getByTestId('item-lookup-name').getByText('Sub-task', { exact: true })).toBeVisible();
    await expect.element(page.getByTestId('item-lookup-name').getByText('QA', { exact: true })).toBeVisible();
    await expect.element(page.getByText('Hidden by a parent')).toBeVisible();
    await expect.element(page.getByRole('cell', { name: 'In progress' })).toBeVisible();
    expect(xfetch).toHaveBeenCalledWith('/api/teams/1/item-lookups');
    expect(page.getByTestId('item-lookup-toggle-hidden').query()).toBeNull();
    expect(page.getByTestId('item-types-create').query()).toBeNull();
  });

  it('lets an admin hide entries, except those a parent hides', async () => {
    const { xfetch } = setup(true);

    await userEvent.click(page.getByRole('button', { name: 'Hide Sub-task' }));

    expect(xfetch).toHaveBeenCalledWith('/api/teams/1/item-lookups/types/global/hidden', {
      method: 'PUT',
      body: { hidden: true },
    });
    expect(page.getByRole('button', { name: 'Show From the org' }).query()).toBeNull();
  });

  it('creates a status after the existing ones', async () => {
    const { xfetch } = setup(true);
    await expect.element(page.getByTestId('item-lookup-name').getByText('QA', { exact: true })).toBeVisible();

    await userEvent.click(page.getByTestId('item-statuses-create'));
    await userEvent.fill(page.getByLabelText('Name'), 'Deployed');
    await userEvent.selectOptions(page.getByLabelText('Category'), 'done');
    await userEvent.click(page.getByTestId('item-lookup-save'));

    expect(xfetch).toHaveBeenCalledWith('/api/teams/1/item-lookups/statuses', {
      method: 'POST',
      body: { name: 'Deployed', color: '', description: '', sortOrder: 50, category: 'done' },
    });
  });

  it('says why a change was refused', async () => {
    const { notifications } = setup(true, 'ITEM_LOOKUP_REQUIRED');

    await userEvent.click(page.getByRole('button', { name: 'Hide QA' }));

    await vi.waitFor(() =>
      expect(notifications.danger).toHaveBeenCalledWith(
        'Keep at least one standard type, one Done status and one status that is not done.',
      ),
    );
  });
});
