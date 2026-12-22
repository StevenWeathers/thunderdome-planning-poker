import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import ProjectBoard from './ProjectBoard.svelte';
import { user } from '../../stores';
import { emptyItemFilters, writeFiltersToAddress } from '../../components/workitem/itemFilters';
import { writeBoardViewToAddress } from '../../components/workitem/boardView';
import type { ItemLookup } from '../../types/workitem';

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

const lookups = {
  types: [entry({ id: 'story', name: 'Feature' })],
  statuses: [
    entry({ id: 'ready', name: 'Ready', category: 'todo' }),
    entry({ id: 'building', name: 'Building', category: 'in_progress', hidden: true }),
    entry({ id: 'shipped', name: 'Shipped', category: 'done' }),
    entry({ id: 'dropped', name: 'Dropped', category: 'done' }),
  ],
  priorities: [],
};

const item = (id: string, statusId: string) => ({
  id,
  itemKey: `APP-${id}`,
  title: `Item ${id}`,
  typeId: 'story',
  statusId,
  priorityId: null,
  assignees: [],
});

const items = [item('1', 'ready'), item('2', 'building'), item('3', 'shipped')];

const sprint = (id: string, name: string, state: string) => ({
  id,
  name,
  goal: 'Ship it',
  startDate: '2026-01-01',
  endDate: '2099-01-01',
  state,
  completedAt: null,
  progress: { toDo: 2, inProgress: 0, done: 1, points: 0, donePoints: 0, unestimated: 0 },
});

function setup({
  count = items.length,
  failMove = false,
  sprints = [] as any[],
  workflows = [] as any[],
  failure = '',
  limits = {} as Record<string, number>,
  columnMode = 'category',
  backlogStatusIds = [] as string[],
  canManage = false,
  rows = items as any[],
  ages = { ageDays: {}, slowAfterDays: null } as { ageDays: Record<string, number>; slowAfterDays: number | null },
  boards = [] as any[],
} = {}) {
  const xfetch = vi.fn((url: string, config?: any) => {
    if (config?.method === 'PUT' && /(board-limits|board-settings|\/limits|\/settings)$/.test(url)) {
      return Promise.resolve({ json: () => Promise.resolve({ data: config.body }) } as Response);
    }
    if (config?.method === 'PUT') {
      return failMove
        ? Promise.reject([new Error(), { status: 400, json: () => Promise.resolve({ error: failure }) }])
        : Promise.resolve({ json: () => Promise.resolve({}) } as Response);
    }
    if (url === '/api/projects/p1/sprints') {
      return Promise.resolve({ json: () => Promise.resolve({ data: sprints }) } as Response);
    }
    if (config?.method === 'POST') {
      return Promise.resolve({ json: () => Promise.resolve({ data: items[0] }) } as Response);
    }
    const responses: Record<string, any> = {
      '/api/projects/p1': { data: { name: 'App' }, meta: { canManage, disabledFeatures: ['cycles', 'pitches'] } },
      '/api/projects/p1/board-limits': { data: limits },
      '/api/projects/p1/boards': { data: boards },
      '/api/projects/p1/boards/b2/limits': { data: { done: 4 } },
      '/api/projects/p1/boards/b2/settings': { data: { columnMode: 'status', backlogStatusIds: [] } },
      '/api/projects/p1/board-settings': { data: { columnMode, backlogStatusIds } },
      '/api/projects/p1/item-options': { data: lookups },
      '/api/projects/p1/item-workflow': { data: workflows },
      '/api/projects/p1/assignable-users': { data: [{ id: 'u1', name: 'Sam' }] },
      '/api/projects/p1/item-labels': { data: ['api'] },
      '/api/projects/p1/releases': { data: [] },
      '/api/projects/p1/sprints': { data: [] },
      '/api/projects/p1/item-blockers': {
        data: { '2': [{ id: 'x1', itemKey: 'APP-9', title: 'Upstream', restricted: false }] },
      },
      '/api/projects/p1/card-ages': { data: ages },
      '/api/projects/p1/item-views': { data: [] },
    };
    const body = responses[url] ?? { data: rows, meta: { count } };

    return Promise.resolve({ json: () => Promise.resolve(body) } as Response);
  });
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  render(ProjectBoard, { xfetch, notifications, router: { route: vi.fn() }, projectId: 'p1' });
  const column = (category: string) => page.getByTestId(`board-column-${category}`);

  return { xfetch, notifications, column };
}

