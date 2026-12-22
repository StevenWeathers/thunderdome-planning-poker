import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import ProjectBacklog from './ProjectBacklog.svelte';
import { user } from '../../stores';
import { addDays, today } from '../../components/sprint/cooldown';

const progress = { toDo: 2, inProgress: 1, done: 1, points: 8, donePoints: 3, unestimated: 0 };
const sprint = (id: string, name: string, state: string, extra: Record<string, any> = {}) => ({
  id,
  name,
  goal: '',
  startDate: '',
  endDate: '',
  state,
  startedAt: null,
  completedAt: state === 'completed' ? '2026-05-01T10:00:00Z' : null,
  progress,
  ...extra,
});

const item = (id: string, sprintId: string | null = null, parentId: string | null = null) => ({
  id,
  itemKey: `APP-${id}`,
  title: `Item ${id}`,
  typeId: 'story',
  statusId: 'todo',
  priorityId: null,
  assignees: [],
  sprintId,
  parentId,
  parentKey: parentId ? `APP-${parentId}` : '',
});

const planned = sprint('s2', 'Sprint 2', 'planned');
const running = sprint('s1', 'Sprint 1', 'active', { goal: 'Ship sign in' });

function setup({
  role = 'MEMBER',
  sprints = [running, planned, sprint('s0', 'Sprint 0', 'completed')] as any[],
  backlogCount = 2,
  backlogStatusIds = [] as string[],
  statuses = [] as any[],
  disabledFeatures = ['cycles', 'pitches'] as string[],
  scoring = '',
} = {}) {
  const xfetch = vi.fn((url: string, config?: any) => {
    const responses: Record<string, any> = {
      '/api/projects/p1': { data: { name: 'App' }, meta: { role, disabledFeatures } },
      '/api/projects/p1/items?open=true&limit=1000': { data: [item('7', 's1')], meta: { count: 1 } },
      '/api/projects/p1/item-options': { data: { types: [], statuses, priorities: [] } },
      '/api/projects/p1/board-settings': { data: { columnMode: 'category', backlogStatusIds } },
      '/api/projects/p1/items?backlog=true&stage=ready&limit=1000': { data: [item('5')], meta: { count: 1 } },
      '/api/projects/p1/items?backlog=true&stage=backlog&limit=1000': { data: [item('6')], meta: { count: 1 } },
      '/api/projects/p1/scoring': { data: { model: scoring, inputs: [] } },
      '/api/projects/p1/assignable-users': { data: [] },
      '/api/projects/p1/item-labels': { data: [] },
      '/api/projects/p1/releases': { data: [] },
      '/api/projects/p1/sprints': { data: sprints },
      '/api/projects/p1/items?sprintId=s1&limit=1000': { data: [item('1', 's1')], meta: { count: 1 } },
      '/api/projects/p1/items?sprintId=s2&limit=1000': { data: [], meta: { count: 0 } },
      '/api/projects/p1/items?sprintId=s3&limit=1000': { data: [], meta: { count: 0 } },
      '/api/projects/p1/items?sprintId=s4&limit=1000': { data: [], meta: { count: 0 } },
      '/api/projects/p1/items?cooldownSprintId=s1&limit=1000': { data: [], meta: { count: 0 } },
      '/api/projects/p1/items?backlog=true&limit=1000': {
        data: [{ ...item('2'), score: 12.5 }, item('3', null, '2')],
        meta: { count: backlogCount },
      },
      '/api/projects/p1/items?backlog=true&limit=1000&offset=1000': {
        data: [item('4')],
        // the second page is the last
        meta: { count: 3 },
      },
    };
    const body = config ? { data: {} } : responses[url];

    return Promise.resolve({ json: () => Promise.resolve(body) } as Response);
  });
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  render(ProjectBacklog, { xfetch, notifications, router: { route: vi.fn() }, projectId: 'p1' });

  return { xfetch };
}

