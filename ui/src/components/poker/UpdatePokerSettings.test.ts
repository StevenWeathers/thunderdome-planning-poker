import { describe, expect, it, vi } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import UpdatePokerSettings from './UpdatePokerSettings.svelte';

describe('UpdatePokerSettings component', () => {
  it('saves generated join and facilitator codes', async () => {
    const xfetch = vi.fn(() => Promise.resolve({ ok: false } as Response));
    const notifications = { success: vi.fn(), danger: vi.fn() } as any;
    const { container } = render(UpdatePokerSettings, { xfetch, notifications });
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

    expect(xfetch).toHaveBeenCalledWith('/api/poker-settings', {
      method: 'POST',
      body: expect.objectContaining({ joinCode, facilitatorCode }),
    });
  });
});

describe('UpdatePokerSettings for Affinity Estimation', () => {
  it('saves it as the default with its sorting style', async () => {
    const xfetch = vi.fn(() => Promise.resolve({ ok: false } as Response));
    render(UpdatePokerSettings, { xfetch, notifications: { success: vi.fn(), danger: vi.fn() } as any });

    await expect.element(page.getByLabelText('Sorting style')).not.toBeInTheDocument();
    await page.getByLabelText('Voting mode').selectOptions('affinity');
    await page.getByLabelText('Sorting style').selectOptions('turns');
    await page.getByRole('button', { name: 'Save Settings' }).click();

    expect(xfetch).toHaveBeenCalledWith('/api/poker-settings', {
      method: 'POST',
      body: expect.objectContaining({ votingMode: 'affinity', affinitySortStyle: 'turns' }),
    });
  });
});
