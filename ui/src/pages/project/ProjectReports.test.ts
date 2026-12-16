import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import ProjectReports from './ProjectReports.svelte';
import { user } from '../../stores';

const sprint = (id: string, name: string, state: string) => ({ id, name, state });
const amount = (items: number, points: number) => ({ items, points });
const burndown = {
  start: amount(3, 10),
  days: [
    { date: '2027-03-01', remaining: amount(3, 10), total: amount(3, 10), ideal: amount(1.5, 5) },
    { date: '2027-03-02', remaining: null, total: null, ideal: amount(0, 0) },
  ],
};
const velocity = [
  {
    id: 's0',
    name: 'Sprint 0',
    completedAt: '2027-02-01T00:00:00Z',
    committed: amount(5, 20),
    completed: amount(4, 16),
  },
  { id: 's1', name: 'Sprint 1', completedAt: '2027-02-15T00:00:00Z', committed: amount(3, 9), completed: amount(2, 7) },
];
const finished = (id: string, leadDays: number, cycleDays: number | null) => ({
  id,
  itemKey: `APP-${id}`,
  title: `Item ${id}`,
  finishedAt: new Date().toISOString(),
  leadDays,
  cycleDays,
  points: leadDays,
});

const flow = {
  days: [
    { date: '2027-03-01', todo: 4, inProgress: 1, done: 0 },
    { date: '2027-03-02', todo: 3, inProgress: 1, done: 1 },
  ],
};
const createdResolved = {
  days: [
    { date: '2027-03-01', created: 3, resolved: 0 },
    { date: '2027-03-02', created: 1, resolved: 2 },
  ],
};
const release = (id: string, name: string) => ({ id, name });
const burnup = {
  targetDate: '2027-03-02',
  days: [
    { date: '2027-03-01', scope: amount(2, 8), done: amount(0, 0) },
    { date: '2027-03-02', scope: amount(3, 10), done: amount(1, 3) },
  ],
};

function setup({
  sprints = [sprint('s2', 'Sprint 2', 'active'), sprint('s1', 'Sprint 1', 'completed')] as any[],
  releases = [] as any[],
} = {}) {
  const xfetch = vi.fn((url: string) => {
    const responses: Record<string, any> = {
      '/api/projects/p1': { data: { name: 'App' }, meta: {} },
      '/api/projects/p1/item-options': {
        data: { types: [{ id: 't1', name: 'Feature', key: 'feature' }], statuses: [], priorities: [] },
      },
      '/api/projects/p1/assignable-users': { data: [] },
      '/api/projects/p1/item-labels': { data: [] },
      '/api/projects/p1/releases': { data: releases },
      '/api/projects/p1/sprints': { data: sprints },
      '/api/projects/p1/velocity': { data: sprints.length ? velocity : [] },
    };
    let body = responses[url];
    if (url.includes('/burndown?')) {
      body = { data: burndown };
    } else if (url.includes('/cumulative-flow?')) {
      body = { data: flow };
    } else if (url.includes('/created-resolved?')) {
      body = { data: createdResolved };
    } else if (url.includes('/burnup?')) {
      body = { data: burnup };
    } else if (url.includes('/cycle-time?')) {
      body = { data: sprints.length ? [finished('1', 4, 2), finished('2', 6, null), finished('3', 10, 8)] : [] };
    }

    return Promise.resolve({ json: () => Promise.resolve(body) } as Response);
  });
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  render(ProjectReports, { xfetch, notifications, router: { route: vi.fn() }, projectId: 'p1' });

  return { xfetch, notifications };
}

