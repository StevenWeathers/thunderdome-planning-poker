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
});

function setup({
  sprints = [sprint('s2', 'Sprint 2', 'active'), sprint('s1', 'Sprint 1', 'completed')] as any[],
} = {}) {
  const xfetch = vi.fn((url: string) => {
    const responses: Record<string, any> = {
      '/api/projects/p1': { data: { name: 'App' }, meta: {} },
      '/api/projects/p1/item-options': {
        data: { types: [{ id: 't1', name: 'Feature', key: 'feature' }], statuses: [], priorities: [] },
      },
      '/api/projects/p1/assignable-users': { data: [] },
      '/api/projects/p1/item-labels': { data: [] },
      '/api/projects/p1/releases': { data: [] },
      '/api/projects/p1/sprints': { data: sprints },
      '/api/projects/p1/velocity': { data: sprints.length ? velocity : [] },
    };
    let body = responses[url];
    if (url.includes('/burndown?')) {
      body = { data: burndown };
    } else if (url.includes('/cycle-time?')) {
      body = { data: sprints.length ? [finished('1', 4, 2), finished('2', 6, null), finished('3', 10, 8)] : [] };
    }

    return Promise.resolve({ json: () => Promise.resolve(body) } as Response);
  });
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  render(ProjectReports, { xfetch, notifications, router: { route: vi.fn() }, projectId: 'p1' });

  return { xfetch };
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

  it('says what is needed when there is nothing yet', async () => {
    setup({ sprints: [] });

    await expect.element(page.getByText('Start a sprint to see its burndown.')).toBeVisible();
    await expect.element(page.getByText('Complete a sprint to see velocity.')).toBeVisible();
    await expect.element(page.getByText('No items were finished in this period.')).toBeVisible();
  });
});
