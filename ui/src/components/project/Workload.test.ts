import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';

import Workload from './Workload.svelte';
import { AppConfig } from '../../config';
import { user } from '../../stores';

const config = AppConfig as any;
const original = config.SubscriptionsEnabled;

const periods = [
  { start: '2027-03-01', end: '2027-03-07' },
  { start: '2027-03-08', end: '2027-03-14' },
];
const none = { load: 0, unestimated: 0, over: false };
const data = {
  unit: 'hours',
  granularity: 'week',
  periods,
  projects: [
    {
      projectId: 'p1',
      projectKey: 'APP',
      projectName: 'Mobile',
      cells: [
        { load: 50, unestimated: 2, over: true },
        { load: 10, unestimated: 0, over: false },
      ],
      unscheduled: { load: 3, unestimated: 1, over: false },
      capacity: [40, 40],
    },
    {
      projectId: 'p2',
      projectKey: 'KAN',
      projectName: 'Kanban',
      cells: [none, { load: 5, unestimated: 0, over: false }],
      unscheduled: none,
      capacity: null,
    },
  ],
  total: {
    cells: [
      { load: 50, unestimated: 2, over: false },
      { load: 15, unestimated: 0, over: false },
    ],
    unscheduled: { load: 3, unestimated: 1, over: false },
    capacity: [40, 40],
  },
};

function setup(body: any = data, subscribed = true) {
  const xfetch = vi.fn(() => Promise.resolve({ json: () => Promise.resolve({ data: body }) } as Response));
  render(Workload, {
    xfetch: xfetch as any,
    notifications: { danger: vi.fn(), success: vi.fn() } as any,
    apiPrefix: '/api/teams/t1',
    subscribed,
  });

  return xfetch;
}

describe('Workload', () => {
  beforeEach(() => {
    user.create({ id: 'u1', name: 'Sam', rank: 'REGISTERED' } as any);
  });
  afterEach(() => {
    config.SubscriptionsEnabled = original;
  });

  it('shows a row for each project, with the unscheduled work and a total', async () => {
    const xfetch = setup();

    await expect.element(page.getByTestId('workload-table')).toBeVisible();
    expect(xfetch).toHaveBeenCalledWith('/api/teams/t1/workload?unit=hours&granularity=week');
    expect(page.getByTestId('workload-row').elements()).toHaveLength(2);
    await expect.element(page.getByTestId('workload-total')).toHaveTextContent('Total');
    await expect.element(page.getByTestId('workload-total')).toHaveTextContent('15');
  });

  it('flags what is over capacity, and says how much work has no estimate', async () => {
    setup();

    await expect.element(page.getByText('Over capacity').first()).toBeInTheDocument();
    expect(page.getByTestId('workload-cell').elements()[0].getAttribute('data-over')).toBe('true');
    expect(page.getByTestId('workload-cell').elements()[1].getAttribute('data-over')).toBe('false');
    await expect.element(page.getByText('2 unestimated').first()).toBeVisible();
  });

  it('shows a capacity line only for a project that has one', async () => {
    setup();

    await expect.element(page.getByTestId('workload-row').first()).toHaveTextContent('Capacity 40');
    expect(page.getByTestId('workload-row').elements()[1].textContent).not.toContain('Capacity');
  });

  it('links a cell to the work planned in its period, and the unscheduled column to the work without dates', async () => {
    setup();

    await expect
      .element(page.getByTestId('workload-cell-link').first())
      .toHaveAttribute('href', '/projects/p1/items?scheduledFrom=2027-03-01&scheduledTo=2027-03-07');
    await expect
      .element(page.getByTestId('workload-unscheduled-link').first())
      .toHaveAttribute('href', '/projects/p1/items?unscheduled=true');
  });

  it('asks again when the unit or the days change', async () => {
    const xfetch = setup();
    await expect.element(page.getByTestId('workload-table')).toBeVisible();

    await userEvent.selectOptions(page.getByLabelText('Unit'), 'points');
    expect(xfetch).toHaveBeenLastCalledWith('/api/teams/t1/workload?unit=points&granularity=week');

    await userEvent.selectOptions(page.getByLabelText('Period'), 'month');
    await userEvent.fill(page.getByLabelText('From'), '2027-03-01');
    expect(xfetch).toHaveBeenLastCalledWith('/api/teams/t1/workload?unit=points&granularity=month&from=2027-03-01');
  });

  it('says when there are no projects', async () => {
    setup({ ...data, projects: [] });

    await expect.element(page.getByTestId('workload-empty')).toBeVisible();
  });

  it('asks for a subscription instead of loading, when the owner has none', async () => {
    config.SubscriptionsEnabled = true;
    const xfetch = setup(data, false);

    await expect.element(page.getByText('with a subscription')).toBeVisible();
    expect(xfetch).not.toHaveBeenCalled();
    expect(page.getByTestId('workload-table').query()).toBeNull();
  });
});
