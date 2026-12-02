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

function setup({ epics = [] as any[], releases = [] as any[] } = {}) {
  const xfetch = vi.fn((url: string) => {
    const responses: Record<string, any> = {
      '/api/projects/p1': { data: { name: 'App' }, meta: {} },
      '/api/projects/p1/item-options': { data: lookups },
      '/api/projects/p1/assignable-users': { data: [] },
      '/api/projects/p1/item-labels': { data: [] },
      '/api/projects/p1/releases': { data: releases },
      '/api/projects/p1/sprints': { data: [] },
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

    await expect.element(page.getByText(/No epics or releases with dates yet/)).toBeVisible();
  });

  it('makes the bars wider when zoomed in', async () => {
    setup({ epics: [epic('1', '2026-03-01', '2026-03-10')] });
    const bar = page.getByTestId('timeline-bar');
    await expect.element(bar).toBeInTheDocument();
    const months = parseFloat((bar.element() as HTMLElement).style.width);

    await userEvent.selectOptions(page.getByRole('combobox', { name: 'Zoom' }), 'weeks');

    expect(parseFloat((bar.element() as HTMLElement).style.width)).toBeGreaterThan(months);
  });
});
