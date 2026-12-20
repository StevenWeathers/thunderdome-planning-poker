import { describe, expect, it } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import GlobalFooter from './GlobalFooter.svelte';

describe('GlobalFooter', () => {
  it('attributes the Planning Poker trademark', async () => {
    render(GlobalFooter);

    await expect
      .element(page.getByText('Planning Poker® is a registered trademark of Mountain Goat Software, LLC.'))
      .toBeInTheDocument();
  });
});
