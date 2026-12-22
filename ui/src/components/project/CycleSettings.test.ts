import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';

import CycleSettings from './CycleSettings.svelte';

const open = (xfetch: any) => {
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  const onSaved = vi.fn();
  render(CycleSettings, { xfetch, notifications, projectId: 'p1', cycleWeeks: 6, onSaved });

  return { notifications, onSaved };
};

describe('CycleSettings', () => {
  it('saves the cycle length', async () => {
    const xfetch = vi.fn(() => Promise.resolve(new Response(JSON.stringify({ data: { cycleWeeks: 4 } }))));
    const { notifications, onSaved } = open(xfetch);

    await page.getByLabelText('Cycle length in weeks').fill('4');
    await page.getByTestId('cycle-settings-save').click();

    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/cycle-settings', { method: 'PUT', body: { cycleWeeks: 4 } });
    await expect.poll(() => onSaved.mock.calls).toEqual([[4]]);
    expect(notifications.success).toHaveBeenCalled();
  });

  it('says when it could not be saved', async () => {
    const { notifications, onSaved } = open(vi.fn(() => Promise.reject([500, {}])));

    await page.getByTestId('cycle-settings-save').click();

    await expect.poll(() => notifications.danger.mock.calls.length).toBe(1);
    expect(onSaved).not.toHaveBeenCalled();
  });
});
