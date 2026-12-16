import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';

import TeamAvailability from './TeamAvailability.svelte';
import { AppConfig } from '../../config';
import { user } from '../../stores';

const config = AppConfig as any;
const original = config.SubscriptionsEnabled;

const person = (id: string, name: string) => ({ id, name, avatar: 'abyss', gravatarHash: '', pictureUrl: '' });
const members = [
  { user: person('u1', 'Sam'), workingDays: [1, 2, 3, 4, 5], focusPercent: 80 },
  { user: person('u2', 'Alex'), workingDays: [1, 2, 3, 4], focusPercent: 100 },
];
const timeOff = [
  { id: 't1', user: person('u1', 'Sam'), startDate: '2027-01-11', endDate: '2027-01-12' },
  { id: 't2', user: person('u2', 'Alex'), startDate: '2027-01-20', endDate: '2027-01-20' },
];
const holidays = [{ id: 'h1', name: 'Founders Day', date: '2027-03-01', scope: 'team' }];

function setup(props: Record<string, any> = {}) {
  const xfetch = vi.fn((url: string, _options?: any) => {
    const data = url.includes('/availability')
      ? members
      : url.includes('/time-off')
        ? timeOff
        : url.includes('/holidays')
          ? holidays
          : null;
    return Promise.resolve({ json: () => Promise.resolve({ data }) } as Response);
  });
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  render(TeamAvailability, {
    xfetch: xfetch as any,
    notifications,
    teamPrefix: '/api/teams/t1',
    subscribed: true,
    ...props,
  });

  return { xfetch, notifications };
}

describe('TeamAvailability', () => {
  beforeEach(() => {
    user.create({ id: 'u1', name: 'Sam', rank: 'REGISTERED' } as any);
  });
  afterEach(() => {
    config.SubscriptionsEnabled = original;
  });

  it('shows when each member works, and their time off as dates only', async () => {
    setup();

    await expect.element(page.getByTestId('availability-member-u2')).toBeVisible();
    await expect.element(page.getByTestId('availability-day-u2-4')).toHaveAttribute('aria-pressed', 'true');
    await expect.element(page.getByTestId('availability-day-u2-5')).toHaveAttribute('aria-pressed', 'false');
    await expect.element(page.getByTestId('time-off-t1')).toBeVisible();
    await expect.element(page.getByTestId('time-off-t2')).toBeVisible();
    await expect.element(page.getByTestId('holiday-h1')).toHaveTextContent('Founders Day');
  });

  it('gives member names a light text colour in dark mode', async () => {
    setup();

    await expect.element(page.getByTestId('availability-member-u1')).toBeVisible();
    const name = page.getByTestId('availability-member-u1').getByText('Sam').element();
    expect(name.className).toContain('dark:text-white');
    expect(page.getByTestId('time-off-t1').getByText('Sam').element().className).toContain('dark:text-white');
  });

  it('lets a member change only their own working days and time off', async () => {
    setup();

    await expect.element(page.getByTestId('availability-save-u1')).toBeVisible();
    await expect.element(page.getByTestId('availability-save-u2')).not.toBeInTheDocument();
    await expect.element(page.getByTestId('availability-day-u2-1')).toBeDisabled();
    await expect.element(page.getByTestId('time-off-remove-t1')).toBeVisible();
    await expect.element(page.getByTestId('time-off-remove-t2')).not.toBeInTheDocument();
    await expect.element(page.getByTestId('holiday-add')).not.toBeInTheDocument();
  });

  it('lets a team admin change anyone, and add holidays', async () => {
    setup({ canManage: true });

    await expect.element(page.getByTestId('availability-save-u2')).toBeVisible();
    await expect.element(page.getByTestId('time-off-remove-t2')).toBeVisible();
    await expect.element(page.getByTestId('holiday-add')).toBeVisible();
    await expect.element(page.getByTestId('holiday-remove-h1')).toBeVisible();
  });

  it('saves the working days and focus factor', async () => {
    const { xfetch, notifications } = setup();

    await page.getByTestId('availability-day-u1-5').click();
    await page.getByLabelText('Focus %: Sam').fill('60');
    await page.getByTestId('availability-save-u1').click();

    await vi.waitFor(() => expect(notifications.success).toHaveBeenCalled());
    expect(xfetch).toHaveBeenCalledWith('/api/teams/t1/users/u1/availability', {
      method: 'PUT',
      body: { workingDays: [1, 2, 3, 4], focusPercent: 60 },
    });
  });

  it('records time off, a single day when no last day is given', async () => {
    const { xfetch, notifications } = setup();

    await page.getByTestId('time-off-start').fill('2027-02-01');
    await page.getByTestId('time-off-add').click();

    await vi.waitFor(() => expect(notifications.success).toHaveBeenCalled());
    expect(xfetch).toHaveBeenCalledWith('/api/teams/t1/users/u1/time-off', {
      method: 'POST',
      body: { startDate: '2027-02-01', endDate: '2027-02-01' },
    });
  });

  it('removes time off', async () => {
    const { xfetch } = setup();

    await page.getByTestId('time-off-remove-t1').click();

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledWith('/api/teams/t1/time-off/t1', { method: 'DELETE' }));
  });

  it('leaves changes to subscribers', async () => {
    config.SubscriptionsEnabled = true;
    setup({ subscribed: false, canManage: true });

    await expect.element(page.getByTestId('availability-member-u1')).toBeVisible();
    await expect.element(page.getByTestId('availability-save-u1')).not.toBeInTheDocument();
    await expect.element(page.getByTestId('time-off-add')).not.toBeInTheDocument();
    await expect.element(page.getByTestId('holiday-add')).not.toBeInTheDocument();
  });
});
