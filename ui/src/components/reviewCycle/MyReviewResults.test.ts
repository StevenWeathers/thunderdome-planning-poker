import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';

import MyReviewResults from './MyReviewResults.svelte';
import { reviewExportRows, textLines } from './reviewExport';
import { i18nObject } from '../../i18n/i18n-util';

const person = (id: string, name: string, own = false) => ({
  id,
  name,
  own,
  shared: true,
  acknowledged: false,
  canShare: false,
});
const cycle = (id: string, name: string, end: string, people: object[]) => ({
  id,
  name,
  organizationName: 'Northwind',
  periodStart: '2026-01-01',
  periodEnd: end,
  people,
});
const notifications = { success: vi.fn(), danger: vi.fn() } as any;
const xfetch = (data: object) => vi.fn(() => Promise.resolve({ json: () => Promise.resolve({ data }) })) as any;

describe('MyReviewResults', () => {
  it("shows one person's history", async () => {
    render(MyReviewResults, {
      notifications,
      xfetch: xfetch([
        cycle('c1', 'Mid year', '2026-06-30', [person('u1', 'Ann', true), person('u2', 'Dan')]),
        cycle('c2', 'Annual', '2026-12-31', [person('u2', 'Dan')]),
      ]),
    });

    await page.getByLabelText('Review history for').selectOptions('u2');

    await expect.element(page.getByTestId('review-result-cycle').first()).toHaveTextContent('Annual');
    expect(page.getByTestId('review-result-person').elements()).toHaveLength(2);
    expect(page.getByRole('link', { name: 'Your results' }).query()).toBeNull();
    await expect.element(page.getByTestId('review-export')).toBeVisible();
  });

  it('puts a review into rows without markup', () => {
    const rows = reviewExportRows(i18nObject('en'), [
      {
        cycleName: 'Annual',
        organizationName: 'Northwind',
        periodStart: '2026-01-01',
        periodEnd: '2026-12-31',
        subject: { id: 'u1', name: 'Ann' },
        minimum: 3,
        ratingScale: ['Low', 'High'],
        response: '',
        questions: [{ id: 'q1', heading: 'Delivery', answerType: 'ratingText', reviewTypes: ['self', 'peer'] }],
        reviews: [
          { type: 'self', reviewer: { id: '', name: '' }, answers: { q1: { rating: 2, text: '<p>a</p><p>b</p>' } } },
        ],
        combined: [{ type: 'peer', withheld: false, count: 3, answers: { q1: [{ rating: 1 }] } }],
      } as any,
    ]);

    expect(rows.slice(1).map(r => r.slice(5))).toEqual([
      ['Deleted user', 'Delivery', 'High', 'a\nb'],
      ['', 'Delivery', 'Low', ''],
    ]);
    expect(textLines('<img src="x" onerror="alert(1)">ok')).toBe('ok');
    expect(textLines('<a href="https://example.com">doc</a>')).toBe('doc (https://example.com)');
  });
});
