import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import ItemWorklogActivity from './ItemWorklogActivity.svelte';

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
      author: null,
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

function setup({ data = worklog, onLog = undefined as (() => void) | undefined, estimate = 0 } = {}) {
  const xfetch = vi.fn(() => Promise.resolve({ json: () => Promise.resolve({ data }) } as Response));
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  render(ItemWorklogActivity, {
    xfetch: xfetch as any,
    notifications,
    projectPrefix: '/api/projects/p1',
    itemId: 'i1',
    originalEstimateHours: estimate,
    onLog,
  });

  return { xfetch, notifications };
}

describe('ItemWorklogActivity', () => {
  it('compares the time logged with the original estimate', async () => {
    setup({ estimate: 1.5 });
    await expect.element(page.getByTestId('item-worklog-activity-estimate')).toHaveTextContent('1.5h');
    await expect.element(page.getByTestId('item-worklog-activity-variance')).toHaveTextContent('30m');
    await expect.element(page.getByText('Over estimate')).toBeVisible();
  });

  it('shows no estimate when there is none', async () => {
    setup();
    await expect.element(page.getByTestId('item-worklog-activity-total')).toBeVisible();
    expect(page.getByTestId('item-worklog-activity-variance').query()).toBeNull();
  });

  it('lists the work logged with its totals', async () => {
    const { xfetch } = setup();

    await expect.element(page.getByTestId('item-worklog-activity-total')).toHaveTextContent('2h');
    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/items/i1/worklog');
    const entries = page.getByTestId('item-worklog-activity-entry');
    await expect.element(entries.first()).toHaveTextContent('1h 30m');
    await expect.element(entries.first()).toHaveTextContent('4h remaining');
    await expect.element(entries.first()).toHaveTextContent('Sam');
    await expect.element(entries.first()).toHaveTextContent('Pairing on the import');
    expect(entries.first().element().querySelector('strong')?.textContent).toBe('import');
    await expect.element(entries.nth(1)).toHaveTextContent('Deleted user');
  });

  it('says when nothing has been logged', async () => {
    setup({ data: { entries: [], totalMinutes: 0, remainingMinutes: null } });

    await expect
      .element(page.getByTestId('item-worklog-activity-empty'))
      .toHaveTextContent('No work has been logged yet.');
  });

  it('offers to log work only to those who can', async () => {
    const onLog = vi.fn();
    setup({ onLog });

    await userEvent.click(page.getByTestId('item-worklog-activity-log'));
    expect(onLog).toHaveBeenCalled();
  });

  it('has no way to log work without somewhere to do it', async () => {
    setup();

    await expect.element(page.getByTestId('item-worklog-activity-total')).toBeVisible();
    expect(page.getByTestId('item-worklog-activity-log').query()).toBeNull();
  });
});