describe('ProjectBoard', () => {
  beforeEach(() => {
    user.create({ id: 'u1', name: 'Sam', rank: 'REGISTERED' } as any);
    // earlier tests leave their filters in the address
    writeFiltersToAddress(emptyItemFilters());
    writeBoardViewToAddress({ swimlane: '', unassigned: false, blocked: false, older: false, columns: '' });
  });

  const sam = { id: 'u1', name: 'Sam' };
  const ana = { id: 'u2', name: 'Ana' };
  const owned = (id: string, statusId: string, assignees: any[], parent?: { id: string; key: string }) => ({
    ...item(id, statusId),
    assignees,
    parentId: parent?.id ?? null,
    parentKey: parent?.key ?? '',
  });

  it("shows the board asked for in the address, with its own limits and its team's sprint", async () => {
    const board = (id: string, name: string, extra = {}) => ({ id, name, isDefault: false, teamId: null, ...extra });
    window.history.replaceState(null, '', '?board=b2');
    const { xfetch } = setup({
      boards: [board('b1', 'Board', { isDefault: true }), board('b2', 'Red', { teamId: 't1' })],
      sprints: [
        { ...sprint('s1', 'Whole', 'active'), teamId: null, teamName: '' },
        { ...sprint('s2', 'Red 1', 'active'), teamId: 't1', teamName: 'Red' },
      ],
    });

    await expect.element(page.getByLabelText('Show board')).toHaveValue('b2');
    await vi.waitFor(() => {
      expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/boards/b2/limits');
      expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/boards/b2/settings');
      expect(xfetch).toHaveBeenCalledWith(expect.stringContaining('boardId=b2'));
      expect(xfetch).toHaveBeenCalledWith(expect.stringContaining('sprintId=s2'));
    });

    await userEvent.selectOptions(page.getByLabelText('Show board'), 'b1');
    expect(window.location.search).not.toContain('board=');
    window.history.replaceState(null, '', window.location.pathname);
  });

  it('says what its board filters by, and leaves those filters out of the page', async () => {
    const board = (id: string, name: string, extra = {}) => ({ id, name, isDefault: false, teamId: null, ...extra });
    window.history.replaceState(null, '', '?board=b2');
    setup({
      boards: [board('b1', 'Board', { isDefault: true }), board('b2', 'Red', { filters: { assigneeId: 'u1' } })],
    });

    await expect.element(page.getByTestId('board-filters')).toHaveTextContent('Filtered by this board: Sam');
    expect(page.getByLabelText('All assignees').query()).toBeNull();
    await expect.element(page.getByLabelText('All types')).toBeVisible();
    window.history.replaceState(null, '', window.location.pathname);
  });

  it('changes the chosen cards together', async () => {
    const { xfetch, notifications } = setup();
    await expect.element(page.getByRole('checkbox', { name: 'Select APP-1' })).toBeVisible();
    expect(page.getByTestId('bulk-edit').query()).toBeNull();

    await userEvent.click(page.getByRole('checkbox', { name: 'Select APP-1' }));
    await userEvent.click(page.getByRole('checkbox', { name: 'Select APP-3' }));
    await expect.element(page.getByRole('status').getByText('2 selected')).toBeVisible();
    await userEvent.click(page.getByTestId('bulk-edit'));
    const dialog = page.getByRole('dialog');
    await dialog.getByLabelText('Original estimate (hours)').fill('4');
    await userEvent.click(page.getByTestId('bulk-apply'));

    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/item-bulk', {
      method: 'PUT',
      body: { itemIds: ['1', '3'], originalEstimateHours: 4 },
    });
    await expect.poll(() => notifications.success.mock.calls.length).toBe(1);
    // the selection starts over
    await expect.poll(() => page.getByTestId('bulk-edit').query()).toBeNull();
  });

  it('clears the selection on request', async () => {
    setup();

    await userEvent.click(page.getByRole('checkbox', { name: 'Select APP-1' }));
    await expect.element(page.getByTestId('bulk-edit')).toBeVisible();
    await userEvent.click(page.getByRole('button', { name: 'Clear selection' }));

    expect(page.getByTestId('bulk-edit').query()).toBeNull();
  });

  it('links to the Kanban guide', async () => {
    setup();

    await expect
      .element(page.getByRole('link', { name: 'New to Kanban? Read the guide' }))
      .toHaveAttribute('href', '/guides/kanban');
  });

  it('marks a column at or over its limit without stopping anything', async () => {
    const rows = [item('1', 'ready'), item('2', 'ready'), item('3', 'ready')];
    setup({ rows, limits: { todo: 3, done: 1 } });

    const count = (category: string) => page.getByTestId(`board-count-${category}`);
    await expect.element(count('todo')).toHaveTextContent('3/3');
    await expect.element(count('todo')).toHaveAttribute('data-limit-state', 'at');
    await expect.element(page.getByText('At the limit of 3 cards')).toBeInTheDocument();
    await expect.element(count('done')).toHaveTextContent('0/1');
    await expect.element(count('done')).toHaveAttribute('data-limit-state', '');
    // a column without a limit shows its count alone
    await expect.element(count('in_progress')).toHaveTextContent(/^\s*0\s*$/);
  });

  it('warns when a column is over its limit', async () => {
    setup({ rows: [item('1', 'ready'), item('2', 'ready')], limits: { todo: 1 } });

    await expect.element(page.getByTestId('board-count-todo')).toHaveAttribute('data-limit-state', 'over');
    await expect.element(page.getByText('Over the limit of 1 cards')).toBeInTheDocument();
  });

  it('lets only those who manage the project set the limits', async () => {
    setup({ limits: { todo: 3 } });
    await expect.element(page.getByTestId('item-create')).toBeVisible();
    expect(page.getByTestId('board-limits-edit').query()).toBeNull();
  });

  it('saves the limits, leaving a column without one empty', async () => {
    const { xfetch, notifications } = setup({ canManage: true, limits: { todo: 3 } });

    await userEvent.click(page.getByTestId('board-limits-edit'));
    const todo = page.getByRole('dialog').getByLabelText('To do');
    await expect.element(todo).toHaveValue('3');
    await userEvent.fill(page.getByRole('dialog').getByLabelText('In progress'), '2');
    await userEvent.fill(todo, '');
    await userEvent.click(page.getByTestId('board-limits-save'));

    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/board-limits', { method: 'PUT', body: { in_progress: 2 } });
    await vi.waitFor(() => expect(notifications.success).toHaveBeenCalledWith('The limits were saved.'));
    await expect.element(page.getByTestId('board-count-in_progress')).toHaveTextContent('1/2');
  });

  it('saves whether full columns are blocked as a setting of the board', async () => {
    const { xfetch, notifications } = setup({ canManage: true, limits: { todo: 3 } });

    await userEvent.click(page.getByTestId('board-limits-edit'));
    const block = page.getByRole('checkbox', { name: 'Block moving cards into a full column' });
    await expect.element(block).not.toBeChecked();
    await userEvent.click(block);
    await userEvent.click(page.getByTestId('board-limits-save'));

    await vi.waitFor(() => expect(notifications.success).toHaveBeenCalledWith('The limits were saved.'));
    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/board-settings', {
      method: 'PUT',
      body: { columnMode: 'category', blockFullColumns: true },
    });
  });

  it('names the board and the limit when a full column refuses a card', async () => {
    const { notifications } = setup({ failMove: true, failure: 'BOARD_COLUMN_FULL:3:Red: ours' });

    await userEvent.selectOptions(page.getByRole('combobox', { name: 'Status of APP-1' }), 'dropped');

    await vi.waitFor(() =>
      expect(notifications.danger).toHaveBeenCalledWith(
        'A column of the board “Red: ours” is full, at its limit of 3 cards.',
      ),
    );
  });

  it('refuses a limit that is not a whole number from 1 to 999', async () => {
    const { xfetch } = setup({ canManage: true });

    await userEvent.click(page.getByTestId('board-limits-edit'));
    await userEvent.fill(page.getByRole('dialog').getByLabelText('To do'), '0');

    await expect
      .element(page.getByRole('dialog').getByRole('alert'))
      .toHaveTextContent('Enter a whole number from 1 to 999');
    await expect.element(page.getByTestId('board-limits-save')).toBeDisabled();
    expect(xfetch).not.toHaveBeenCalledWith(
      '/api/projects/p1/board-limits',
      expect.objectContaining({ method: 'PUT' }),
    );
  });

  it('groups the cards in a row for each assignee, and one for nobody', async () => {
    const rows = [owned('1', 'ready', [sam]), owned('2', 'shipped', [ana, sam]), owned('3', 'ready', [])];
    setup({ rows });

    await userEvent.selectOptions(page.getByRole('combobox', { name: 'Swimlanes' }), 'assignee');

    const lanes = page.getByTestId('board-lane');
    await expect.element(lanes).toHaveLength(3);
    // rows are ordered by name, those with nobody last, and a card goes in the row of its first assignee
    await expect.element(lanes.nth(0).getByRole('button', { name: /Ana/ })).toBeVisible();
    await expect.element(lanes.nth(0).getByRole('link', { name: 'APP-2 Item 2' })).toBeVisible();
    await expect.element(lanes.nth(1).getByRole('link', { name: 'APP-1 Item 1' })).toBeVisible();
    await expect.element(lanes.nth(2).getByRole('button', { name: /Unassigned/ })).toBeVisible();
    expect(window.location.search).toContain('swimlane=assignee');
  });

  it('groups the cards by their parent epic and hides a row on request', async () => {
    const epic = { id: 'e1', key: 'APP-9' };
    setup({ rows: [owned('1', 'ready', [], epic), owned('2', 'ready', [])] });

    await userEvent.selectOptions(page.getByRole('combobox', { name: 'Swimlanes' }), 'epic');

    const first = page.getByTestId('board-lane').nth(0);
    await expect.element(first.getByRole('button', { name: /APP-9/ })).toHaveAttribute('aria-expanded', 'true');
    await expect
      .element(
        page
          .getByTestId('board-lane')
          .nth(1)
          .getByRole('button', { name: /No epic/ }),
      )
      .toBeVisible();

    await userEvent.click(first.getByRole('button', { name: /APP-9/ }));

    expect(first.getByRole('link', { name: 'APP-1 Item 1' }).query()).toBeNull();
    await expect.element(first.getByRole('button', { name: /APP-9/ })).toHaveAttribute('aria-expanded', 'false');
  });

  it('keeps only the cards nobody has, or something blocks, with the quick filters', async () => {
    setup({ rows: [owned('1', 'ready', [sam]), owned('2', 'ready', []), owned('3', 'ready', [])] });
    await expect.element(page.getByRole('link', { name: 'APP-1 Item 1' })).toBeVisible();

    await userEvent.click(page.getByRole('button', { name: 'Unassigned' }));
    expect(page.getByRole('link', { name: 'APP-1 Item 1' }).query()).toBeNull();
    await expect.element(page.getByRole('link', { name: 'APP-2 Item 2' })).toBeVisible();

    // the blocked items are those the server names, here item 2
    await userEvent.click(page.getByRole('button', { name: 'Blocked' }));
    expect(page.getByRole('link', { name: 'APP-3 Item 3' }).query()).toBeNull();
    await expect.element(page.getByRole('link', { name: 'APP-2 Item 2' })).toBeVisible();
    expect(window.location.search).toContain('unassigned=true');

    await userEvent.click(page.getByRole('button', { name: 'Unassigned' }));
    await userEvent.click(page.getByRole('button', { name: 'Blocked' }));
    await expect.element(page.getByRole('link', { name: 'APP-1 Item 1' })).toBeVisible();
  });

  it('asks the server for the items of the person, or flagged ones', async () => {
    const { xfetch } = setup();
    await expect.element(page.getByTestId('item-create')).toBeVisible();

    await userEvent.click(page.getByRole('button', { name: 'My items' }));
    expect(xfetch).toHaveBeenLastCalledWith(
      '/api/projects/p1/items?limit=1000&hideBacklog=true&hideOldDone=true&assigneeId=u1',
    );
    await expect.element(page.getByRole('button', { name: 'My items' })).toHaveAttribute('aria-pressed', 'true');

    await userEvent.click(page.getByRole('button', { name: 'Flagged', exact: true }));
    expect(xfetch).toHaveBeenLastCalledWith(
      '/api/projects/p1/items?limit=1000&hideBacklog=true&hideOldDone=true&assigneeId=u1&flagged=true',
    );

    await userEvent.click(page.getByRole('button', { name: 'My items' }));
    expect(xfetch).toHaveBeenLastCalledWith(
      '/api/projects/p1/items?limit=1000&hideBacklog=true&hideOldDone=true&flagged=true',
    );
  });

  it('brings back the older done cards, which the server otherwise leaves out', async () => {
    const { xfetch } = setup();
    await expect.element(page.getByTestId('item-create')).toBeVisible();
    const toggle = page.getByRole('button', { name: 'Show older done' });

    await userEvent.click(toggle);
    expect(xfetch).toHaveBeenLastCalledWith('/api/projects/p1/items?limit=1000&hideBacklog=true');
    await expect.element(toggle).toHaveAttribute('aria-pressed', 'true');
    expect(window.location.search).toContain('older=true');

    await userEvent.click(toggle);
    expect(xfetch).toHaveBeenLastCalledWith('/api/projects/p1/items?limit=1000&hideBacklog=true&hideOldDone=true');
    expect(window.location.search).not.toContain('older');
  });

  it('shows how long cards in progress have been going, marking the slow ones', async () => {
    const rows = [item('1', 'building'), item('2', 'building'), item('3', 'shipped')];
    setup({ rows, ages: { ageDays: { '1': 3.7, '2': 12.2, '3': 40 }, slowAfterDays: 8 } });

    const ages = page.getByTestId('card-age');
    // a done card shows none, whatever the server says
    await expect.element(ages).toHaveLength(2);
    await expect.element(ages.nth(0)).toHaveTextContent('3d');
    await expect.element(ages.nth(0)).toHaveAttribute('data-slow', 'false');
    await expect.element(ages.nth(1)).toHaveTextContent('12d');
    await expect.element(ages.nth(1)).toHaveAttribute('data-slow', 'true');
    await expect
      .element(ages.nth(1))
      .toHaveAttribute('title', 'Days since work started: 12, longer than most work takes');
  });

  it('marks no card as slow until enough work has finished to say', async () => {
    setup({ ages: { ageDays: { '2': 400 }, slowAfterDays: null } });

    await expect.element(page.getByTestId('card-age')).toHaveAttribute('data-slow', 'false');
  });

  it('has no column for a backlog status, and gives To do cards one that is not', async () => {
    const { xfetch } = setup({ columnMode: 'status', backlogStatusIds: ['ready'], rows: [item('3', 'shipped')] });

    await expect.element(page.getByTestId('board-column-shipped')).toBeVisible();
    await expect.poll(() => page.getByTestId('board-column-ready').query()).toBeNull();
    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/items?limit=1000&hideBacklog=true&hideOldDone=true');
  });

  it('keeps the column of a backlog status while a card of the sprint has it', async () => {
    setup({ columnMode: 'status', backlogStatusIds: ['ready'], rows: [item('1', 'ready')] });

    await expect.element(page.getByTestId('board-column-ready')).toBeVisible();
  });

  it('puts each item in the column of its status category', async () => {
    const { xfetch, column } = setup();

    await expect.element(column('todo').getByRole('link', { name: 'APP-1 Item 1' })).toBeVisible();
    // an item keeps its place when its status is hidden
    await expect.element(column('in_progress').getByRole('link', { name: 'APP-2 Item 2' })).toBeVisible();
    await expect.element(column('done').getByRole('link', { name: 'APP-3 Item 3' })).toBeVisible();
    await expect.element(column('in_progress').getByText('No status is offered here.')).toBeVisible();
    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/items?limit=1000&hideBacklog=true&hideOldDone=true');
    expect(page.getByText('Showing the first').query()).toBeNull();
  });

  it('changes a status from its card, offering hidden ones only to the card using one', async () => {
    const { xfetch } = setup();
    const select = page.getByRole('combobox', { name: 'Status of APP-1' });
    await expect.element(select).toBeVisible();
    expect(select.getByRole('option', { name: 'Building' }).query()).toBeNull();

    await userEvent.selectOptions(select, 'dropped');

    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/items/1/move', {
      method: 'PUT',
      body: { statusId: 'dropped', afterId: '', beforeId: '' },
    });
  });

  it('reloads and says so when a move fails', async () => {
    const { xfetch, notifications } = setup({ failMove: true });
    const select = page.getByRole('combobox', { name: 'Status of APP-1' });
    await expect.element(select).toBeVisible();
    const loads = () => xfetch.mock.calls.filter(([url]) => url.includes('/items?')).length;
    const before = loads();

    await userEvent.selectOptions(select, 'shipped');

    await vi.waitFor(() => expect(notifications.danger).toHaveBeenCalledWith("Couldn't move the work item."));
    expect(loads()).toBe(before + 1);
    await expect.element(select).toHaveValue('ready');
  });

  it("offers only the statuses the item's workflow leads to", async () => {
    setup({
      workflows: [
        {
          typeId: 'story',
          transitions: [{ fromStatusId: 'ready', toStatusId: 'shipped' }],
          requirements: [],
          inherited: false,
        },
      ],
    });
    const select = page.getByRole('combobox', { name: 'Status of APP-1' });
    await expect.element(select).toBeVisible();

    await expect.element(select.getByRole('option', { name: 'Shipped' })).toBeInTheDocument();
    expect(select.getByRole('option', { name: 'Dropped' }).query()).toBeNull();
    // an item with no transitions listed from its status can still go anywhere
    const free = page.getByRole('combobox', { name: 'Status of APP-3' });
    await expect.element(free.getByRole('option', { name: 'Dropped' })).toBeInTheDocument();
  });

  it('says which fields a move needs when the workflow refuses it', async () => {
    const { notifications } = setup({ failMove: true, failure: 'ITEM_FIELDS_REQUIRED:assignee,storyPoints' });
    const select = page.getByRole('combobox', { name: 'Status of APP-1' });
    await expect.element(select).toBeVisible();

    await userEvent.selectOptions(select, 'shipped');

    await vi.waitFor(() =>
      expect(notifications.danger).toHaveBeenCalledWith(
        'Fill in Assignees, Story points before moving to this status.',
      ),
    );
  });

  it.each([
    ['the button above the board', () => page.getByTestId('item-create'), 'ready'],
    ['the done column', () => page.getByRole('button', { name: 'Create work item in Done' }), 'shipped'],
  ])('creates an item from %s, then shows it', async (_, button, statusId) => {
    const { xfetch } = setup();
    await expect.element(button()).toBeVisible();
    const loads = () =>
      xfetch.mock.calls.filter(([url]) => url === '/api/projects/p1/items?limit=1000&hideBacklog=true&hideOldDone=true')
        .length;

    await userEvent.click(button());
    await userEvent.fill(page.getByRole('dialog').getByLabelText('Title'), 'New work');
    const before = loads();
    await userEvent.click(page.getByTestId('item-save'));

    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/items', {
      method: 'POST',
      body: expect.objectContaining({ title: 'New work', statusId }),
    });
    // the form asks for every item to offer as parents, the board reloads after
    await vi.waitFor(() => expect(loads()).toBeGreaterThan(before));
    await vi.waitFor(() => expect(page.getByRole('dialog').query()).toBeNull());
  });

  it('offers no new item in a column without a status', async () => {
    setup();

    await expect.element(page.getByRole('button', { name: 'Create work item in To do' })).toBeVisible();
    expect(page.getByRole('button', { name: 'Create work item in In progress' }).query()).toBeNull();
  });

  it('filters by type and assignee only', async () => {
    const { xfetch } = setup();
    await expect.element(page.getByRole('combobox', { name: 'All assignees' })).toBeVisible();
    expect(page.getByRole('combobox', { name: 'All statuses' }).query()).toBeNull();
    expect(page.getByRole('searchbox').query()).toBeNull();

    await userEvent.selectOptions(page.getByRole('combobox', { name: 'All assignees' }), 'u1');

    expect(xfetch).toHaveBeenLastCalledWith(
      '/api/projects/p1/items?limit=1000&hideBacklog=true&hideOldDone=true&assigneeId=u1',
    );
  });

  it('marks the cards that are blocked', async () => {
    const { column } = setup();

    await expect.element(column('in_progress').getByTestId('item-blocked')).toBeVisible();
    await expect.element(column('in_progress').getByTestId('item-blocked')).toHaveTextContent('Blocked by APP-9');
    expect(column('todo').getByTestId('item-blocked').query()).toBeNull();
  });

  it('shows the active sprint by default, with a choice of all items or a planned one', async () => {
    const { xfetch } = setup({ sprints: [sprint('s1', 'Sprint 1', 'active'), sprint('s2', 'Sprint 2', 'planned')] });
    const select = page.getByRole('combobox', { name: 'Sprint shown on the board' });

    await expect.element(select).toHaveValue('s1');
    await expect.element(page.getByTestId('board-sprint').getByText('Ship it')).toBeVisible();
    await expect.element(page.getByTestId('board-sprint').getByText(/days left/)).toBeVisible();
    expect(xfetch).toHaveBeenCalledWith(
      '/api/projects/p1/items?limit=1000&hideBacklog=true&hideOldDone=true&sprintId=s1',
    );

    await userEvent.selectOptions(select, '');
    expect(xfetch).toHaveBeenLastCalledWith('/api/projects/p1/items?limit=1000&hideBacklog=true&hideOldDone=true');
    expect(page.getByTestId('board-sprint').query()).toBeNull();

    await userEvent.selectOptions(select, 's2');
    expect(xfetch).toHaveBeenLastCalledWith(
      '/api/projects/p1/items?limit=1000&hideBacklog=true&hideOldDone=true&sprintId=s2',
    );
    // only the running one can be completed
    expect(page.getByTestId('sprint-complete').query()).toBeNull();
  });

  it('creates items in the sprint shown, and completes it', async () => {
    const { xfetch } = setup({ sprints: [sprint('s1', 'Sprint 1', 'active')] });

    await userEvent.click(page.getByTestId('item-create'));
    await userEvent.fill(page.getByRole('dialog').getByLabelText('Title'), 'New work');
    await userEvent.click(page.getByTestId('item-save'));
    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/items', {
      method: 'POST',
      body: expect.objectContaining({ sprintId: 's1' }),
    });
    await vi.waitFor(() => expect(page.getByRole('dialog').query()).toBeNull());

    await userEvent.click(page.getByTestId('sprint-complete'));
    await userEvent.click(page.getByTestId('sprint-complete-confirm'));
    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/sprints/s1/complete', {
      method: 'POST',
      body: { unfinished: 'backlog', targetSprintId: '' },
    });
  });

  it('says when there are more items than it shows', async () => {
    setup({ count: 1200 });

    await expect.element(page.getByText('Showing the first 3 work items. Filter to see others.')).toBeVisible();
  });
});

