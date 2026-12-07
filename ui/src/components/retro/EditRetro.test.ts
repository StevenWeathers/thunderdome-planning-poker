import { describe, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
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

  it('saves whether feedback is anonymous', async () => {
    const handleRetroEdit = vi.fn();
    render(EditRetro, { handleRetroEdit, retroName: 'Retro', anonymousItems: false });

    await userEvent.click(page.getByLabelText('Anonymous feedback'));
    await page.getByRole('button', { name: 'Save' }).click();

    expect(handleRetroEdit).toHaveBeenCalledWith(expect.objectContaining({ anonymousItems: true }));
  });

  it('shows a retro that is anonymous as such', async () => {
    render(EditRetro, { handleRetroEdit: vi.fn(), retroName: 'Retro', anonymousItems: true });

    await expect.element(page.getByLabelText('Anonymous feedback')).toBeChecked();
  });

  it('saves the per phase time limits and cumulative voting', async () => {
    const handleRetroEdit = vi.fn();
    render(EditRetro, {
      handleRetroEdit,
      retroName: 'Retro',
      phaseTimeLimits: { brainstorm: 5, group: 6, vote: 7, discuss: 0, action: 8 },
      allowCumulativeVoting: true,
    });

    await page.getByRole('button', { name: 'Save' }).click();

    expect(handleRetroEdit).toHaveBeenCalledWith(
      expect.objectContaining({
        phaseTimeLimits: { brainstorm: 5, group: 6, vote: 7, discuss: 0, action: 8 },
        allowCumulativeVoting: true,
      }),
    );
  });

  it('saves whether the retro has a discussion', async () => {
    const handleRetroEdit = vi.fn();
    render(EditRetro, { handleRetroEdit, retroName: 'Retro', discussionPhase: true });

    await userEvent.click(page.getByLabelText('Discussion phase'));
    await page.getByRole('button', { name: 'Save' }).click();

    expect(handleRetroEdit).toHaveBeenCalledWith(expect.objectContaining({ discussionPhase: false }));
  });

  it('keeps the discussion on while the retro is discussing', async () => {
    render(EditRetro, { handleRetroEdit: vi.fn(), retroName: 'Retro', discussionPhase: true, phase: 'discuss' });

    await expect.element(page.getByLabelText('Discussion phase')).toBeDisabled();
  });
});
