import { describe, expect, test, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';

import SprintReviewList from './SprintReviewList.svelte';

const answer = (body: unknown) => Promise.resolve(new Response(JSON.stringify(body)));
const reviews = [{ id: 'one', name: 'Sprint 12 review', teamName: 'Apollo', sprintName: '', completedAt: null }];

function show(canDelete: boolean) {
  const xfetch = vi.fn((_url: string, _options?: { method?: string }) => answer({ data: reviews, meta: { count: 1 } }));
  render(SprintReviewList, {
    xfetch: xfetch as any,
    notifications: { danger: vi.fn() } as any,
    path: '/api/teams/team/sprint-reviews',
    canDelete,
  });

  return xfetch;
}

describe('Sprint Review list', () => {
  test('links to each review', async () => {
    show(false);

    await expect.element(page.getByRole('link', { name: 'Sprint 12 review' })).toBeVisible();
    await expect.element(page.getByRole('button', { name: 'Delete review Sprint 12 review' })).not.toBeInTheDocument();
  });

  test('lets an admin delete a review after confirming', async () => {
    const xfetch = show(true);

    await page.getByRole('button', { name: 'Delete review Sprint 12 review' }).click();
    await page.getByRole('button', { name: 'Delete review', exact: true }).click();

    expect(xfetch).toHaveBeenCalledWith('/api/sprint-reviews/one', { method: 'DELETE' });
  });
});