describe('ProjectBacklog', () => {
  beforeEach(() => {
    user.create({ id: 'u1', name: 'Sam', rank: 'REGISTERED' } as any);
  });

  it('plans only sprints when the backlog is turned off', async () => {
    const { xfetch } = setup({ disabledFeatures: ['cycles', 'pitches', 'backlog'], scoring: 'rice', role: 'ADMIN' });

    await expect.element(page.getByRole('heading', { level: 1 })).toHaveTextContent('App Sprints');
    await expect.element(page.getByTestId('sprint-active')).toHaveTextContent('Sprint 1');
    await expect.element(page.getByTestId('sprint-planned')).toBeVisible();
    expect(page.getByTestId('backlog').query()).toBeNull();
    expect(page.getByTestId('rank-by-score').query()).toBeNull();
    expect(xfetch.mock.calls.some(([url]) => url.includes('backlog=true'))).toBe(false);
  });

  it('says when there are no sprints and no backlog', async () => {
    setup({ disabledFeatures: ['cycles', 'pitches', 'backlog'], sprints: [] });

    await expect.element(page.getByText('No sprints yet.')).toBeVisible();
  });

  it('lists the cooldown of a sprint under it until it is over', async () => {
    const { xfetch } = setup({
      disabledFeatures: ['cycles', 'pitches'],
      sprints: [
        sprint('s1', 'Sprint 1', 'completed', { cooldownEndDate: '2999-01-01' }),
        sprint('s0', 'Sprint 0', 'completed', { cooldownEndDate: '2000-01-01' }),
      ],
    });

    await expect.element(page.getByTestId('cooldown')).toHaveTextContent('Cooldown after Sprint 1');
    expect(page.getByTestId('cooldown').elements()).toHaveLength(1);
    expect(xfetch.mock.calls.some(([url]) => url.includes('cooldownSprintId=s1'))).toBe(true);
  });

  it('lists no cooldown when cooldown is turned off', async () => {
    setup({
      disabledFeatures: ['cycles', 'pitches', 'cooldown'],
      sprints: [sprint('s1', 'Sprint 1', 'completed', { cooldownEndDate: '2999-01-01' })],
    });

    await expect.element(page.getByTestId('backlog')).toBeVisible();
    expect(page.getByTestId('cooldown').query()).toBeNull();
  });

  it('shows everything unfinished in the backlog when sprints are turned off', async () => {
    setup({ disabledFeatures: ['sprints'] });

    // including what a sprint was left with
    await expect.element(page.getByTestId('backlog').getByRole('link', { name: 'APP-7 Item 7' })).toBeVisible();
    expect(page.getByTestId('sprint-active').query()).toBeNull();
    expect(page.getByTestId('sprint-create').query()).toBeNull();
    expect(page.getByTestId('sprints-completed').query()).toBeNull();
  });

  it('asks for the backlog without the pitches that are not bet on', async () => {
    const { xfetch } = setup({ disabledFeatures: ['cycles'] });

    await expect
      .poll(() => xfetch.mock.calls.map(call => call[0]))
      .toContain('/api/projects/p1/items?backlog=true&hideUnbetPitches=true&limit=1000');
  });

  it('ranks the backlog by score for an administrator of a project that scores its work', async () => {
    const { xfetch } = setup({ role: 'ADMIN', scoring: 'rice' });
    await expect.element(page.getByTestId('backlog').getByTestId('item-score-badge')).toHaveTextContent('12.5');

    await userEvent.click(page.getByTestId('rank-by-score'));

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/scoring/rank', { method: 'POST' }));
  });

  it('offers no ranking by score without a model, or to someone who is not an administrator', async () => {
    setup({ role: 'ADMIN' });
    await expect.element(page.getByTestId('backlog')).toBeVisible();
    expect(page.getByTestId('rank-by-score').query()).toBeNull();
  });

  it('does not offer a member to rank by score', async () => {
    setup({ role: 'MEMBER', scoring: 'rice' });
    await expect.element(page.getByTestId('backlog')).toBeVisible();
    expect(page.getByTestId('rank-by-score').query()).toBeNull();
  });

  it('loads more of a list longer than one request holds', async () => {
    const { xfetch } = setup({ sprints: [], backlogCount: 1001 });
    const backlog = page.getByTestId('backlog');
    await expect.element(backlog.getByText('Showing the first 2 items.')).toBeVisible();

    await userEvent.click(backlog.getByRole('button', { name: 'Load more' }));

    await expect.element(backlog.getByRole('link', { name: 'APP-4 Item 4' })).toBeVisible();
    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/items?backlog=true&limit=1000&offset=1000');
    expect(page.getByTestId('load-more').query()).toBeNull();
  });

  it('changes the chosen items of the sprints and the backlog together', async () => {
    const { xfetch } = setup();
    await userEvent.click(page.getByRole('checkbox', { name: 'Select APP-2' }));
    await userEvent.click(page.getByRole('checkbox', { name: 'Select APP-1' }));
    await expect.element(page.getByRole('status').getByText('2 selected')).toBeVisible();

    await userEvent.click(page.getByTestId('bulk-edit'));
    await page.getByRole('dialog').getByLabelText('Original estimate (hours)').fill('2.5');
    await userEvent.click(page.getByTestId('bulk-apply'));

    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/item-bulk', {
      method: 'PUT',
      body: { itemIds: ['1', '2'], originalEstimateHours: 2.5 },
    });
    await expect.poll(() => page.getByTestId('bulk-edit').query()).toBeNull();
  });

  it('has no checkboxes for those who can only look', async () => {
    setup({ role: 'VIEWER' });

    await expect.element(page.getByRole('link', { name: 'APP-2 Item 2' })).toBeVisible();
    expect(page.getByRole('checkbox', { name: 'Select APP-2' }).query()).toBeNull();
  });

  it('shows the active sprint, those planned and the backlog', async () => {
    setup();

    const active = page.getByTestId('sprint-active');
    await expect.element(active.getByRole('heading', { name: 'Sprint 1' })).toBeVisible();
    await expect.element(active.getByText('Ship sign in')).toBeVisible();
    await expect.element(active.getByRole('link', { name: 'APP-1 Item 1' })).toBeVisible();
    await expect.element(page.getByTestId('sprint-planned').getByText('Drag items here')).toBeVisible();
    await expect.element(page.getByTestId('backlog').getByRole('link', { name: 'APP-2 Item 2' })).toBeVisible();
    await expect.element(page.getByText('Completed sprints (1)')).toBeVisible();
    // one is running, and deleting is for admins
    expect(page.getByTestId('sprint-start').query()).toBeNull();
    expect(page.getByTestId('sprint-delete').query()).toBeNull();
  });

  it('calls sprints cycles in a project with cycles on', async () => {
    setup({ disabledFeatures: ['pitches'] });

    await expect.element(page.getByText('Completed cycles (1)')).toBeVisible();
    await expect.element(page.getByTestId('sprint-planned').getByText('plan this cycle')).toBeVisible();
  });

  it('moves an item with the keyboard control and offers what is under it', async () => {
    const { xfetch } = setup();
    const move = page.getByRole('combobox', { name: 'Move APP-2 to' });
    await expect.element(move).toBeVisible();

    await userEvent.selectOptions(move, 's2');

    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/item-sprint', {
      method: 'PUT',
      body: { itemIds: ['2'], sprintId: 's2', includeChildren: false, afterId: '', beforeId: '' },
    });
    await expect.element(page.getByText('Move the items under it to Sprint 2 too?')).toBeVisible();
    await userEvent.click(page.getByTestId('children-include'));
    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/item-sprint', {
      method: 'PUT',
      body: { itemIds: ['3'], sprintId: 's2', includeChildren: true },
    });
  });

  it('completes the active sprint, moving what is unfinished on', async () => {
    const { xfetch } = setup();

    await userEvent.click(page.getByTestId('sprint-complete'));
    await expect.element(page.getByText("3 items aren't done. Where should they go?")).toBeVisible();
    await userEvent.click(page.getByTestId('sprint-complete-confirm'));

    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/sprints/s1/complete', {
      method: 'POST',
      body: { unfinished: 'move', targetSprintId: 's2' },
    });
  });

  it('runs a sprint for each team, and filters them by team', async () => {
    const red = { teamId: 't1', teamName: 'Red' };
    const blue = { teamId: 't2', teamName: 'Blue' };
    setup({
      sprints: [
        sprint('s3', 'Red 1', 'active', red),
        sprint('s4', 'Blue 1', 'planned', blue),
        sprint('s2', 'Red 2', 'planned', red),
      ],
    });

    // Blue has none running, Red has one
    await expect.element(page.getByRole('heading', { name: 'Blue 1 Blue' })).toBeVisible();
    await expect.element(page.getByTestId('sprint-start')).toBeVisible();
    expect(page.getByTestId('sprint-start').elements()).toHaveLength(1);

    await userEvent.selectOptions(page.getByLabelText('Filter sprints by team'), 't1');
    expect(page.getByRole('heading', { name: 'Blue 1 Blue' }).query()).toBeNull();
    await expect.element(page.getByRole('heading', { name: 'Red 2 Red' })).toBeVisible();
  });

  it('starts a planned sprint when none is running', async () => {
    const { xfetch } = setup({ sprints: [planned] });

    await userEvent.click(page.getByTestId('sprint-start'));
    await userEvent.fill(page.getByRole('dialog').getByLabelText('Start date'), '2027-01-04');
    await userEvent.fill(page.getByRole('dialog').getByLabelText('End date'), '2027-01-18');
    await userEvent.click(page.getByTestId('sprint-start-confirm'));

    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/sprints/s2/start', {
      method: 'POST',
      body: { startDate: '2027-01-04', endDate: '2027-01-18' },
    });
  });

  it('suggests the length of the sprint started last', async () => {
    const finished = (id: string, startedAt: string, startDate: string, endDate: string) =>
      sprint(id, id, 'completed', { startedAt, startDate, endDate });
    setup({
      sprints: [
        sprint('s2', 'Sprint 2', 'planned', { startDate: '2027-01-04' }),
        // listed first as it was completed last, though it started earlier
        finished('s0', '2026-01-05T09:00:00Z', '2026-01-05', '2026-01-12'),
        finished('s1', '2026-02-02T09:00:00Z', '2026-02-02', '2026-03-16'),
      ],
    });

    await userEvent.click(page.getByTestId('sprint-start'));

    // six weeks, as s1 ran
    await expect.element(page.getByRole('dialog').getByLabelText('End date')).toHaveValue('2027-02-15');
  });

  it('reopens a completed sprint', async () => {
    const { xfetch } = setup();

    await userEvent.click(page.getByText('Completed sprints (1)'));
    await userEvent.click(page.getByTestId('sprint-reopen'));

    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/sprints/s0/reopen', { method: 'POST', body: undefined });
  });

  it('suggests a name for a new sprint, and lets an admin delete one', async () => {
    const { xfetch } = setup({ role: 'ADMIN' });

    await userEvent.click(page.getByTestId('sprint-create'));
    await expect.element(page.getByRole('dialog').getByLabelText('Name')).toHaveValue('Sprint 4');
    await userEvent.click(page.getByTestId('sprint-save'));
    // with no dated sprint to follow, two weeks from today
    const day = today();
    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/sprints', {
      method: 'POST',
      body: { name: 'Sprint 4', goal: '', teamId: '', startDate: day, endDate: addDays(day, 14) },
    });

    await userEvent.click(page.getByTestId('sprint-delete').first());
    await userEvent.click(page.getByTestId('confirm-confirm'));
    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/sprints/s1', { method: 'DELETE', body: undefined });
  });
});

