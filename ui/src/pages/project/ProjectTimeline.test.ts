import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import ProjectTimeline from './ProjectTimeline.svelte';
import { user } from '../../stores';

const entry = (id: string, name: string, hierarchyLevel: number, category = '') => ({
  id,
  name,
  key: id,
  description: '',
  color: '',
  sortOrder: 10,
  category,
  hierarchyLevel,
  isGlobal: false,
  inherited: false,
  hidden: false,
  hiddenByParent: false,
});

const lookups = {
  types: [entry('epic', 'Epic', 0), entry('story', 'Feature', 1)],
  statuses: [entry('open', 'Open', 1, 'todo')],
  priorities: [],
};

const epic = (id: string, startDate: string, endDate: string) => ({
  id,
  itemKey: `APP-${id}`,
  title: `Epic ${id}`,
  typeId: 'epic',
  statusId: 'open',
  startDate,
  endDate,
});

const release = (id: string, name: string, startDate: string, targetDate: string) => ({
  id,
  name,
  startDate,
  targetDate,
  releasedAt: null,
});

const sprint = (id: string, name: string, startDate: string, endDate: string, state = 'planned') => ({
  id,
  name,
  goal: '',
  startDate,
  endDate,
  state,
});

function setup({
  epics = [] as any[],
  releases = [] as any[],
  sprints = [] as any[],
  canManage = false,
  epicTimeline = { progress: {}, blockedBy: {} } as any,
  failSave = false,
} = {}) {
  const xfetch = vi.fn((url: string, options?: any) => {
    if (options?.method) {
      return failSave
        ? Promise.reject([new Error('no'), { status: 403 }])
        : Promise.resolve({ json: () => ({}) } as any);
    }
    const responses: Record<string, any> = {
      '/api/projects/p1': { data: { name: 'App' }, meta: { canManage } },
      '/api/projects/p1/epic-timeline': { data: epicTimeline },
      '/api/projects/p1/item-options': { data: lookups },
      '/api/projects/p1/assignable-users': { data: [] },
      '/api/projects/p1/item-labels': { data: [] },
      '/api/projects/p1/releases': { data: releases },
      '/api/projects/p1/sprints': { data: sprints },
    };
    const body = responses[url] ?? { data: epics, meta: { count: epics.length } };

    return Promise.resolve({ json: () => Promise.resolve(body) } as Response);
  });
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  render(ProjectTimeline, { xfetch, notifications, router: { route: vi.fn() }, projectId: 'p1' });

  return { xfetch, notifications };
}

