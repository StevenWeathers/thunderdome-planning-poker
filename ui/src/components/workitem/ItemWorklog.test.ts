import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import ItemWorklog from './ItemWorklog.svelte';
import { user } from '../../stores';

const person = (id: string, name: string) => ({ id, name, avatar: '', gravatarHash: '', pictureUrl: '' });

const worklog = {
  entries: [
    {
      id: 'w1',
      itemId: 'i1',
      author: person('me', 'Sam'),
      timeSpentMinutes: 90,
      remainingMinutes: 240,
      startedAt: new Date(2026, 11, 1, 9, 30).toISOString(),
      description: '<p>Pairing on the <strong>import</strong></p>',
      createdAt: new Date().toISOString(),
    },
    {
      id: 'w2',
      itemId: 'i1',
      author: person('other', 'Alex'),
      timeSpentMinutes: 30,
      remainingMinutes: null,
      startedAt: new Date(2026, 10, 30, 14, 0).toISOString(),
      description: '',
      createdAt: new Date().toISOString(),
    },
  ],
  totalMinutes: 120,
  remainingMinutes: 240,
};

const empty = { entries: [], totalMinutes: 0, remainingMinutes: null };

function setup({
  data = worklog,
  readOnly = false,
  isAdmin = false,
  failure = '',
  startLogging = false,
  estimate = 0,
} = {}) {
  const xfetch = vi.fn((_: string, config?: any) => {
    if (config?.method && failure) {
      return Promise.reject([new Error(), { status: 400, json: () => Promise.resolve({ error: failure }) }]);
    }

    return Promise.resolve({ json: () => Promise.resolve({ data }) } as Response);
  });
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  const onChange = vi.fn();
  render(ItemWorklog, {
    xfetch,
    notifications,
    projectPrefix: '/api/projects/p1',
    itemId: 'i1',
    readOnly,
    isAdmin,
    onChange,
    startLogging,
    originalEstimateHours: estimate,
  });

  return { xfetch, notifications, onChange };
}

const base = '/api/projects/p1/items/i1/worklog';

