import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';

import DigestSchedule from './DigestSchedule.svelte';
import DigestChoice from './DigestChoice.svelte';

const respond = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) });

describe('DigestSchedule', () => {
  const setting = { enabled: true, weekdays: 62, sendHour: 8, timezone: 'Europe/Paris' };

  it('shows the schedule, with the weekdays chosen', async () => {
    const xfetch = vi.fn(() => respond(setting));
    render(DigestSchedule, {
      xfetch,
      notifications: { success: vi.fn(), danger: vi.fn() },
      apiPrefix: '/api/teams/t1',
    } as any);

    await expect.element(page.getByLabelText('Email this team a digest')).toBeChecked();
    await expect.element(page.getByLabelText('Monday')).toBeChecked();
    await expect.element(page.getByLabelText('Sunday')).not.toBeChecked();
    expect(xfetch).toHaveBeenCalledWith('/api/teams/t1/digest/settings');
  });

  it('saves a changed schedule', async () => {
    const xfetch = vi.fn(() => respond(setting));
    const notifications = { success: vi.fn(), danger: vi.fn() };
    render(DigestSchedule, { xfetch, notifications, apiPrefix: '/api/teams/t1' } as any);

    await userEvent.click(page.getByLabelText('Sunday'));
    await userEvent.click(page.getByLabelText('Monday'));
    await userEvent.click(page.getByTestId('digest-schedule-save'));

    await vi.waitFor(() => expect(notifications.success).toHaveBeenCalledWith('Digest schedule saved'));
    expect(xfetch).toHaveBeenLastCalledWith('/api/teams/t1/digest/settings', {
      method: 'PUT',
      body: { ...setting, weekdays: 62 - 2 + 1 },
    });
  });

  it("saves the viewer's own time zone when the team has none, as the picker shows it", async () => {
    const xfetch = vi.fn(() => respond({ ...setting, timezone: '' }));
    render(DigestSchedule, {
      xfetch,
      notifications: { success: vi.fn(), danger: vi.fn() },
      apiPrefix: '/api/teams/t1',
    } as any);

    await userEvent.click(page.getByTestId('digest-schedule-save'));

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledTimes(2));
    const body = (xfetch.mock.calls[1] as any[])[1].body;
    expect(body.timezone).toBe(Intl.DateTimeFormat().resolvedOptions().timeZone);
  });

  it('cannot be saved without a weekday', async () => {
    render(DigestSchedule, {
      xfetch: vi.fn(() => respond({ ...setting, weekdays: 2 })),
      notifications: { success: vi.fn(), danger: vi.fn() },
      apiPrefix: '/api/teams/t1',
    } as any);

    await userEvent.click(page.getByLabelText('Monday'));

    await expect.element(page.getByTestId('digest-schedule-save')).toBeDisabled();
  });
});

describe('DigestChoice', () => {
  it('saves how often the member wants it', async () => {
    const xfetch = vi.fn(() => respond({ frequency: 'every' }));
    const notifications = { success: vi.fn(), danger: vi.fn() };
    render(DigestChoice, { xfetch, notifications, apiPrefix: '/api/teams/t1' } as any);

    await expect.element(page.getByLabelText('Email me this digest')).toHaveValue('every');
    await userEvent.selectOptions(page.getByLabelText('Email me this digest'), 'off');

    await vi.waitFor(() => expect(notifications.success).toHaveBeenCalledWith('Digest email choice saved'));
    expect(xfetch).toHaveBeenLastCalledWith('/api/teams/t1/digest/me', { method: 'PUT', body: { frequency: 'off' } });
  });
});