describe('ProjectTimeline', () => {
  beforeEach(() => {
    user.create({ id: 'u1', name: 'Sam', rank: 'REGISTERED' } as any);
  });

  it('draws epics and releases from their dates, asking only for the epic types', async () => {
    const { xfetch } = setup({
      epics: [epic('1', '2026-03-01', '2026-03-31')],
      releases: [release('r1', 'v1.0', '2026-03-10', '2026-04-10')],
    });

    await expect.element(page.getByRole('link', { name: 'APP-1 Epic 1', exact: true }).first()).toBeVisible();
    await expect.element(page.getByRole('link', { name: 'v1.0', exact: true }).first()).toBeVisible();
    expect(page.getByTestId('timeline-bar').elements()).toHaveLength(2);
    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/items?typeId=epic&limit=1000');
    expect(xfetch).not.toHaveBeenCalledWith(expect.stringContaining('typeId=story'));
  });

  it('lists what has no dates beside the chart', async () => {
    setup({ epics: [epic('1', '2026-03-01', '2026-03-31'), epic('2', '', '')] });

    await expect.element(page.getByText('Without dates')).toBeVisible();
    await expect
      .element(page.getByTestId('timeline-epics-chart-undated').getByRole('link', { name: 'APP-2 Epic 2' }))
      .toBeVisible();
    expect(page.getByTestId('timeline-bar').elements()).toHaveLength(1);
  });

  it('says so when nothing has dates to draw', async () => {
    setup();

    await expect.element(page.getByText(/No epics, releases or sprints with dates yet/)).toBeVisible();
  });

  it('makes the bars wider when zoomed in', async () => {
    setup({ epics: [epic('1', '2026-03-01', '2026-03-10')] });
    const bar = page.getByTestId('timeline-bar');
    await expect.element(bar).toBeInTheDocument();
    const months = parseFloat((bar.element() as HTMLElement).style.width);

    await userEvent.selectOptions(page.getByRole('combobox', { name: 'Zoom' }), 'weeks');

    expect(parseFloat((bar.element() as HTMLElement).style.width)).toBeGreaterThan(months);
  });

  it('draws sprints from their dates', async () => {
    setup({ sprints: [sprint('s1', 'Sprint 1', '2026-03-02', '2026-03-15', 'active')] });

    await expect.element(page.getByRole('link', { name: 'Sprint 1', exact: true }).first()).toBeVisible();
    await expect.element(page.getByTestId('timeline-sprints-chart')).toBeVisible();
  });

  it('draws the progress of an epic and an arrow from the epic that blocks it', async () => {
    setup({
      epics: [epic('1', '2026-03-01', '2026-03-10'), epic('2', '2026-03-12', '2026-03-31')],
      epicTimeline: { progress: { '1': { toDo: 1, inProgress: 0, done: 1 } }, blockedBy: { '2': ['1'] } },
    });

    await expect.element(page.getByTestId('timeline-epics-chart')).toBeVisible();
    await expect.element(page.getByText(/Arrows run from the work that blocks/)).toBeVisible();
    expect(page.getByTestId('timeline-epics-chart').element().querySelector('svg')).not.toBeNull();
  });

  it('lets people who manage the project drag the bars, and nobody else', async () => {
    setup({ epics: [epic('1', '2026-03-01', '2026-03-31')], canManage: false });
    await expect.element(page.getByTestId('timeline-bar')).toBeInTheDocument();
    expect(page.getByText(/Drag a bar to move it/).query()).toBeNull();
  });

  it('saves the new dates of a bar moved with the arrow keys', async () => {
    const { xfetch } = setup({ epics: [epic('1', '2026-03-01', '2026-03-31')], canManage: true });
    await expect.element(page.getByText(/Drag a bar to move it/)).toBeVisible();

    (page.getByTestId('timeline-bar').element() as HTMLElement).focus();
    await userEvent.keyboard('{ArrowRight}');

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/items/1', {
        method: 'PATCH',
        body: { startDate: '2026-03-02', endDate: '2026-04-01' },
      }),
    );
  });

  it('puts the dates back and says so when saving fails', async () => {
    const { notifications } = setup({
      epics: [epic('1', '2026-03-01', '2026-03-31')],
      canManage: true,
      failSave: true,
    });
    await expect.element(page.getByText(/Drag a bar to move it/)).toBeVisible();

    (page.getByTestId('timeline-bar').element() as HTMLElement).focus();
    await userEvent.keyboard('{ArrowRight}');

    await vi.waitFor(() => expect(notifications.danger).toHaveBeenCalled());
  });

  it('lets a manager give an item with no dates its dates, and shows no drag hint with nothing to drag', async () => {
    const { xfetch } = setup({ epics: [epic('2', '', '')], canManage: true });

    await expect.element(page.getByTestId('timeline-undated-start')).toBeInTheDocument();
    expect(page.getByText(/Drag a bar to move it/).query()).toBeNull();

    await userEvent.fill(page.getByTestId('timeline-undated-start'), '2026-03-01');
    expect(xfetch).not.toHaveBeenCalledWith('/api/projects/p1/items/2', expect.anything());
    await userEvent.fill(page.getByTestId('timeline-undated-end'), '2026-03-20');

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/items/2', {
        method: 'PATCH',
        body: { startDate: '2026-03-01', endDate: '2026-03-20' },
      }),
    );
    await expect.element(page.getByTestId('timeline-bar')).toBeInTheDocument();
  });

  it('offers no date fields for undated items to those who cannot manage', async () => {
    setup({ epics: [epic('2', '', '')], canManage: false });

    await expect.element(page.getByTestId('timeline-epics-chart-undated')).toBeInTheDocument();
    expect(page.getByTestId('timeline-undated-start').query()).toBeNull();
  });
});
