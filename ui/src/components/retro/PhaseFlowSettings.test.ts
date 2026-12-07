import { describe, expect, it } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import PhaseFlowSettings from './PhaseFlowSettings.svelte';

describe('PhaseFlowSettings component', () => {
  it('shows a time limit for each phase after brainstorm', async () => {
    render(PhaseFlowSettings, {
      phaseTimeLimits: { brainstorm: 0, group: 4, vote: 3, discuss: 5, action: 10 },
    });

    await expect.element(page.getByLabelText('Group Phase time limit in minutes')).toHaveValue(4);
    await expect.element(page.getByLabelText('Vote Phase time limit in minutes')).toHaveValue(3);
    await expect.element(page.getByLabelText('Discuss Phase time limit per group in minutes')).toHaveValue(5);
    await expect.element(page.getByLabelText('Action Phase time limit in minutes')).toHaveValue(10);
  });

  it('leaves out the discussion limit for a retro without one', async () => {
    render(PhaseFlowSettings, { discussion: false });

    expect(page.getByLabelText('Discuss Phase time limit per group in minutes').query()).toBeNull();
    await expect.element(page.getByLabelText('Vote Phase time limit in minutes')).toBeVisible();
  });

  it('defaults to untimed phases', async () => {
    render(PhaseFlowSettings);

    await expect.element(page.getByLabelText('Group Phase time limit in minutes')).toHaveValue(0);
  });

  it('limits minutes to a phase length', async () => {
    render(PhaseFlowSettings);

    const input = page.getByLabelText('Vote Phase time limit in minutes');
    await expect.element(input).toHaveAttribute('min', '0');
    await expect.element(input).toHaveAttribute('max', '59');
  });
});
