import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import ProjectSprint from './ProjectSprint.svelte';
import { user } from '../../stores';

const sprint = (state: string) => ({
  id: 's1',
  name: 'Sprint 1',
  goal: 'Ship sign in',
  startDate: '2026-01-05',
  endDate: '2026-01-19',
  state,
  completedAt: state === 'completed' ? '2026-01-19T10:00:00Z' : null,
  progress: { toDo: 1, inProgress: 0, done: 1, points: 5, donePoints: 3, unestimated: 0 },
});

const recorded = (id: string, extra: Record<string, any>) => ({
  id,
  itemKey: `APP-${id}`,
  title: `Item ${id}`,
  atStart: true,
  atEnd: true,
  done: false,
  startPoints: null,
  endPoints: null,
  ...extra,
});

const report = [
  recorded('1', { done: true, startPoints: 3, endPoints: 3 }),
  recorded('2', { startPoints: 5, endPoints: 5 }),
  recorded('3', { atStart: false, done: true, endPoints: 2 }),
  recorded('4', { atEnd: false, startPoints: 8 }),
  recorded('5', { dropped: true, startPoints: 2, endPoints: 2 }),
];

function setup(state: string, sprintId = 's1') {
  const xfetch = vi.fn((url: string) => {
    const responses: Record<string, any> = {
      '/api/projects/p1': { data: { name: 'App' }, meta: {} },
      '/api/projects/p1/item-options': {
        data: { types: [], statuses: [{ id: 'todo', name: 'Ready', category: 'todo' }], priorities: [] },
      },
      '/api/projects/p1/assignable-users': { data: [] },
      '/api/projects/p1/item-labels': { data: [] },
      '/api/projects/p1/releases': { data: [] },
      '/api/projects/p1/sprints': { data: [sprint(state)] },
      '/api/projects/p1/sprints/s1/report': { data: report },
      '/api/projects/p1/sprints/s1/capacity': {
        data: {
          workingDays: 0,
          holidays: [],
          members: [],
          points: 0,
          hours: 0,
          plannedPoints: 0,
          averageVelocity: null,
        },
      },
      '/api/projects/p1/items?sprintId=s1&level=1&limit=1000': {
        data: [{ id: '1', itemKey: 'APP-1', title: 'Item 1', statusId: 'todo', assignees: [] }],
        meta: { count: 1 },
      },
      '/api/projects/p1/items?sprintId=s1&limit=1000': {
        data: [{ id: '1', itemKey: 'APP-1', title: 'Item 1', statusId: 'todo', assignees: [] }],
        meta: { count: 1 },
      },
    };

    const body = url.includes('/burndown?') ? { data: { start: { items: 2, points: 5 }, days: [] } } : responses[url];

    return Promise.resolve({ json: () => Promise.resolve(body) } as Response);
  });
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  render(ProjectSprint, { xfetch, notifications, router: { route: vi.fn() }, projectId: 'p1', sprintId });

  return { xfetch };
}

describe('ProjectSprint', () => {
  beforeEach(() => {
    user.create({ id: 'u1', name: 'Sam', rank: 'REGISTERED' } as any);
  });

  it('reports what was committed, completed, added and removed', async () => {
    setup('completed');

    await expect.element(page.getByTestId('sprint-title')).toHaveTextContent('Sprint 1');
    await expect.element(page.getByRole('img', { name: 'Burndown of Sprint 1' })).toBeInTheDocument();
    await expect.element(page.getByTestId('report-committed')).toHaveTextContent(/4 items\s*18 points/);
    await expect.element(page.getByTestId('report-completed')).toHaveTextContent(/2 items\s*5 points/);
    await expect.element(page.getByTestId('report-added')).toHaveTextContent(/1 item\s*2 points/);
    await expect.element(page.getByTestId('report-removed')).toHaveTextContent(/1 item\s*8 points/);
    await expect.element(page.getByTestId('report-list-done').getByText('Added')).toBeVisible();
    await expect.element(page.getByTestId('report-list-notDone').getByRole('link', { name: /APP-2/ })).toBeVisible();
    await expect.element(page.getByTestId('report-list-removed').getByRole('link', { name: /APP-4/ })).toBeVisible();
    // dropped work was committed, but is neither completed nor left over
    await expect.element(page.getByTestId('report-list-dropped').getByRole('link', { name: /APP-5/ })).toBeVisible();
    expect(page.getByTestId('report-list-notDone').getByRole('link', { name: /APP-5/ }).query()).toBeNull();
  });

  it('shows the items of a sprint still open', async () => {
    const { xfetch } = setup('active');

    await expect.element(page.getByTestId('sprint-items-todo').getByRole('link', { name: /APP-1/ })).toBeVisible();
    // counted by the server, so it holds however many items have been loaded
    await expect.element(page.getByTestId('sprint-items-todo').getByRole('heading')).toHaveTextContent('1');
    await expect.element(page.getByText('Ship sign in')).toBeVisible();
    await expect.element(page.getByTestId('hill-dot')).toHaveAttribute('data-position', '0');
    expect(xfetch).not.toHaveBeenCalledWith('/api/projects/p1/sprints/s1/report');
  });

  it('says when the project has no such sprint', async () => {
    setup('active', 'gone');

    await expect.element(page.getByText('Sprint not found.')).toBeVisible();
  });
});

describe('ProjectSprint guides', () => {
  beforeEach(() => {
    user.create({ id: 'u1', name: 'Sam', rank: 'REGISTERED' } as any);
  });

  it('links to the Sprint Planning and Sprint Review guides', async () => {
    setup('active');

    await expect
      .element(page.getByRole('link', { name: 'New to Sprint Planning? Read the guide' }))
      .toHaveAttribute('href', '/guides/sprint-planning');
    await expect
      .element(page.getByRole('link', { name: 'New to the Sprint Review? Read the guide' }))
      .toHaveAttribute('href', '/guides/sprint-review');
  });
});