describe('ItemWorklog', () => {
  beforeEach(() => {
    user.create({ id: 'me', name: 'Sam', rank: 'REGISTERED' } as any);
  });

  it('shows the time logged and remaining, and each entry', async () => {
    setup();

    await expect.element(page.getByTestId('item-worklog-total')).toHaveTextContent('2h');
    await expect.element(page.getByTestId('item-worklog-remaining')).toHaveTextContent('4h');
    const first = page.getByTestId('item-worklog-entry').first();
    await expect.element(first).toHaveTextContent('1h 30m');
    await expect.element(first).toHaveTextContent('4h remaining');
    await expect.element(first).toHaveTextContent('Sam');
    await expect.element(first).toHaveTextContent('Pairing on the import');
    await expect.element(page.getByTestId('item-worklog-entry').nth(1)).toHaveTextContent('Alex');
  });

  it.each([
    [1.5, 'over', 'Over estimate', '30m'],
    [3, 'under', 'Under estimate', '1h'],
    [2, 'on', 'On estimate', '0m'],
  ])('compares the time logged with a %sh estimate (%s)', async (estimate, _name, label, diff) => {
    setup({ estimate });
    const variance = page.getByTestId('item-worklog-variance');
    await expect.element(variance).toHaveTextContent(diff);
    await expect.element(page.getByText(label)).toBeVisible();
  });

  it('shows no comparison without an estimate or without logged time', async () => {
    setup({ data: empty, estimate: 2 });
    await expect.element(page.getByTestId('item-worklog-total')).toBeVisible();
    expect(page.getByTestId('item-worklog-variance').query()).toBeNull();
  });

  it('says when nothing was estimated', async () => {
    setup({ data: empty });

    await expect.element(page.getByTestId('item-worklog-remaining')).toHaveTextContent('Not estimated');
  });

  it('starts the work now, to the minute', async () => {
    setup({ data: empty });

    await userEvent.click(page.getByTestId('item-log-work'));

    const value = (page.getByLabelText('Date and time started').element() as HTMLInputElement).value;
    expect(Math.abs(new Date(value).getTime() - Date.now())).toBeLessThan(2 * 60 * 1000);
  });

  it('logs work with its start and description, then reads the work log again', async () => {
    const { xfetch, notifications, onChange } = setup({ data: empty });

    await userEvent.click(page.getByTestId('item-log-work'));
    await userEvent.fill(page.getByLabelText('Time spent'), '1h 30m');
    await userEvent.fill(page.getByLabelText('Time remaining (optional)'), '2h');
    await userEvent.fill(page.getByLabelText('Date and time started'), '2026-12-01T09:30');
    await userEvent.click(page.getByRole('textbox', { name: 'Work description (optional)' }));
    await userEvent.keyboard('Spike and notes');
    await userEvent.click(page.getByTestId('item-save-worklog'));

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith(base, {
        method: 'POST',
        body: {
          timeSpentMinutes: 90,
          remainingMinutes: 120,
          startedAt: new Date(2026, 11, 1, 9, 30).toISOString(),
          description: expect.stringContaining('Spike and notes'),
        },
      }),
    );
    await vi.waitFor(() => expect(onChange).toHaveBeenCalled());
    expect(notifications.success).toHaveBeenCalledWith('Work logged.');
  });

  it.each(['0', '0m'])('sets the time remaining to nothing with %s, after it was set to something else', async zero => {
    // the work log already holds an estimate of 4h
    const { xfetch } = setup();

    await userEvent.click(page.getByTestId('item-log-work'));
    await userEvent.fill(page.getByLabelText('Time spent'), '30m');
    await userEvent.fill(page.getByLabelText('Time remaining (optional)'), zero);
    await expect.element(page.getByTestId('item-save-worklog')).toBeEnabled();
    await userEvent.click(page.getByTestId('item-save-worklog'));

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith(base, {
        method: 'POST',
        body: expect.objectContaining({ timeSpentMinutes: 30, remainingMinutes: 0 }),
      }),
    );
  });

  it('still needs time spent to be at least a minute', async () => {
    setup({ data: empty });

    await userEvent.click(page.getByTestId('item-log-work'));
    await userEvent.fill(page.getByLabelText('Time spent'), '0m');

    await expect.element(page.getByTestId('item-save-worklog')).toBeDisabled();
  });

  it('can not be saved without a time that can be read', async () => {
    setup({ data: empty });

    await userEvent.click(page.getByTestId('item-log-work'));
    await expect.element(page.getByTestId('item-save-worklog')).toBeDisabled();

    await userEvent.fill(page.getByLabelText('Time spent'), '90');
    await expect.element(page.getByTestId('item-save-worklog')).toBeDisabled();

    await userEvent.fill(page.getByLabelText('Time spent'), '90m');
    await expect.element(page.getByTestId('item-save-worklog')).toBeEnabled();

    await userEvent.fill(page.getByLabelText('Time remaining (optional)'), 'soon');
    await expect.element(page.getByTestId('item-save-worklog')).toBeDisabled();
  });

  it('shows what was done as formatted text', async () => {
    setup();

    const description = page.getByTestId('item-worklog-description');
    await expect.element(description).toHaveTextContent('Pairing on the import');
    expect(description.element().querySelector('strong')?.textContent).toBe('import');
  });

  it('puts cancel and log work side by side, to the right', async () => {
    setup({ data: empty });

    await userEvent.click(page.getByTestId('item-log-work'));
    // the form has the buttons now
    expect(page.getByTestId('item-log-work').query()).toBeNull();
    const cancel = page.getByTestId('item-cancel-worklog');
    const save = page.getByTestId('item-save-worklog');
    await expect.element(cancel).toBeVisible();

    // styles aren't loaded in the test browser, so the row is checked by its markup: one right aligned row, cancel first
    const row = save.element().parentElement as HTMLElement;
    expect(cancel.element().parentElement).toBe(row);
    expect(row.classList.contains('flex')).toBe(true);
    expect(row.classList.contains('justify-end')).toBe(true);
    expect(Array.from(row.children).map(child => child.getAttribute('data-testid'))).toEqual([
      'item-cancel-worklog',
      'item-save-worklog',
    ]);
  });

  it('closes the form on cancel, without saving, and offers to log work again', async () => {
    const { xfetch } = setup({ data: empty });

    await userEvent.click(page.getByTestId('item-log-work'));
    await userEvent.fill(page.getByLabelText('Time spent'), '1h');
    await userEvent.click(page.getByTestId('item-cancel-worklog'));

    expect(page.getByTestId('item-worklog-form').query()).toBeNull();
    await expect.element(page.getByTestId('item-log-work')).toBeVisible();
    expect(xfetch).not.toHaveBeenCalledWith(base, expect.objectContaining({ method: 'POST' }));
  });

  it('can not be saved without a start', async () => {
    setup({ data: empty });

    await userEvent.click(page.getByTestId('item-log-work'));
    await userEvent.fill(page.getByLabelText('Time spent'), '1h');
    await expect.element(page.getByTestId('item-save-worklog')).toBeEnabled();

    await userEvent.clear(page.getByLabelText('Date and time started'));
    await expect.element(page.getByTestId('item-save-worklog')).toBeDisabled();
  });

  it('changes an entry of its author', async () => {
    const { xfetch, notifications } = setup();

    await userEvent.click(page.getByRole('button', { name: 'Edit 1h 30m of work' }));
    await expect.element(page.getByLabelText('Time spent')).toHaveValue('1h 30m');
    await expect.element(page.getByLabelText('Time remaining (optional)')).toHaveValue('4h');
    await expect.element(page.getByLabelText('Date and time started')).toHaveValue('2026-12-01T09:30');
    await expect
      .element(page.getByRole('textbox', { name: 'Work description (optional)' }))
      .toHaveTextContent('Pairing on the import');
    await userEvent.fill(page.getByLabelText('Time spent'), '2h');
    await userEvent.fill(page.getByLabelText('Time remaining (optional)'), '');
    await userEvent.click(page.getByTestId('item-save-worklog'));

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith(`${base}/w1`, {
        method: 'PUT',
        body: {
          timeSpentMinutes: 120,
          remainingMinutes: null,
          startedAt: new Date(2026, 11, 1, 9, 30).toISOString(),
          description: '<p>Pairing on the <strong>import</strong></p>',
        },
      }),
    );
    await vi.waitFor(() => expect(notifications.success).toHaveBeenCalledWith('Work log entry updated.'));
  });

  it('says why the server refused the work', async () => {
    const { notifications } = setup({ data: empty, failure: 'WORKLOG_LIMIT_REACHED' });

    await userEvent.click(page.getByTestId('item-log-work'));
    await userEvent.fill(page.getByLabelText('Time spent'), '1h');
    await userEvent.click(page.getByTestId('item-save-worklog'));

    await vi.waitFor(() =>
      expect(notifications.danger).toHaveBeenCalledWith('An item can have up to 1000 work log entries.'),
    );
  });

  it('removes an entry of its author', async () => {
    const { xfetch, notifications, onChange } = setup();

    await userEvent.click(page.getByRole('button', { name: 'Remove 1h 30m of work' }));

    expect(xfetch).toHaveBeenCalledWith(`${base}/w1`, { method: 'DELETE' });
    await vi.waitFor(() => expect(onChange).toHaveBeenCalled());
    expect(notifications.success).toHaveBeenCalledWith('Work log entry removed.');
  });

  it("leaves another's entry alone", async () => {
    setup();

    expect(page.getByRole('button', { name: 'Edit 30m of work' }).query()).toBeNull();
    expect(page.getByRole('button', { name: 'Remove 30m of work' }).query()).toBeNull();
  });

  it('lets an admin remove, but not change, what others logged', async () => {
    setup({ isAdmin: true });

    await expect.element(page.getByRole('button', { name: 'Remove 30m of work' })).toBeVisible();
    expect(page.getByRole('button', { name: 'Edit 30m of work' }).query()).toBeNull();
  });

  it('shows an archived item its work without a way to change it', async () => {
    setup({ readOnly: true });

    await expect.element(page.getByTestId('item-worklog-total')).toHaveTextContent('2h');
    expect(page.getByTestId('item-log-work').query()).toBeNull();
    expect(page.getByRole('button', { name: 'Edit 1h 30m of work' }).query()).toBeNull();
    expect(page.getByRole('button', { name: 'Remove 1h 30m of work' }).query()).toBeNull();
  });

  it('shows an archived item without work as nothing logged, with no way to log any', async () => {
    setup({ data: empty, readOnly: true });

    await expect.element(page.getByTestId('item-worklog-total')).toHaveTextContent('0m');
    expect(page.getByTestId('item-log-work').query()).toBeNull();
  });

  it('opens with the form ready when asked to start logging', async () => {
    setup({ data: empty, startLogging: true });

    await expect.element(page.getByLabelText('Time spent')).toBeVisible();
    await vi.waitFor(() => expect(document.activeElement?.id).toBe('item-worklog-spent'));
  });

  it('does not open the form of an archived item when asked to start logging', async () => {
    setup({ readOnly: true, startLogging: true });

    await expect.element(page.getByTestId('item-worklog-total')).toBeVisible();
    expect(page.getByLabelText('Time spent').query()).toBeNull();
  });
});
