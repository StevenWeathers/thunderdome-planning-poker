import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import ItemTable from './ItemTable.svelte';
import { defaultLayout, type ItemLayout } from './itemTable';
import type { ItemLookup } from '../../types/workitem';

const entry = (id: string, name: string): ItemLookup =>
  ({ id, name, key: id, description: '', color: '', sortOrder: 1, category: '', hierarchyLevel: 1 }) as ItemLookup;

const lookups = {
  types: [entry('bug', 'Bug'), entry('story', 'Story')],
  statuses: [entry('todo', 'Ready'), entry('done', 'Shipped')],
  priorities: [entry('high', 'Urgent')],
};

const item = (id: number, overrides: Record<string, unknown> = {}) => ({
  id: `i${id}`,
  projectId: 'p1',
  parentId: null,
  parentKey: '',
  itemKey: `APP-${id}`,
  title: `Item ${id}`,
  typeId: 'story',
  statusId: 'todo',
  priorityId: null,
  storyPoints: '',
  rank: `a${id}`,
  assignees: [],
  labels: [],
  createdAt: '2027-01-02T10:00:00Z',
  updatedAt: '2027-01-03T10:00:00Z',
  ...overrides,
});

function setup(layout: Partial<ItemLayout> = {}, items: any[] = [item(1), item(2)]) {
  const onSort = vi.fn();
  const onSelect = vi.fn();
  render(ItemTable, {
    items,
    lookups,
    projectId: 'p1',
    layout: { ...defaultLayout(), layout: 'table', ...layout },
    blocked: new Set(['i2']),
    selected: [],
    onSort,
    onSelect,
  });

  return { onSort, onSelect };
}

describe('ItemTable', () => {
  it('shows the chosen columns, with links to the items', async () => {
    setup({ columns: ['key', 'title', 'status'] });

    await expect.element(page.getByRole('columnheader', { name: /Key/ })).toBeVisible();
    await expect.element(page.getByRole('columnheader', { name: /Status/ })).toBeVisible();
    expect(page.getByRole('columnheader', { name: /Priority/ }).query()).toBeNull();
    await expect.element(page.getByRole('link', { name: 'Item 1' })).toBeVisible();
    expect(page.getByRole('link', { name: 'Item 1' }).element().getAttribute('href')).toMatch(/\/items\/i1$/);
    await expect.element(page.getByRole('link', { name: 'APP-2' })).toBeVisible();
    await expect.element(page.getByTestId('item-blocked')).toHaveTextContent('Blocked');
  });

  it('says which column is sorted, and which way', async () => {
    setup({ sort: 'title', order: 'desc' });

    await expect.element(page.getByRole('columnheader', { name: /Title/ })).toHaveAttribute('aria-sort', 'descending');
    expect(
      page
        .getByRole('columnheader', { name: /Status/ })
        .element()
        .getAttribute('aria-sort'),
    ).toBeNull();
  });

  it('asks for a sort when a header is pressed, but not on columns that can not be sorted', async () => {
    const { onSort } = setup({ columns: ['key', 'title', 'labels'] });

    await userEvent.click(page.getByTestId('sort-title'));
    expect(onSort).toHaveBeenCalledWith('title');
    expect(page.getByTestId('sort-labels').query()).toBeNull();
  });

  it('chooses an item', async () => {
    const { onSelect } = setup();

    await userEvent.click(page.getByRole('checkbox', { name: 'Select APP-1' }));
    expect(onSelect).toHaveBeenCalledWith(expect.objectContaining({ id: 'i1' }), true);
  });

  it('starts a group where its value changes, counting the items it holds', async () => {
    setup({ groupBy: 'type', columns: ['key', 'title'] }, [
      item(1, { typeId: 'bug' }),
      item(2, { typeId: 'bug' }),
      item(3, { typeId: 'story' }),
    ]);

    const groups = page.getByTestId('item-group');
    await expect.element(groups.first()).toHaveTextContent('Bug (2)');
    await expect.element(groups.last()).toHaveTextContent('Story (1)');
    expect(groups.elements()).toHaveLength(2);
  });

  it('words a group of items with no value', async () => {
    setup({ groupBy: 'sprint', columns: ['key'] }, [item(1)]);

    await expect.element(page.getByTestId('item-group')).toHaveTextContent('No sprint (1)');
  });
});
