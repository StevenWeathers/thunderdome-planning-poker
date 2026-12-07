import { describe, expect, it, vi } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import EditRetro from './EditRetro.svelte';

describe('EditRetro component', () => {
  it('saves generated join and facilitator codes', async () => {
    const handleRetroEdit = vi.fn();
    const { container } = render(EditRetro, { handleRetroEdit, retroName: 'Retro' });
    const input = (name: string) => container.querySelector(`input[id="${name}"]`) as HTMLInputElement;
    const generateButtons = page.getByRole('button', { name: 'Generate Code' });

    await generateButtons.nth(0).click();
    await generateButtons.nth(1).click();
    const joinCode = input('joinCode').value;
    const facilitatorCode = input('facilitatorCode').value;
    expect(joinCode).toMatch(/^[A-Z2-9]{8}$/);
    expect(facilitatorCode).toMatch(/^[A-Z2-9]{8}$/);

    await page.getByRole('button', { name: 'Save' }).click();

    expect(handleRetroEdit).toHaveBeenCalledWith(expect.objectContaining({ joinCode, facilitatorCode }));
  });

  it('saves the per phase time limits and cumulative voting', async () => {
    const handleRetroEdit = vi.fn();
    render(EditRetro, {
      handleRetroEdit,
      retroName: 'Retro',
      phaseTimeLimits: { brainstorm: 5, group: 6, vote: 7, action: 8 },
      allowCumulativeVoting: true,
    });

    await page.getByRole('button', { name: 'Save' }).click();

    expect(handleRetroEdit).toHaveBeenCalledWith(
      expect.objectContaining({
        phaseTimeLimits: { brainstorm: 5, group: 6, vote: 7, action: 8 },
        allowCumulativeVoting: true,
      }),
    );
  });
});
