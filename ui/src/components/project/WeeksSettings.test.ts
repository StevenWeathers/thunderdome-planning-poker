import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';

import WeeksSettings from './WeeksSettings.svelte';

const open = (xfetch: any) => {
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  const onSaved = vi.fn();
  render(WeeksSettings, {
    xfetch,
    notifications,
    url: '/api/projects/p1/cycle-settings',
    field: 'cycleWeeks',
    weeks: 6,
    testid: 'cycle-settings',
    title: 'Cycles',
    hint: '',
    label: 'Cycle length in weeks',
    savedMessage: 'Saved',
    errorMessage: 'Failed',
    onSaved,
  });

  return { notifications, onSaved };
};

describe('WeeksSettings', () => {
  it('saves the length', async () => {
    const xfetch = vi.fn(() => Promise.resolve(new Response(JSON.stringify({ data: { cycleWeeks: 4 } }))));
    const { notifications, onSaved } = open(xfetch);

    await page.getByLabelText('Cycle length in weeks').fill('4');
    await page.getByTestId('cycle-settings-save').click();

    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/cycle-settings', { method: 'PUT', body: { cycleWeeks: 4 } });
    await expect.poll(() => onSaved.mock.calls).toEqual([[4]]);
    expect(notifications.success).toHaveBeenCalledWith('Saved');
  });

  it('says when it could not be saved', async () => {
    const { notifications, onSaved } = open(vi.fn(() => Promise.reject([500, {}])));

    await page.getByTestId('cycle-settings-save').click();

    await expect.poll(() => notifications.danger.mock.calls).toEqual([['Failed']]);
    expect(onSaved).not.toHaveBeenCalled();
  });
});
