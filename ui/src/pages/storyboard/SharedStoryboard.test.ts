import { beforeEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';

import SharedStoryboard from './SharedStoryboard.svelte';

const story = (id: string, name: string, extra: Record<string, unknown> = {}) => ({
  id,
  name,
  content: '',
  color: 'gray',
  points: '',
  status: 'todo',
  status_name: '',
  status_key: '',
  closed: false,
  release_id: null,
  sort_order: id,
  due_date: null,
  label_ids: [],
  criteria: [],
  depends_on: [],
  ...extra,
});

const board = {
  name: 'Checkout map',
  releases: [{ id: 'r1', name: 'MVP', description: '', targetDate: '', sortOrder: 'a0' }],
  personas: [{ id: 'p1', name: 'Sam', role: 'Shopper', description: '' }],
  labels: [{ id: 'l1', name: 'UX', color: 'blue' }],
  color_legend: [{ color: 'red', legend: 'Risky' }],
  journey: {
    enabled: true,
    cells: [{ columnId: 'c1', row: 'step', text: 'Browse the shop', emotion: 0 }],
  },
  goals: [
    {
      id: 'g1',
      name: 'Pay',
      description: 'Take the money',
      sort_order: 'a0',
      personas: [],
      columns: [
        {
          id: 'c1',
          name: 'Cart',
          sort_order: 'a0',
          personas: [],
          stories: [
            story('s1', 'Add item', {
              content: '<p>Put it in the cart</p>',
              points: '3',
              status_name: 'In review',
              criteria: [{ id: 'k1', text: 'Shows a total', done: true }],
              depends_on: ['s2'],
            }),
            story('s2', 'Sign in'),
          ],
        },
      ],
    },
  ],
};

const respond = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) });
const notifications = { success: vi.fn(), danger: vi.fn(), warning: vi.fn(), info: vi.fn() };

describe('SharedStoryboard', () => {
  beforeEach(() => vi.clearAllMocks());

  const show = async (xfetch = vi.fn(() => respond(board))) => {
    render(SharedStoryboard, { xfetch: xfetch as any, notifications: notifications as any, token: 'a token' });

    return xfetch;
  };

  it('shows the map read only, with nothing about people', async () => {
    const xfetch = await show();

    await expect.element(page.getByRole('heading', { name: 'Checkout map' })).toBeVisible();
    expect(xfetch).toHaveBeenCalledWith('/api/shared/storyboards/a%20token');
    await expect.element(page.getByText('Take the money')).toBeVisible();
    await expect.element(page.getByText('Browse the shop')).toBeVisible();
    await expect.element(page.getByTestId('shared-storyboard-personas')).toHaveTextContent('Sam');
    await expect.element(page.getByTestId('shared-storyboard-legend')).toHaveTextContent('Risky');
    for (const testId of ['story-add', 'column-add', 'story-comments', 'goal-settings', 'column-actions-menu']) {
      expect(page.getByTestId(testId).query()).toBeNull();
    }
    expect(page.getByTestId('journey-text').query()).toBeNull();
  });

  it('opens a story to read its description and criteria', async () => {
    await show();

    await page.getByTestId('column-story').first().click();

    const details = page.getByTestId('shared-story');
    await expect.element(details.getByText('Put it in the cart')).toBeVisible();
    await expect.element(details.getByText('Shows a total')).toBeVisible();
    await expect.element(details.getByTestId('shared-story-status')).toHaveTextContent('In review');
    await expect.element(details.getByTestId('shared-story-dependencies')).toHaveTextContent('Sign in');
  });

  it('searches, filters without link or people, and shows releases', async () => {
    await show();

    await page.getByTestId('story-search').fill('Sign');
    await expect.element(page.getByTestId('search-count')).toBeVisible();
    await page.getByTestId('filters-toggle').click();
    expect(page.getByLabelText('Story Link').query()).toBeNull();
    expect(page.getByLabelText('Assignee').query()).toBeNull();
    await page.getByTestId('view-releases').click();
    await expect.element(page.getByTestId('release-lane').first()).toBeVisible();
  });

  it('splits the map into release swimlanes', async () => {
    window.localStorage.clear();
    await show();

    await page.getByTestId('swimlanes-toggle').click();

    await expect.element(page.getByTestId('swimlane-name').first()).toHaveTextContent('MVP');
    expect(page.getByTestId('swimlane-story-add').query()).toBeNull();
  });

  it('loads the board again on refresh', async () => {
    const xfetch = vi
      .fn()
      .mockImplementationOnce(() => respond(board))
      .mockImplementationOnce(() => respond({ ...board, name: 'Changed map' }));
    await show(xfetch);
    await expect.element(page.getByRole('heading', { name: 'Checkout map' })).toBeVisible();

    await page.getByTestId('shared-storyboard-refresh').click();

    await expect.element(page.getByRole('heading', { name: 'Changed map' })).toBeVisible();
  });

  it('says a removed or unknown link is not found', async () => {
    await show(vi.fn(() => Promise.reject([new Error('nope'), { status: 404 }])));

    await expect.element(page.getByTestId('shared-storyboard-missing')).toBeVisible();
  });

  it('keeps the board when a refresh is refused', async () => {
    const xfetch = vi
      .fn()
      .mockImplementationOnce(() => respond(board))
      .mockImplementationOnce(() => Promise.reject([new Error('slow down'), { status: 429 }]));
    await show(xfetch);
    await expect.element(page.getByRole('heading', { name: 'Checkout map' })).toBeVisible();

    await page.getByTestId('shared-storyboard-refresh').click();

    await vi.waitFor(() => expect(notifications.danger).toHaveBeenCalled());
    await expect.element(page.getByRole('heading', { name: 'Checkout map' })).toBeVisible();
  });
});