describe('ProjectBoard columns by status', () => {
  beforeEach(() => {
    user.create({ id: 'u1', name: 'Sam', rank: 'REGISTERED' } as any);
    writeFiltersToAddress(emptyItemFilters());
    writeBoardViewToAddress({ swimlane: '', unassigned: false, blocked: false, older: false, columns: '' });
  });

  it('has a column for each status, in the order of the categories, with a hidden one a card still has', async () => {
    const { column } = setup({ columnMode: 'status' });

    // by category the statuses are in the three columns, by status each has its own
    await expect.element(column('ready')).toBeVisible();
    await expect.element(column('building')).toBeVisible();
    await expect.element(column('dropped')).toBeVisible();
    await expect.element(column('shipped')).toBeVisible();
    expect(column('todo').query()).toBeNull();

    await expect.element(column('ready').getByRole('link', { name: 'APP-1 Item 1' })).toBeVisible();
    await expect.element(column('building').getByRole('link', { name: 'APP-2 Item 2' })).toBeVisible();
    await expect.element(column('shipped').getByRole('link', { name: 'APP-3 Item 3' })).toBeVisible();
    expect(column('dropped').getByRole('link').query()).toBeNull();

    // in the order of the categories, then of the statuses within them
    const headings = await page.getByTestId('board-scroll').getByRole('heading', { level: 2 }).elements();
    expect(headings.map(heading => heading.textContent?.trim().split(' ')[0])).toEqual([
      'Ready',
      'Building',
      'Dropped',
      'Shipped',
    ]);
  });

  it('leaves a hidden status out when no card has it', async () => {
    const { column } = setup({ columnMode: 'status', rows: [item('1', 'ready')] });

    await expect.element(column('ready')).toBeVisible();
    expect(column('building').query()).toBeNull();
  });

  it('starts a new item in the status of the column', async () => {
    setup({ columnMode: 'status' });

    await userEvent.click(page.getByRole('button', { name: 'Create work item in Shipped' }));

    await expect.element(page.getByRole('dialog').getByLabelText('Status', { exact: true })).toHaveValue('shipped');
  });

  it('lets each person choose the columns, keeping the choice in the address', async () => {
    const { column } = setup();
    await expect.element(column('todo')).toBeVisible();

    await userEvent.selectOptions(page.getByRole('combobox', { name: 'Columns' }), 'status');

    await expect.element(column('ready')).toBeVisible();
    expect(column('todo').query()).toBeNull();
    expect(window.location.search).toContain('columns=status');
    // a choice only this person made is not the project's, and those who don't manage it can't make it so
    expect(page.getByTestId('board-columns-save').query()).toBeNull();

    // the project's own choice needs no mention in the address
    await userEvent.selectOptions(page.getByRole('combobox', { name: 'Columns' }), 'category');
    await expect.element(column('todo')).toBeVisible();
    expect(window.location.search).not.toContain('columns=');
  });

  it('lets those who manage the project make the choice the project’s', async () => {
    const { xfetch, notifications, column } = setup({ canManage: true });
    await expect.element(column('todo')).toBeVisible();
    expect(page.getByTestId('board-columns-save').query()).toBeNull();

    await userEvent.selectOptions(page.getByRole('combobox', { name: 'Columns' }), 'status');
    await userEvent.click(page.getByTestId('board-columns-save'));

    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/board-settings', {
      method: 'PUT',
      body: { columnMode: 'status' },
    });
    await vi.waitFor(() =>
      expect(notifications.success).toHaveBeenCalledWith('The board will have these columns for everyone.'),
    );
    await expect.element(column('ready')).toBeVisible();
    expect(page.getByTestId('board-columns-save').query()).toBeNull();
    expect(window.location.search).not.toContain('columns=');
  });

  it('shows limits by status, and saves them beside those of the categories', async () => {
    const { xfetch } = setup({ canManage: true, columnMode: 'status', limits: { todo: 4, ready: 1 } });
    const rows = page.getByTestId('board-count-ready');
    await expect.element(rows).toHaveTextContent('1/1');
    await expect.element(rows).toHaveAttribute('data-limit-state', 'at');
    await expect.element(page.getByTestId('board-count-shipped')).toHaveTextContent(/^\s*1\s*$/);

    await userEvent.click(page.getByTestId('board-limits-edit'));
    const dialog = page.getByRole('dialog');
    await expect.element(dialog.getByLabelText('Ready')).toHaveValue('1');
    await userEvent.fill(dialog.getByLabelText('Shipped'), '5');
    await userEvent.fill(dialog.getByLabelText('Ready'), '');
    await userEvent.click(page.getByTestId('board-limits-save'));

    // the limit of the category is kept, so that going back to the board by category finds it
    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/board-limits', {
      method: 'PUT',
      body: { todo: 4, shipped: 5 },
    });
  });
});
