import { beforeEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';

import HolidaysList from './HolidaysList.svelte';
import { user } from '../../stores';

const holidays = [
  { id: 'h1', name: 'New Year', date: '2027-01-01', scope: 'organization' },
  { id: 'h2', name: 'Team offsite', date: '2027-03-01', scope: 'team' },
];

function setup(props: Record<string, any> = {}) {
  const xfetch = vi.fn((url: string, options?: any) =>
    Promise.resolve({
      json: () => Promise.resolve({ data: options?.method ? null : holidays }),
    } as Response),
  );
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  render(HolidaysList, {
    xfetch: xfetch as any,
    notifications,
    apiPrefix: '/api/teams/t1',
    ownScope: 'team',
    ...props,
  });

  return { xfetch, notifications };
}

describe('HolidaysList', () => {
  beforeEach(() => {
    user.create({ id: 'u1', name: 'Sam', rank: 'REGISTERED' } as any);
  });

  it('lists the holidays with where they were set', async () => {
    setup();

    await expect.element(page.getByTestId('holiday-h1')).toHaveTextContent('New Year');
    await expect.element(page.getByTestId('holiday-h1')).toHaveTextContent('Organization');
    await expect.element(page.getByTestId('holiday-h2')).toHaveTextContent('Team');
    await expect.element(page.getByTestId('holiday-add')).not.toBeInTheDocument();
  });

  it('only removes holidays set at its own level', async () => {
    const { xfetch } = setup({ canManage: true });

    await expect.element(page.getByTestId('holiday-remove-h1')).not.toBeInTheDocument();
    await page.getByTestId('holiday-remove-h2').click();

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledWith('/api/teams/t1/holidays/h2', { method: 'DELETE' }));
  });

  it('adds a holiday', async () => {
    const { xfetch, notifications } = setup({ canManage: true });

    await page.getByTestId('holiday-name').fill('  Founders Day ');
    await page.getByTestId('holiday-date').fill('2027-05-03');
    await page.getByTestId('holiday-add').click();

    await vi.waitFor(() => expect(notifications.success).toHaveBeenCalled());
    expect(xfetch).toHaveBeenCalledWith('/api/teams/t1/holidays', {
      method: 'POST',
      body: { name: 'Founders Day', date: '2027-05-03' },
    });
  });
});
