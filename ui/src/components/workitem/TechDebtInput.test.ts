import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { describe, expect, it } from 'vitest';
import TechDebtInput from './TechDebtInput.svelte';

describe('TechDebtInput', () => {
  it('asks for ratings only once the work is flagged as tech debt', async () => {
    render(TechDebtInput, {});

    expect(page.getByTestId('tech-debt-impact').query()).toBeNull();

    await userEvent.click(page.getByTestId('tech-debt-checkbox'));

    await expect.element(page.getByTestId('tech-debt-impact')).toBeVisible();
    await expect.element(page.getByTestId('tech-debt-effort')).toBeVisible();
  });

  it('shows the ratings the item has', async () => {
    render(TechDebtInput, { techDebt: true, impact: 'high', effort: 'low' });

    await expect.element(page.getByTestId('tech-debt-impact')).toHaveValue('high');
    await expect.element(page.getByTestId('tech-debt-effort')).toHaveValue('low');
  });
});
