import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import ProjectTimesheet from './ProjectTimesheet.svelte';
import { formatDayForInput } from '../../dateUtils';
import { weekOf } from '../../components/report/timesheet';
import { user } from '../../stores';

const row = (userId: string, itemKey: string, date: string, minutes: number) => ({
  userId,
  itemId: `id-${itemKey}`,
  itemKey,
  itemTitle: `Title ${itemKey}`,
  date,
  minutes,
});

const members = [
  { id: 'sam', name: 'Sam', totalMinutes: 210 },
  { id: 'alex', name: 'Alex', totalMinutes: 60 },
];

const week = weekOf(formatDayForInput(new Date()));
const monday = week.from;
const tuesday = new Date(Date.parse(`${monday}T00:00:00Z`) + 86400000).toISOString().slice(0, 10);

// those who have access to the project, whether or not they logged time
const jo = { id: '6f1c1f7e-8a3b-4f43-9a55-0f6a3c1b2d10', name: 'Jo' };

const allRows = [
  row('sam', 'APP-9', monday, 30),
  row('sam', 'APP-9', tuesday, 120),
  row('sam', 'APP-10', monday, 60),
  row('alex', 'APP-3', tuesday, 60),
];

function setup({ empty = false, failure = false, registered = true, listed = members } = {}) {
  const xfetch = vi.fn((url: string) => {
    if (failure && url.includes('/timesheet')) {
      return Promise.reject([new Error(), { status: 500 }]);
    }
    if (url.includes('/timesheet?')) {
      const query = new URL(url, 'http://localhost').searchParams;
      const who = query.get('userId');
      const rows = empty ? [] : allRows.filter(entry => !who || entry.userId === who);

      return Promise.resolve({
        json: () =>
          Promise.resolve({
            data: { from: query.get('from'), to: query.get('to'), members: empty ? [] : listed, rows },
          }),
      } as Response);
    }

    const data = url.endsWith('/assignable-users') ? [jo] : { name: 'App' };

    return Promise.resolve({ json: () => Promise.resolve({ data, meta: {} }) } as Response);
  });
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  const router = { route: vi.fn() };
  if (!registered) {
    user.delete();
  }
  render(ProjectTimesheet, { xfetch: xfetch as any, notifications, router, projectId: 'p1' });

  return { xfetch, notifications, router };
}

const timesheetCalls = (xfetch: ReturnType<typeof vi.fn>) =>
  xfetch.mock.calls
    .map(call => new URL(call[0] as string, 'http://localhost'))
    .filter(url => url.pathname.endsWith('/timesheet'));

