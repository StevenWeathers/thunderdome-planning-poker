import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { describe, expect, it } from 'vitest';
import TechDebtBadge from './TechDebtBadge.svelte';

describe('TechDebtBadge', () => {
  it('says the work is tech debt', async () => {
    render(TechDebtBadge, {});

    await expect.element(page.getByTestId('item-tech-debt-badge')).toHaveTextContent('Tech debt');
  });

  it('puts the ratings in its title', async () => {
    render(TechDebtBadge, { impact: 'high', effort: 'medium' });

    await expect
      .element(page.getByTestId('item-tech-debt-badge'))
      .toHaveAttribute('title', 'Impact: High, Effort: Medium');
  });
});