describe('ProjectReports', () => {
  beforeEach(() => {
    user.create({ id: 'u1', name: 'Sam', rank: 'REGISTERED' } as any);
  });

  it('shows the running sprint burndown, velocity and cycle time', async () => {
    const { xfetch } = setup();

    await expect.element(page.getByRole('img', { name: 'Burndown of Sprint 2' })).toBeVisible();
    expect(xfetch).toHaveBeenCalledWith(
      `/api/projects/p1/sprints/s2/burndown?offset=${-new Date().getTimezoneOffset()}`,
    );
    // the average of the last two completed, in points
    await expect.element(page.getByTestId('velocity-average')).toHaveTextContent('2 sprints: 11.5');
    // two have a cycle time, of 2 and 8 days
    await expect.element(page.getByTestId('cycle-median')).toHaveTextContent('5 days');
    await expect.element(page.getByTestId('cycle-percentile')).toHaveTextContent('8 days');
    await expect.element(page.getByTestId('cycle-count')).toHaveTextContent('2');
  });

  it('switches to counting items, and to lead time', async () => {
    setup();

    await userEvent.click(page.getByRole('radio', { name: 'Items' }));
    await expect.element(page.getByTestId('velocity-average')).toHaveTextContent('2 sprints: 3');

    await userEvent.click(page.getByRole('radio', { name: 'Lead time' }));
    await expect.element(page.getByTestId('cycle-median')).toHaveTextContent('6 days');
    await expect.element(page.getByTestId('cycle-count')).toHaveTextContent('3');
  });

  it('asks again for another sprint, period or type', async () => {
    const { xfetch } = setup();
    await expect.element(page.getByRole('img', { name: 'Burndown of Sprint 2' })).toBeVisible();

    await userEvent.selectOptions(page.getByRole('combobox', { name: 'Sprint' }), 's1');
    await expect.element(page.getByRole('img', { name: 'Burndown of Sprint 1' })).toBeVisible();

    await userEvent.selectOptions(page.getByRole('combobox', { name: 'Period' }), '30');
    await userEvent.selectOptions(page.getByRole('combobox', { name: 'All types' }), 't1');
    expect(xfetch).toHaveBeenLastCalledWith('/api/projects/p1/cycle-time?days=30&typeId=t1');
  });

  it('shows how much was delivered each week, in points or items', async () => {
    setup();

    // 3 items of 20 points in all, over 90 days
    await expect.element(page.getByTestId('throughput-average')).toHaveTextContent('Average per week: 1.6');
    await userEvent.click(page.getByRole('radio', { name: 'Items' }));
    await expect.element(page.getByTestId('throughput-average')).toHaveTextContent('Average per week: 0.2');
    await expect.element(page.getByRole('img', { name: 'Throughput' })).toBeVisible();
  });

  it('leaves out burndown and velocity for a project that never started a sprint', async () => {
    const { xfetch } = setup({ sprints: [sprint('s3', 'Sprint 3', 'planned')] });

    await expect.element(page.getByTestId('report-throughput')).toBeVisible();
    await expect.element(page.getByTestId('report-cycle')).toBeVisible();
    expect(page.getByTestId('report-burndown').query()).toBeNull();
    expect(page.getByTestId('report-velocity').query()).toBeNull();
    expect(xfetch).not.toHaveBeenCalledWith('/api/projects/p1/velocity');
    // without sprints there are usually no estimates to count
    await expect.element(page.getByRole('radio', { name: 'Items' })).toBeChecked();
  });

  it('shows the cumulative flow and what was created against resolved', async () => {
    const { xfetch, notifications } = setup();

    await expect.element(page.getByRole('img', { name: 'Cumulative flow' })).toBeVisible();
    await expect.element(page.getByTestId('flow-table')).toHaveTextContent('Mar 2311');
    await expect.element(page.getByTestId('created-total')).toHaveTextContent('4');
    await expect.element(page.getByTestId('resolved-total')).toHaveTextContent('2');
    await expect.element(page.getByTestId('net-total')).toHaveTextContent('+2');
    const offset = -new Date().getTimezoneOffset();
    expect(xfetch).toHaveBeenCalledWith(`/api/projects/p1/cumulative-flow?days=90&offset=${offset}`);
    expect(xfetch).toHaveBeenCalledWith(`/api/projects/p1/created-resolved?days=90&offset=${offset}`);
    expect(notifications.danger).not.toHaveBeenCalled();

    await userEvent.selectOptions(page.getByRole('combobox', { name: 'Period' }), '30');
    expect(xfetch).toHaveBeenCalledWith(`/api/projects/p1/cumulative-flow?days=30&offset=${offset}`);
  });

  it('follows the work of a release, in points or items', async () => {
    const { xfetch } = setup({ releases: [release('r1', '1.0'), release('r2', '2.0')] });
    const offset = -new Date().getTimezoneOffset();

    await expect.element(page.getByRole('img', { name: 'Burnup of 1.0' })).toBeVisible();
    expect(xfetch).toHaveBeenCalledWith(`/api/projects/p1/releases/r1/burnup?offset=${offset}`);
    await expect.element(page.getByTestId('burnup-table')).toHaveTextContent('Mar 2310');
    await userEvent.click(page.getByRole('radio', { name: 'Items' }));
    await expect.element(page.getByTestId('burnup-table')).toHaveTextContent('Mar 213');

    await userEvent.selectOptions(page.getByRole('combobox', { name: 'Release' }), 'r2');
    await expect.element(page.getByRole('img', { name: 'Burnup of 2.0' })).toBeVisible();
    expect(xfetch).toHaveBeenCalledWith(`/api/projects/p1/releases/r2/burnup?offset=${offset}`);
  });

  it('says when there is no release to follow', async () => {
    setup();

    await expect.element(page.getByTestId('report-burnup').getByText('Add a release to see its burnup.')).toBeVisible();
  });

  it('says when nothing was finished in the period', async () => {
    setup({ sprints: [] });

    const none = 'No items were finished in this period.';
    await expect.element(page.getByTestId('report-throughput').getByText(none)).toBeVisible();
    await expect.element(page.getByTestId('report-cycle').getByText(none)).toBeVisible();
  });
});