describe('ProjectBacklog with backlog statuses', () => {
  beforeEach(() => {
    user.create({ id: 'u1', name: 'Sam', rank: 'REGISTERED' } as any);
  });

  const statuses = [
    { id: 'later', name: 'Someday', category: 'todo', hidden: false },
    { id: 'todo', name: 'Next up', category: 'todo', hidden: false },
  ];

  it('splits off what is ready when no sprint is open', async () => {
    setup({ sprints: [], backlogStatusIds: ['later'], statuses });

    await expect.element(page.getByTestId('ready').getByRole('link', { name: 'APP-5 Item 5' })).toBeVisible();
    await expect.element(page.getByTestId('backlog').getByRole('link', { name: 'APP-6 Item 6' })).toBeVisible();
  });

  it.each([
    ['APP-6', '6', 'ready', 'todo'],
    ['APP-5', '5', '', 'later'],
  ])('changes the status of %s when it is moved across', async (key, id, to, statusId) => {
    const { xfetch } = setup({ sprints: [], backlogStatusIds: ['later'], statuses });
    const move = page.getByRole('combobox', { name: `Move ${key} to` });
    await expect.element(move).toBeVisible();

    await userEvent.selectOptions(move, to);

    expect(xfetch).toHaveBeenCalledWith(`/api/projects/p1/items/${id}/move`, {
      method: 'PUT',
      body: { statusId, afterId: '', beforeId: '' },
    });
  });

  it('keeps one backlog while a sprint is open', async () => {
    setup({ sprints: [planned], backlogStatusIds: ['later'], statuses });

    await expect.element(page.getByTestId('backlog').getByRole('link', { name: 'APP-2 Item 2' })).toBeVisible();
    expect(page.getByTestId('ready').query()).toBeNull();
  });
});

