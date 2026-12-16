import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import ItemLinks from './ItemLinks.svelte';

const linked = (id: string, projectId: string, extra: Record<string, any> = {}) => ({
  id,
  projectId,
  projectName: projectId === 'p1' ? 'Website' : 'Platform',
  itemKey: id.toUpperCase(),
  title: `Item ${id}`,
  status: { name: 'to_do', key: 'to-do', isGlobal: true, color: '', category: 'todo' },
  archived: false,
  ...extra,
});

const links = [
  { id: 'l1', relation: 'relatesTo', item: linked('app-2', 'p1') },
  { id: 'l2', relation: 'blockedBy', item: linked('core-7', 'p2', { archived: true }) },
];

function setup({ data = links, readOnly = false, addError = '', isRequirement = false } = {}) {
  const xfetch = vi.fn((url: string, config?: any) => {
    if (config?.method === 'POST' && addError) {
      return Promise.reject([new Error(), { json: () => Promise.resolve({ error: addError }) }]);
    }
    const body = url.includes('link-candidates') ? { data: [linked('core-9', 'p2')] } : { data };

    return Promise.resolve({ json: () => Promise.resolve(body) } as Response);
  });
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  const onChange = vi.fn();
  render(ItemLinks, {
    xfetch,
    notifications,
    projectPrefix: '/api/projects/p1',
    projectId: 'p1',
    itemId: 'i1',
    readOnly,
    isRequirement,
    onChange,
  });

  return { xfetch, notifications, onChange };
}

describe('ItemLinks', () => {
  it('groups links by relation, naming other projects', async () => {
    setup();

    const here = page.getByTestId('item-links-relatesTo');
    await expect
      .element(here.getByRole('link', { name: 'APP-2 Item app-2' }))
      .toHaveAttribute('href', '/projects/p1/items/app-2');
    expect(here.getByText('Website').query()).toBeNull();

    const there = page.getByTestId('item-links-blockedBy');
    await expect
      .element(there.getByRole('link', { name: 'CORE-7 Item core-7' }))
      .toHaveAttribute('href', '/projects/p2/items/core-7');
    await expect.element(there.getByText('Platform')).toBeVisible();
    await expect.element(there.getByText('Archived')).toBeVisible();
    await expect.element(there.getByText('To Do')).toBeVisible();
  });

  it('links to the dependency graph of an item that blocks or is blocked', async () => {
    setup();

    await expect
      .element(page.getByTestId('item-dependency-graph'))
      .toHaveAttribute('href', '/projects/p1/dependencies?scope=item&itemId=i1');
  });

  it('has no dependency graph to offer for items that only relate', async () => {
    setup({ data: [links[0]] });

    await expect.element(page.getByTestId('item-links')).toBeVisible();
    expect(page.getByTestId('item-dependency-graph').query()).toBeNull();
  });

  it('shows only the key of an item that can not be opened', async () => {
    setup({
      data: [{ id: 'l3', relation: 'blockedBy', item: { itemKey: 'SEC-3', restricted: true } as any }],
    });

    const row = page.getByTestId('item-link');
    await expect.element(row).toHaveTextContent("SEC-3 In a project you can't open");
    expect(row.getByRole('link').query()).toBeNull();
    expect(row.getByRole('button').query()).toBeNull();
  });

  it('links the item chosen from a search', async () => {
    const { xfetch, onChange } = setup({ data: [] });

    await userEvent.click(page.getByTestId('item-add-link'));
    await userEvent.selectOptions(page.getByRole('combobox', { name: 'Link type' }), 'blocks');
    await userEvent.fill(page.getByRole('combobox', { name: 'Item to link' }), 'core');
    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/items/i1/link-candidates?search=core'),
    );
    await userEvent.click(page.getByRole('option', { name: /CORE-9/ }));

    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/items/i1/links', {
      method: 'POST',
      body: { relation: 'blocks', itemId: 'core-9' },
    });
    await vi.waitFor(() => expect(onChange).toHaveBeenCalled());
    expect(page.getByRole('combobox', { name: 'Item to link' }).query()).toBeNull();
  });

  it('says when the items are linked already', async () => {
    const { notifications } = setup({ data: [], addError: 'ITEM_RELATION_EXISTS' });

    await userEvent.click(page.getByTestId('item-add-link'));
    await userEvent.click(page.getByRole('option', { name: /CORE-9/ }));

    await vi.waitFor(() => expect(notifications.danger).toHaveBeenCalledWith('These items are already linked.'));
  });

  it('offers work the links to requirements, and requirements the links to work', async () => {
    setup({ data: [], isRequirement: false });
    await userEvent.click(page.getByTestId('item-add-link'));
    const work = page.getByRole('combobox', { name: 'Link type' });
    await expect.element(work.getByRole('option', { name: 'Satisfies' })).toBeInTheDocument();
    await expect.element(work.getByRole('option', { name: 'Verifies' })).toBeInTheDocument();
    expect(work.getByRole('option', { name: 'Satisfied by' }).query()).toBeNull();
  });

  it('offers a requirement the work that satisfies it and the requirements it derives from', async () => {
    setup({ data: [], isRequirement: true });
    await userEvent.click(page.getByTestId('item-add-link'));
    const requirement = page.getByRole('combobox', { name: 'Link type' });
    await expect.element(requirement.getByRole('option', { name: 'Satisfied by' })).toBeInTheDocument();
    await expect.element(requirement.getByRole('option', { name: 'Derived from' })).toBeInTheDocument();
    expect(requirement.getByRole('option', { name: 'Satisfies' }).query()).toBeNull();
  });

  it('says when the items can not be linked that way', async () => {
    const { notifications } = setup({ data: [], addError: 'ITEM_RELATION_INVALID' });

    await userEvent.click(page.getByTestId('item-add-link'));
    await userEvent.click(page.getByRole('option', { name: /CORE-9/ }));

    await vi.waitFor(() =>
      expect(notifications.danger).toHaveBeenCalledWith(expect.stringContaining("can't be linked that way")),
    );
  });

  it('removes a link', async () => {
    const { xfetch, onChange } = setup();

    await userEvent.click(page.getByRole('button', { name: 'Remove link to APP-2' }));

    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/items/i1/links/l1', { method: 'DELETE' });
    await vi.waitFor(() => expect(onChange).toHaveBeenCalled());
  });

  it('only lists the links when read only', async () => {
    setup({ readOnly: true });

    await expect.element(page.getByTestId('item-links')).toBeVisible();
    expect(page.getByTestId('item-add-link').query()).toBeNull();
    expect(page.getByRole('button', { name: 'Remove link to APP-2' }).query()).toBeNull();
  });
});
