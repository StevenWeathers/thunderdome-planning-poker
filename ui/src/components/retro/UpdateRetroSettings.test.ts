import { describe, expect, it, vi } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import UpdateRetroSettings from './UpdateRetroSettings.svelte';

describe('UpdateRetroSettings component', () => {
  it('saves generated join and facilitator codes', async () => {
    const xfetch = vi.fn(() => Promise.resolve({ ok: false } as Response));
    const notifications = { success: vi.fn(), danger: vi.fn() } as any;
    const { container } = render(UpdateRetroSettings, { xfetch, notifications });
    const input = (id: string) => container.querySelector(`input[id="${id}"]`) as HTMLInputElement;
    const generateButtons = page.getByRole('button', { name: 'Generate Code' });

    await generateButtons.nth(0).click();
    await generateButtons.nth(1).click();
    const joinCode = input('joinCode').value;
    const facilitatorCode = input('leaderCode').value;
    expect(joinCode).toMatch(/^[A-Z2-9]{8}$/);
    expect(facilitatorCode).toMatch(/^[A-Z2-9]{8}$/);
    expect(xfetch).not.toHaveBeenCalled();

    await page.getByRole('button', { name: 'Save Settings' }).click();

    expect(xfetch).toHaveBeenCalledWith('/api/retro-settings', {
      method: 'POST',
      body: expect.objectContaining({ joinCode, facilitatorCode, anonymousItems: true }),
    });
  });

  it('saves feedback as not anonymous by default when asked', async () => {
    const xfetch = vi.fn(() => Promise.resolve({ ok: false } as Response));
    const notifications = { success: vi.fn(), danger: vi.fn() } as any;
    render(UpdateRetroSettings, { xfetch, notifications });

    await page.getByLabelText('Anonymous feedback').click();
    await page.getByRole('button', { name: 'Save Settings' }).click();

    expect(xfetch).toHaveBeenCalledWith('/api/retro-settings', {
      method: 'POST',
      body: expect.objectContaining({ anonymousItems: false }),
    });
  });

  it('saves retros as having a discussion by default and lets it be turned off', async () => {
    const xfetch = vi.fn(() => Promise.resolve({ ok: false } as Response));
    const notifications = { success: vi.fn(), danger: vi.fn() } as any;
    render(UpdateRetroSettings, { xfetch, notifications });

    await page.getByRole('button', { name: 'Save Settings' }).click();
    expect(xfetch).toHaveBeenLastCalledWith('/api/retro-settings', {
      method: 'POST',
      body: expect.objectContaining({ discussionPhase: true }),
    });

    await page.getByLabelText('Discussion phase').click();
    await page.getByRole('button', { name: 'Save Settings' }).click();
    expect(xfetch).toHaveBeenLastCalledWith('/api/retro-settings', {
      method: 'POST',
      body: expect.objectContaining({ discussionPhase: false }),
    });
  });
});
