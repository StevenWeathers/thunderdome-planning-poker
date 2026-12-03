import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { describe, expect, it } from 'vitest';
import Timesheet from './Timesheet.svelte';
import type { TimesheetSection } from './timesheet';

const section = (name: string, memberId: string): TimesheetSection => ({
  memberId,
  name,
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
