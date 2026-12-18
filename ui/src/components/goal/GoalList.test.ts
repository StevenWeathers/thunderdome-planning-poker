import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';

import GoalList from './GoalList.svelte';
import ReviewGoals from './ReviewGoals.svelte';

const goal = {
  id: 'g1',
  organizationId: 'o1',
  userId: 'u1',
  userName: 'Dan',
  title: 'Speak at a conference',
  description: '',
  objectiveId: '',
  objectiveTitle: '',
  periodKind: 'quarter',
  periodStart: '2027-01-01',
  periodEnd: '2027-03-31',
  status: 'on_track',
  statusNote: 'one talk in',
  visibility: 'leads',
  progress: 0.25,
  canEdit: true,
};

const answer = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) });
const notifications = { success: vi.fn(), danger: vi.fn() } as any;

function api(goals: unknown[], canEdit = true) {
  return vi.fn((url: string, options?: { method?: string }) => {
    if (options?.method) return answer({});
    if (url.endsWith('/goals/g1')) return answer({ ...goal, canEdit, keyResults: [], updates: [] });
    if (url.endsWith('/goal-objectives')) return answer([]);

    return answer(goals);
  }) as any;
}

describe('GoalList', () => {
  it('adds a goal shared with leads only unless chosen otherwise', async () => {
    const xfetch = api([]);
    render(GoalList, { xfetch, notifications, organizationId: 'o1', own: true });

    await expect.element(page.getByText('No goals yet.')).toBeVisible();
    await page.getByRole('button', { name: 'Add goal' }).click();
    await page.getByLabelText('Goal', { exact: true }).fill('Mentor someone');
    await page.getByRole('button', { name: 'Save' }).click();

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/organizations/o1/goals', {
        method: 'POST',
        body: expect.objectContaining({ title: 'Mentor someone', visibility: 'leads', periodKind: 'quarter' }),
      }),
    );
  });

  it('gives a reader no way to change what they see', async () => {
    const xfetch = api([{ ...goal, canEdit: false }], false);
    render(GoalList, { xfetch, notifications, organizationId: 'o1', userId: 'u1' });

    await page.getByRole('button', { name: goal.title }).click();
    await expect.element(page.getByRole('button', { name: goal.title })).toHaveAttribute('aria-expanded', 'true');

    expect(xfetch).toHaveBeenCalledWith('/api/organizations/o1/goals?userId=u1');
    expect(page.getByRole('button', { name: 'Add goal' }).elements()).toHaveLength(0);
    expect(page.getByRole('button', { name: 'Edit goal' }).elements()).toHaveLength(0);
  });

  it('shows nothing about someone with no goals to see', async () => {
    const xfetch = api([]);
    const { container } = render(GoalList, {
      xfetch,
      notifications,
      organizationId: 'o1',
      userId: 'u1',
      hideWhenEmpty: true,
    });

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalled());
    expect(container.textContent?.trim()).toBe('');
  });

  it('lists the goals beside a review', async () => {
    const xfetch = api([goal]);
    render(ReviewGoals, { xfetch, pairingId: 'p1' });

    await expect.element(page.getByRole('heading', { name: 'Goals of this period' })).toBeVisible();
    await expect.element(page.getByText('one talk in')).toBeVisible();
    expect(xfetch).toHaveBeenCalledWith('/api/my-reviews/p1/goals');
  });
});
