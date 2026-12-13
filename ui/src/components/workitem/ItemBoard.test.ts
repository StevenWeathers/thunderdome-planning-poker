import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { afterEach, describe, expect, it, vi } from 'vitest';
import ItemBoard from './ItemBoard.svelte';
import { itemDrags, setItemDrag } from './itemDrags';
import { boardColumns } from './boardColumns';
import LL from '../../i18n/i18n-svelte';
import { get } from 'svelte/store';
import type { CustomField, ItemLookup, ItemLookups, WorkItem } from '../../types/workitem';

function status(overrides: Partial<ItemLookup>): ItemLookup {
  return {
    id: 'id',
    name: 'name',
    key: 'key',
    description: '',
    color: '',
    sortOrder: 10,
    category: 'todo',
    hierarchyLevel: 0,
    isGlobal: false,
    inherited: false,
    hidden: false,
    hiddenByParent: false,
    ...overrides,
  };
}

const lookups: ItemLookups = {
  types: [status({ id: 'story', name: 'Feature', category: '', hierarchyLevel: 1 })],
  statuses: [
    status({ id: 'review', name: 'In review', category: 'in_progress', sortOrder: 20 }),
    status({ id: 'done', name: 'Done', category: 'done' }),
    status({ id: 'doing', name: 'Doing', category: 'in_progress', sortOrder: 10 }),
    status({ id: 'next', name: 'Next', category: 'todo', sortOrder: 20 }),
    status({ id: 'backlog', name: 'Backlog', category: 'todo', sortOrder: 10 }),
    status({ id: 'old', name: 'Old', category: 'done', sortOrder: 5, hidden: true }),
  ],
  priorities: [],
};

const item = (id: string, statusId: string) =>
  ({
    id,
    itemKey: `APP-${id}`,
    title: `Item ${id}`,
    typeId: 'story',
    statusId,
    assignees: [],
    labels: [],
  }) as unknown as WorkItem;

describe('boardColumns', () => {
  const names = (columns: ReturnType<typeof boardColumns>) => columns.map(column => column.name);

  it('is the three categories by category, whatever the statuses', () => {
    const columns = boardColumns('category', lookups, [], get(LL));

    expect(columns.map(column => column.key)).toEqual(['todo', 'in_progress', 'done']);
    expect(columns.every(column => column.status === undefined)).toBe(true);
  });

  it('is a column for each status by status, by category and then as the statuses are ordered', () => {
    const columns = boardColumns('status', lookups, [], get(LL));

    expect(names(columns)).toEqual(['Backlog', 'Next', 'Doing', 'In review', 'Done']);
    expect(columns.map(column => column.key)).toEqual(['backlog', 'next', 'doing', 'review', 'done']);
    expect(columns.map(column => column.category)).toEqual(['todo', 'todo', 'in_progress', 'in_progress', 'done']);
  });

  it('keeps a hidden status while a card has it', () => {
    expect(names(boardColumns('status', lookups, [item('1', 'old')], get(LL)))).toContain('Old');
    expect(names(boardColumns('status', lookups, [item('1', 'done')], get(LL)))).not.toContain('Old');
  });
});

describe('ItemBoard by status', () => {
  function setup(props: Record<string, unknown> = {}) {
    const onMove = vi.fn();
    const onCreate = vi.fn();
    render(ItemBoard, {
      items: [item('1', 'backlog'), item('2', 'review'), item('3', 'review')],
      lookups,
      projectId: 'p1',
      onMove,
      onCreate,
      columnMode: 'status',
      ...props,
    });

    return { onMove, onCreate };
  }

  it('puts each card in the column of its status, with its category beside the name', async () => {
    setup();

    await expect
      .element(page.getByTestId('board-column-backlog').getByRole('link', { name: 'APP-1 Item 1' }))
      .toBeVisible();
    await expect
      .element(page.getByTestId('board-column-review').getByRole('link', { name: 'APP-2 Item 2' }))
      .toBeVisible();
    await expect
      .element(page.getByTestId('board-column-review').getByRole('link', { name: 'APP-3 Item 3' }))
      .toBeVisible();
    await expect.element(page.getByTestId('board-count-review')).toHaveTextContent('2');
    await expect.element(page.getByTestId('board-column-category-review')).toHaveAttribute('title', 'In progress');
  });

  it('sets the exact status a card is moved to with its own select', async () => {
    const { onMove } = setup();

    await userEvent.selectOptions(page.getByRole('combobox', { name: 'Status of APP-1' }), 'doing');

    expect(onMove).toHaveBeenCalledWith('1', { statusId: 'doing', afterId: '', beforeId: '' });
  });

  it('asks for a new item in the status of the column', async () => {
    const { onCreate } = setup();

    await userEvent.click(page.getByRole('button', { name: 'Create work item in Doing' }));

    expect(onCreate).toHaveBeenCalledWith('doing');
  });

  it('warns by the limit of a status, not of its category', async () => {
    setup({ limits: { in_progress: 1, review: 1, backlog: 5 } });

    await expect.element(page.getByTestId('board-count-review')).toHaveTextContent('2/1');
    await expect.element(page.getByTestId('board-count-review')).toHaveAttribute('data-limit-state', 'over');
    await expect.element(page.getByTestId('board-count-backlog')).toHaveTextContent('1/5');
    await expect.element(page.getByTestId('board-count-doing')).toHaveAttribute('data-limit-state', '');
  });

  it('keeps the columns in line with the rows of a swimlane', async () => {
    setup({
      swimlane: 'assignee',
      items: [
        { ...item('1', 'backlog'), assignees: [{ id: 'a', name: 'Ana' }] },
        { ...item('2', 'review'), assignees: [{ id: 'b', name: 'Bo' }] },
      ],
    });

    await expect.element(page.getByTestId('board-lane')).toHaveLength(2);
    // one cell for each status in every row
    await expect.element(page.getByTestId('board-lane').first().getByTestId('board-lane-backlog')).toBeVisible();
    // the board scrolls across, so the last may be out of sight
    await expect.element(page.getByTestId('board-lane').first().getByTestId('board-lane-done')).toBeInTheDocument();
    await expect.element(page.getByTestId('board-lane').last().getByTestId('board-lane-done')).toBeInTheDocument();
    await expect.element(page.getByTestId('board-scroll')).toHaveClass('overflow-x-auto');
    await expect.element(page.getByTestId('board-column-review-header')).toBeVisible();
  });
});

