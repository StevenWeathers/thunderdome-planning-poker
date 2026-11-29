import { describe, it, expect } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import PokerLanding from '../poker/PokerLanding.svelte';

describe('Poker Landing page', () => {
  it('highlights asynchronous voting', async () => {
    render(PokerLanding);

    await expect.element(page.getByRole('heading', { name: 'Or Vote on Your Own Schedule' })).toBeInTheDocument();
  });
});
