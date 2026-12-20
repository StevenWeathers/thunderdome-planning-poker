import { describe, it, expect, vi } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import CheckinReminderSetting from './CheckinReminderSetting.svelte';
import CheckinReminderPreference from '../user/CheckinReminderPreference.svelte';

const json = (data: unknown) => Promise.resolve(new Response(JSON.stringify({ data })));
const notify = () => ({ danger: vi.fn(), success: vi.fn() }) as any;

describe('CheckinReminderSetting', () => {
  it('saves whether and when the team is reminded', async () => {
    const xfetch = vi
      .fn()
      .mockImplementation(() => json({ enabled: false, sendTime: '09:00', timeZone: 'Asia/Tokyo' }));
    const notifications = notify();
    render(CheckinReminderSetting, { xfetch, notifications, teamPrefix: '/api/teams/t1' });

    await page.getByTestId('checkin-reminder').click();
    await expect.element(page.getByText('Asia/Tokyo')).toBeVisible();
    await page.getByRole('checkbox', { name: 'Remind the team to check in' }).click();
    await page.getByLabelText('Time').fill('16:30');
    await page.getByTestId('checkin-reminder-save').click();

    await vi.waitFor(() => expect(notifications.success).toHaveBeenCalled());
    expect(xfetch).toHaveBeenLastCalledWith('/api/teams/t1/checkin-reminder', {
      method: 'PUT',
      body: { enabled: true, sendTime: '16:30' },
    });
    expect(page.getByRole('dialog').query()).toBeNull();
  });
});

describe('CheckinReminderPreference', () => {
  const choice = () => page.getByRole('checkbox', { name: /Remind me to check in/ });
  const path = '/api/users/u1/notifications/checkin-reminders';

  it('saves turning reminders off', async () => {
    const xfetch = vi.fn().mockImplementation(() => json({ reminders: true }));
    render(CheckinReminderPreference, { xfetch, notifications: notify(), userId: 'u1' });

    await expect.element(choice()).toBeChecked();
    await choice().click();

    expect(xfetch).toHaveBeenLastCalledWith(path, { method: 'PUT', body: { reminders: false } });
  });

  it('keeps the box as it was when saving fails', async () => {
    const xfetch = vi
      .fn()
      .mockImplementation((_url: string, options?: object) =>
        options ? Promise.reject(['', new Response()]) : json({ reminders: true }),
      );
    const notifications = notify();
    render(CheckinReminderPreference, { xfetch, notifications, userId: 'u1' });

    await expect.element(choice()).toBeChecked();
    await choice().click();

    await vi.waitFor(() => expect(notifications.danger).toHaveBeenCalled());
    await expect.element(choice()).toBeChecked();
  });
});