describe('ProjectTimesheet', () => {
  beforeEach(() => {
    user.create({ id: 'u1', name: 'Sam', rank: 'REGISTERED' } as any);
  });

  afterEach(() => {
    window.history.replaceState(null, '', window.location.pathname);
    user.delete();
    vi.restoreAllMocks();
  });

  it('shows this week, in the viewer time zone, by member and ticket', async () => {
    const { xfetch } = setup();

    await expect.element(page.getByTestId('timesheet-total')).toHaveTextContent('4h 30m');
    const [call] = timesheetCalls(xfetch);
    expect(call.searchParams.get('from')).toBe(week.from);
    expect(call.searchParams.get('to')).toBe(week.to);
    expect(call.searchParams.get('offset')).toBe(String(-new Date().getTimezoneOffset()));
    expect(call.searchParams.has('userId')).toBe(false);

    const sections = page.getByTestId('timesheet-member');
    await expect.element(sections.nth(0).getByTestId('timesheet-member-name')).toHaveTextContent('Sam');
    await expect.element(sections.nth(0).getByTestId('timesheet-member-total')).toHaveTextContent('3h 30m');
    await expect.element(sections.nth(1).getByTestId('timesheet-member-name')).toHaveTextContent('Alex');

    // a column for each day of the week, tickets in key order, each linked to its item
    const tickets = sections.nth(0).getByTestId('timesheet-ticket');
    await expect.element(tickets.nth(0)).toHaveTextContent('APP-9');
    await expect.element(tickets.nth(0)).toHaveTextContent('Title APP-9');
    await expect.element(tickets.nth(1)).toHaveTextContent('APP-10');
    await expect.element(tickets.nth(0).getByRole('link')).toHaveAttribute('href', '/projects/p1/items/id-APP-9');
    expect(sections.nth(0).element().querySelectorAll('thead th')).toHaveLength(1 + 7 + 1);
    await expect.element(tickets.nth(0).getByTestId('timesheet-ticket-total')).toHaveTextContent('2h 30m');
    expect(tickets.nth(0).element().querySelector(`[data-day="${monday}"]`)?.textContent).toBe('30m');
    expect(tickets.nth(0).element().querySelector(`[data-day="${tuesday}"]`)?.textContent).toBe('2h');
    await expect.element(sections.nth(0).getByTestId('timesheet-day-total').nth(0)).toHaveTextContent('1h 30m');
  });

  it('shows one member alone, asking the server for theirs', async () => {
    const { xfetch } = setup();
    await expect.element(page.getByTestId('timesheet-member')).toHaveLength(2);

    await userEvent.selectOptions(page.getByLabelText('Member'), 'alex');

    await vi.waitFor(() => expect(timesheetCalls(xfetch).at(-1)?.searchParams.get('userId')).toBe('alex'));
    await expect.element(page.getByTestId('timesheet-member')).toHaveLength(1);
    await expect.element(page.getByTestId('timesheet-member-name')).toHaveTextContent('Alex');
    await expect.element(page.getByTestId('timesheet-total')).toHaveTextContent('1h');
    // the others are still there to pick
    await expect.element(page.getByRole('option', { name: 'Sam' })).toBeInTheDocument();

    await userEvent.selectOptions(page.getByLabelText('Member'), '');
    await expect.element(page.getByTestId('timesheet-member')).toHaveLength(2);
  });

  it('moves to the period before and after, by as many days as it covers', async () => {
    const { xfetch } = setup();
    await expect.element(page.getByTestId('timesheet-total')).toBeVisible();

    await userEvent.click(page.getByRole('button', { name: 'Previous period' }));
    await vi.waitFor(() => expect(timesheetCalls(xfetch)).toHaveLength(2));
    const before = timesheetCalls(xfetch)[1].searchParams;
    expect(before.get('from')).toBe(
      new Date(Date.parse(`${week.from}T00:00:00Z`) - 7 * 86400000).toISOString().slice(0, 10),
    );
    expect(before.get('to')).toBe(
      new Date(Date.parse(`${week.to}T00:00:00Z`) - 7 * 86400000).toISOString().slice(0, 10),
    );

    await userEvent.click(page.getByRole('button', { name: 'Next period' }));
    await userEvent.click(page.getByRole('button', { name: 'Next period' }));
    await vi.waitFor(() => expect(timesheetCalls(xfetch)).toHaveLength(4));
    expect(timesheetCalls(xfetch)[3].searchParams.get('from')).toBe(
      new Date(Date.parse(`${week.from}T00:00:00Z`) + 7 * 86400000).toISOString().slice(0, 10),
    );

    await userEvent.click(page.getByTestId('timesheet-this-week'));
    await vi.waitFor(() => expect(timesheetCalls(xfetch)).toHaveLength(5));
    expect(timesheetCalls(xfetch)[4].searchParams.get('from')).toBe(week.from);
  });

  it('asks again for the days chosen, and lays out a column for each', async () => {
    const { xfetch } = setup();
    await expect.element(page.getByTestId('timesheet-total')).toBeVisible();

    await userEvent.fill(page.getByLabelText('From'), '2026-12-01');
    await userEvent.fill(page.getByLabelText('To'), '2026-12-03');

    await vi.waitFor(() => expect(timesheetCalls(xfetch).at(-1)?.searchParams.get('to')).toBe('2026-12-03'));
    expect(timesheetCalls(xfetch).at(-1)?.searchParams.get('from')).toBe('2026-12-01');
    await vi.waitFor(() =>
      expect(page.getByTestId('timesheet-member').first().element().querySelectorAll('thead th')).toHaveLength(
        1 + 3 + 1,
      ),
    );
  });

  it('does not ask for days that end before they begin, or too many of them', async () => {
    const { xfetch } = setup();
    await expect.element(page.getByTestId('timesheet-total')).toBeVisible();
    const asked = timesheetCalls(xfetch).length;

    await userEvent.fill(page.getByLabelText('From'), '2099-12-10');
    await userEvent.fill(page.getByLabelText('To'), '2099-12-01');
    await expect.element(page.getByTestId('timesheet-range-invalid')).toHaveTextContent('up to 62 days');

    await userEvent.fill(page.getByLabelText('To'), '2101-12-01');
    await expect.element(page.getByTestId('timesheet-range-invalid')).toBeVisible();
    expect(timesheetCalls(xfetch)).toHaveLength(asked);
    expect(page.getByTestId('timesheet-member').query()).toBeNull();
  });

  it('says when no work was logged, with nothing to export', async () => {
    setup({ empty: true });

    await expect.element(page.getByTestId('timesheet-empty')).toHaveTextContent('No work was logged in this period.');
    await expect.element(page.getByTestId('timesheet-export')).toBeDisabled();
  });

  it('exports what is shown as a CSV file', async () => {
    setup();
    await expect.element(page.getByTestId('timesheet-total')).toBeVisible();
    let blob: Blob | undefined;
    vi.spyOn(URL, 'createObjectURL').mockImplementation(value => {
      blob = value as Blob;
      return 'blob:timesheet';
    });
    vi.spyOn(URL, 'revokeObjectURL').mockImplementation(() => {});
    const clicked = vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => {});

    await userEvent.click(page.getByTestId('timesheet-export'));

    expect(clicked).toHaveBeenCalled();
    const text = await blob!.text();
    const lines = text.trimEnd().split('\r\n');
    expect(lines[0]).toBe('Member,Type,Ticket,Title,Date,Hours');
    expect(lines).toContain(`Sam,Work item,APP-9,Title APP-9,${monday},0.50`);
    expect(lines).toContain(`Alex,Work item,APP-3,Title APP-3,${tuesday},1.00`);
    expect(lines).toHaveLength(1 + 4);
  });

  it('says when the timesheet could not be read', async () => {
    const { notifications } = setup({ failure: true });

    await vi.waitFor(() => expect(notifications.danger).toHaveBeenCalledWith('Failed to load the timesheet.'));
  });

  const address = () => Object.fromEntries(new URLSearchParams(window.location.search));
  const openAt = (search: string) => window.history.replaceState(null, '', search);

  it('names the week shown in the address, and no member for all of them', async () => {
    setup();

    await expect.element(page.getByTestId('timesheet-total')).toBeVisible();
    expect(address()).toEqual({ from: week.from, to: week.to });
  });

  it('shows the days and the member the address names', async () => {
    openAt(`?from=2026-12-01&to=2026-12-03&userId=${jo.id}`);
    const { xfetch } = setup({ empty: true });

    await expect.element(page.getByTestId('timesheet-empty')).toBeVisible();
    const calls = timesheetCalls(xfetch);
    expect(calls).toHaveLength(1);
    expect(Object.fromEntries(calls[0].searchParams)).toMatchObject({
      from: '2026-12-01',
      to: '2026-12-03',
      userId: jo.id,
    });
    await expect.element(page.getByLabelText('From')).toHaveValue('2026-12-01');
    await expect.element(page.getByLabelText('To')).toHaveValue('2026-12-03');
    // they logged nothing then, and are named all the same
    await expect.element(page.getByLabelText('Member')).toHaveValue(jo.id);
    await expect.element(page.getByRole('option', { name: 'Jo' })).toBeInTheDocument();
  });

  it('does not call a member it cannot name deleted', async () => {
    openAt('?userId=0b7e6a52-2d7c-4a7e-9d0a-5d2f4b8c9e11');
    setup({ empty: true });

    await expect.element(page.getByRole('option', { name: 'Unknown member' })).toBeInTheDocument();
    expect(page.getByRole('option', { name: 'Deleted user' }).query()).toBeNull();
  });

  it('shows this week when the days in the address are no good', async () => {
    openAt('?from=2026-12-09&to=2026-12-01');
    const { xfetch } = setup();

    await expect.element(page.getByTestId('timesheet-total')).toBeVisible();
    expect(timesheetCalls(xfetch)[0].searchParams.get('from')).toBe(week.from);
    expect(address()).toEqual({ from: week.from, to: week.to });
  });

  it('keeps the address up with the days and the member chosen', async () => {
    const listed = [...members, { id: jo.id, name: jo.name, totalMinutes: 0 }];
    setup({ listed });
    await expect.element(page.getByTestId('timesheet-total')).toBeVisible();

    await userEvent.fill(page.getByLabelText('From'), '2026-12-01');
    await userEvent.fill(page.getByLabelText('To'), '2026-12-03');
    await vi.waitFor(() => expect(address()).toEqual({ from: '2026-12-01', to: '2026-12-03' }));

    await userEvent.click(page.getByRole('button', { name: 'Next period' }));
    await vi.waitFor(() => expect(address()).toEqual({ from: '2026-12-04', to: '2026-12-06' }));

    await userEvent.selectOptions(page.getByLabelText('Member'), jo.id);
    await vi.waitFor(() => expect(address()).toEqual({ from: '2026-12-04', to: '2026-12-06', userId: jo.id }));

    await userEvent.click(page.getByTestId('timesheet-this-week'));
    await vi.waitFor(() => expect(address()).toEqual({ from: week.from, to: week.to, userId: jo.id }));

    await userEvent.selectOptions(page.getByLabelText('Member'), '');
    await vi.waitFor(() => expect(address()).toEqual({ from: week.from, to: week.to }));
  });

  it('names the member picked in the address while the days chosen cannot be shown', async () => {
    setup();
    await expect.element(page.getByTestId('timesheet-total')).toBeVisible();

    await userEvent.fill(page.getByLabelText('From'), '2099-12-10');
    await expect.element(page.getByTestId('timesheet-range-invalid')).toBeVisible();
    await userEvent.selectOptions(page.getByLabelText('Member'), 'alex');

    await vi.waitFor(() => expect(address()).toEqual({ from: week.from, to: week.to, userId: 'alex' }));
  });

  it('sends those who are not registered to sign in', async () => {
    const { router, xfetch } = setup({ registered: false });

    await vi.waitFor(() => expect(router.route).toHaveBeenCalled());
    expect(xfetch).not.toHaveBeenCalled();
  });
});
