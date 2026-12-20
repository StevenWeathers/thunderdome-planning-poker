import { describe, it, expect, vi, beforeEach } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import SprintSummary from './SprintSummary.svelte';

const summary = (progress: object, endDate = '2026-03-12') => ({
  projectName: 'Bifrost',
  sprint: { id: 's1', projectId: 'p1', name: 'Sprint 7', goal: 'Mend the bridge', endDate, progress },
  items: [
    {
      item: { id: 'i1', projectId: 'p1', itemKey: 'BIF-1', title: 'Forge parts' },
      flagged: true,
      flagReason: 'No iron',
      blocked: true,
      staleDays: 6,
    },
  ],
});

function show(data: unknown) {
  const xfetch = vi.fn().mockImplementation(() => Promise.resolve(new Response(JSON.stringify({ data }))));
  const view = render(SprintSummary, { xfetch, teamPrefix: '/api/teams/t1', userId: 'u1', today: '2026-03-02' });
  return { xfetch, view };
}

const points = { toDo: 2, inProgress: 1, done: 1, points: 20, donePoints: 5, unestimated: 0 };

describe('SprintSummary', () => {
  beforeEach(() => localStorage.clear());

  it('shows the goal, days left, progress and what needs attention', async () => {
    const { xfetch } = show([summary(points)]);

    await expect.element(page.getByText('Mend the bridge')).toBeVisible();
    expect(xfetch).toHaveBeenCalledWith('/api/teams/t1/sprint-summary');
    await expect.element(page.getByText('10 days left')).toBeVisible();
    await expect.element(page.getByText('5 of 20 points done')).toBeVisible();
    await expect.element(page.getByRole('progressbar')).toHaveAttribute('aria-valuenow', '25');
    await expect.element(page.getByRole('link', { name: /BIF-1/ })).toHaveAttribute('href', '/projects/p1/items/i1');
    for (const text of ['Blocked', 'Flagged', 'Not moved for 6 days', 'No iron']) {
      await expect.element(page.getByText(text, { exact: true })).toBeVisible();
    }
  });

  it('counts items without points, and says when the sprint has run over', async () => {
    show([summary({ ...points, points: 0, donePoints: 0 }, '2026-02-27')]);

    await expect.element(page.getByText('1 of 4 items done')).toBeVisible();
    await expect.element(page.getByText('3 days over')).toBeVisible();
  });

  it('stays collapsed once collapsed', async () => {
    const { view } = show([summary(points)]);
    await page.getByTestId('sprint-summary-toggle').click();
    expect(page.getByText('Mend the bridge').query()).toBeNull();
    view.unmount();

    show([summary(points)]);
    await expect.element(page.getByTestId('sprint-summary-toggle')).toHaveAttribute('aria-expanded', 'false');
  });

  it('is left out without an active sprint', async () => {
    const { xfetch } = show([]);

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalled());
    expect(page.getByTestId('sprint-summary').query()).toBeNull();
  });
});