describe('ItemBoard by category', () => {
  it('has the three columns whatever the statuses', async () => {
    render(ItemBoard, {
      items: [item('1', 'backlog'), item('2', 'review')],
      lookups,
      projectId: 'p1',
      onMove: vi.fn(),
      onCreate: vi.fn(),
    });

    await expect.element(page.getByTestId('board-column-todo')).toBeVisible();
    await expect
      .element(page.getByTestId('board-column-in_progress').getByRole('link', { name: 'APP-2 Item 2' }))
      .toBeVisible();
    expect(page.getByTestId('board-column-backlog').query()).toBeNull();
    expect(page.getByTestId('board-column-category-todo').query()).toBeNull();
  });
});

describe('ItemBoard while someone drags a card', () => {
  function setup() {
    render(ItemBoard, {
      items: [item('1', 'backlog'), item('2', 'backlog')],
      lookups,
      projectId: 'p1',
      onMove: vi.fn(),
      onCreate: vi.fn(),
    });
  }

  afterEach(() => {
    itemDrags.clear();
  });

  it('marks the card with who has it and holds it still for everyone else', async () => {
    setItemDrag('someone', 'Ana', '1', true);
    setup();

    const cards = page.getByTestId('board-card');
    await expect.element(page.getByTestId('item-dragging')).toHaveTextContent('Ana moving');
    await expect.element(cards.first()).toHaveAttribute('data-dragged-by', 'someone');
    await expect.element(cards.first()).toHaveAttribute('inert');
    await expect.element(cards.nth(1)).not.toHaveAttribute('inert');
    expect(page.getByTestId('item-dragging').elements()).toHaveLength(1);
  });

  it('lets go once they drop it', async () => {
    setItemDrag('someone', 'Ana', '1', true);
    setup();
    await expect.element(page.getByTestId('item-dragging')).toBeVisible();

    setItemDrag('someone', 'Ana', '1', false);

    await expect.element(page.getByTestId('item-dragging')).not.toBeInTheDocument();
  });
});

describe('ItemBoard with custom fields', () => {
  const fieldId = '11111111-1111-4111-8111-111111111111';
  const risk = { id: fieldId, name: 'Risk', type: 'select', options: ['Low', 'High'], sortOrder: 1 } as CustomField;
  const cost = { id: 'cost', name: 'Cost', type: 'number', options: [], sortOrder: 2 } as CustomField;
  const withField = (id: string, itemId: string, value?: string | number) =>
    ({ ...item(id, itemId), customFields: value === undefined ? {} : { [fieldId]: value, cost: 5 } }) as WorkItem;

  function setup(props: Record<string, unknown> = {}) {
    render(ItemBoard, {
      items: [withField('1', 'backlog', 'High'), withField('2', 'backlog', 'Low'), withField('3', 'review')],
      lookups,
      projectId: 'p1',
      onMove: vi.fn(),
      onCreate: vi.fn(),
      customFields: [risk, cost],
      ...props,
    });
  }

  it('has a row for each choice in the order the field lists them, and one for the cards without', async () => {
    setup({ swimlane: `cf.${fieldId}` });

    const lanes = page.getByTestId('board-lane');
    await expect.element(lanes).toHaveLength(3);
    await expect.element(lanes.nth(0)).toHaveAccessibleName('Low');
    await expect.element(lanes.nth(1)).toHaveAccessibleName('High');
    await expect.element(lanes.nth(2)).toHaveAccessibleName('No Risk');
  });

  it('is the plain board for a field the project does not have', async () => {
    setup({ swimlane: 'cf.22222222-2222-4222-8222-222222222222' });

    expect(page.getByTestId('board-swimlanes').query()).toBeNull();
  });

  it('shows the chosen fields on the cards that have a value', async () => {
    setup({ cardFields: [fieldId, 'cost'] });

    await expect
      .element(page.getByTestId('board-card').first().getByTestId(`card-field-${fieldId}`))
      .toHaveTextContent('Risk: High');
    await expect
      .element(page.getByTestId('board-card').first().getByTestId('card-field-cost'))
      .toHaveTextContent('Cost: 5');
    // the card without a value has nothing to show
    expect(page.getByTestId('card-fields').elements()).toHaveLength(2);
  });
});
