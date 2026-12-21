import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { describe, expect, it } from 'vitest';
import Timesheet from './Timesheet.svelte';
import type { TimesheetSection } from './timesheet';

const section = (name: string, memberId: string): TimesheetSection => ({
  memberId,
  name,
  entries: [],
  tickets: [
    {
      itemId: 'i1',
      itemKey: 'APP-1',
      itemTitle: 'Login page',
      minutes: { '2026-12-01': 90, '2026-12-03': 30 },
      total: 120,
    },
  ],
  dayTotals: { '2026-12-01': 90, '2026-12-03': 30 },
  total: 120,
});

const days = ['2026-12-01', '2026-12-02', '2026-12-03'];

describe('Timesheet', () => {
  it('has a column for each day, left empty where there was no work, and totals', async () => {
    render(Timesheet, { sections: [section('Sam', 'sam')], days, projectId: 'p1' });

    const ticket = page.getByTestId('timesheet-ticket');
    const cells = Array.from(ticket.element().querySelectorAll('td[data-day]')).map(cell => cell.textContent);
    expect(cells).toEqual(['1h 30m', '', '30m']);
    await expect.element(page.getByTestId('timesheet-ticket-total')).toHaveTextContent('2h');
    const totals = Array.from(page.getByRole('table').element().querySelectorAll('tfoot td')).map(
      cell => cell.textContent,
    );
    expect(totals).toEqual(['1h 30m', '', '30m', '2h']);
  });

  it('is a table that names whose time it is, for those who cannot see it', async () => {
    render(Timesheet, { sections: [section('Sam', 'sam')], days, projectId: 'p1' });

    await expect.element(page.getByRole('table', { name: 'Time logged by Sam' })).toBeVisible();
    expect(page.getByRole('columnheader').elements()).toHaveLength(1 + 3 + 1);
  });

  it('lists work whose author is gone as a deleted user', async () => {
    render(Timesheet, { sections: [section('', '')], days, projectId: 'p1' });

    await expect.element(page.getByTestId('timesheet-member-name')).toHaveTextContent('Deleted user');
  });

  it('links each ticket to its item', async () => {
    render(Timesheet, { sections: [section('Sam', 'sam')], days, projectId: 'p1' });

    await expect.element(page.getByRole('link', { name: /APP-1/ })).toHaveAttribute('href', '/projects/p1/items/i1');
  });
});

describe('Timesheet time on categories', () => {
  const withCategories = (): TimesheetSection => ({
    ...section('Sam', 'sam'),
    entries: [
      { entryId: 'e1', name: 'Meeting', color: 'blue', description: 'Kickoff', date: '2026-12-01', minutes: 15 },
      { entryId: 'e2', name: 'Meeting', color: 'blue', description: '', date: '2026-12-02', minutes: 15 },
    ],
    dayTotals: { '2026-12-01': 105, '2026-12-02': 15, '2026-12-03': 30 },
    total: 150,
  });

  it('lists them below the tickets, under a heading, with a column for each day', async () => {
    render(Timesheet, { sections: [withCategories()], days, projectId: 'p1' });

    await expect.element(page.getByText('Time not on a work item')).toBeVisible();
    const rows = page.getByTestId('timesheet-category');
    expect(rows.elements()).toHaveLength(2);
    await expect.element(rows.first()).toHaveTextContent('Meeting - Kickoff');
    await expect.element(rows.nth(1).getByRole('rowheader')).toHaveTextContent(/^Meeting$/);
    await expect.element(rows.first().getByText('Meeting')).toHaveClass(/bg-blue-100/);
    const cells = rows
      .elements()
      .map(row => Array.from(row.querySelectorAll('td[data-day]')).map(cell => cell.textContent));
    expect(cells).toEqual([
      ['15m', '', ''],
      ['', '15m', ''],
    ]);
    await expect.element(page.getByTestId('timesheet-category-total').first()).toHaveTextContent('15m');
  });

  it('adds them to the totals of the member', async () => {
    render(Timesheet, { sections: [withCategories()], days, projectId: 'p1' });

    const totals = Array.from(page.getByRole('table').element().querySelectorAll('tfoot td')).map(
      cell => cell.textContent,
    );
    expect(totals).toEqual(['1h 45m', '15m', '30m', '2h 30m']);
  });

  it('has no heading when there is none', async () => {
    render(Timesheet, { sections: [section('Sam', 'sam')], days, projectId: 'p1' });

    expect(page.getByText('Time not on a work item').query()).toBeNull();
  });
});