describe('ProjectBacklog for a viewer', () => {
  beforeEach(() => {
    user.create({ id: 'u1', name: 'Sam', rank: 'REGISTERED' } as any);
  });

  it('shows the sprints without anything to change them with', async () => {
    setup({ role: 'VIEWER' });

    await expect.element(page.getByRole('link', { name: 'APP-1 Item 1' })).toBeVisible();
    for (const testId of ['sprint-create', 'sprint-complete', 'sprint-edit', 'sprint-delete', 'sprint-reopen']) {
      expect(page.getByTestId(testId).query()).toBeNull();
    }
    expect(page.getByRole('combobox').query()).toBeNull();
  });
});

describe('ProjectBacklog drag affordance', () => {
  beforeEach(() => {
    user.create({ id: 'u1', name: 'Sam', rank: 'REGISTERED' } as any);
  });

  it.each([
    ['MEMBER', true],
    ['VIEWER', false],
  ])('offers a %s the drag hand: %s', async (role, draggable) => {
    setup({ role });

    await expect.element(page.getByRole('link', { name: 'APP-1 Item 1' })).toBeVisible();
    const row = page.getByTestId('plan-row').first().element() as HTMLElement;
    expect(row.classList.contains('cursor-grab')).toBe(draggable);
    // the drag library sets its own
    await expect.poll(() => row.style.cursor).toBe(draggable ? 'grab' : '');
  });
});

describe('ProjectBacklog guide', () => {
  beforeEach(() => {
    user.create({ id: 'u1', name: 'Sam', rank: 'REGISTERED' } as any);
  });

  it('links to the Backlog Refinement guide', async () => {
    setup();

    await expect
      .element(page.getByRole('link', { name: 'New to backlog refinement? Read the guide' }))
      .toHaveAttribute('href', '/guides/backlog-refinement');
  });
});
