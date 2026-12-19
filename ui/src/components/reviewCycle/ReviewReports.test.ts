import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';

import ReviewCompletion from './ReviewCompletion.svelte';
import RatingSpread from './RatingSpread.svelte';

describe('review reports', () => {
  it('tells only how many upward reviews are in', async () => {
    const counts = { total: 3, submitted: 1, inProgress: 1, notStarted: 1, overdue: 0 };
    render(ReviewCompletion, {
      completion: {
        types: [
          { type: 'self', ...counts },
          { type: 'upward', ...counts, inProgress: 0, notStarted: 0 },
        ],
        waiting: [{ id: 'u1', name: 'Ann', count: 2, overdue: 0 }],
      },
    });

    const cells = (row: number) =>
      [...page.getByTestId('review-completion').nth(row).element().querySelectorAll('td')].map(td => td.textContent);
    await expect.element(page.getByTestId('review-completion').nth(1)).toBeVisible();
    expect(cells(0)).toEqual(['1 / 3', '1', '1', '0']);
    expect(cells(1)).toEqual(['1 / 3', '–', '–', '–']);
    await page.getByText('Still to write (1)').click();
    await expect.element(page.getByTestId('review-waiting')).toHaveTextContent('Ann: 2');
  });

  it('shows a spread and says which are withheld', async () => {
    const group = { questionId: 'q1', heading: 'Delivery', labels: ['Low', 'High'] };
    const data = {
      cycleName: 'Annual',
      minimum: 3,
      groups: [
        { ...group, type: 'self', withheld: false, people: 4, counts: [1, 3] },
        { ...group, type: 'reporting', withheld: true, people: 0, counts: [] },
      ],
    };
    const xfetch = vi.fn(() => Promise.resolve({ json: () => Promise.resolve({ data }) })) as any;
    render(RatingSpread, { xfetch, notifications: { danger: vi.fn() } as any, cycleId: 'c1' });

    await expect.element(page.getByTestId('review-rating-group').nth(0)).toHaveTextContent('4 people rated');
    await expect.element(page.getByTestId('review-rating-group').nth(1)).toHaveTextContent('Fewer than 3 people');
    expect(xfetch).toHaveBeenCalledWith('/api/my-review-results/c1/ratings');
  });
});
