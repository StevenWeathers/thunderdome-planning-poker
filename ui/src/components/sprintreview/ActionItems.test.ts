import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';

import ActionItems from './ActionItems.svelte';
import type { SprintReview } from '../../types/sprintreview';

const review = {
  id: 's',
  users: [],
  actions: [{ id: 'a', retroId: '', sprintReviewId: 's', content: 'Speed up', completed: false, assignees: [] }],
} as unknown as SprintReview;

const notifications = { success: vi.fn(), danger: vi.fn(), warning: vi.fn(), info: vi.fn() } as any;

describe('Sprint Review action items', () => {
  it('lists them, to be changed by facilitators only', async () => {
    render(ActionItems, { review, facilitator: false, xfetch: vi.fn(), notifications });

    await expect.element(page.getByText('Speed up')).toBeVisible();
    await expect.element(page.getByRole('button', { name: 'Edit' })).not.toBeInTheDocument();
  });

  it('deletes one under its review', async () => {
    const xfetch = vi.fn().mockResolvedValue({});
    render(ActionItems, { review, facilitator: true, xfetch, notifications });

    await page.getByRole('button', { name: 'Edit' }).click();
    await page.getByRole('button', { name: 'Delete' }).click();

    expect(xfetch).toHaveBeenCalledWith('/api/sprint-reviews/s/actions/a', { method: 'DELETE' });
  });
});
