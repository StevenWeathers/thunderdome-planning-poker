import { describe, it, expect, vi } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import PokerLanding from '../poker/PokerLanding.svelte';

vi.mock('../../config', async importOriginal => {
  const config = await importOriginal<typeof import('../../config')>();

  return { ...config, AppConfig: { ...config.AppConfig, SubscriptionsEnabled: true } };
});

describe('Poker Landing page', () => {
  it('highlights asynchronous voting', async () => {
    render(PokerLanding);

    await expect.element(page.getByRole('heading', { name: 'Or Vote on Your Own Schedule' })).toBeInTheDocument();
  });

  it('highlights Affinity Estimation', async () => {
    render(PokerLanding);

    await expect.element(page.getByRole('heading', { name: 'Or Size a Whole Backlog at Once' })).toBeInTheDocument();
  });

  it('sets its own title', async () => {
    render(PokerLanding);

    await expect.poll(() => document.title).toBe('Planning Poker | Thunderdome');
  });

  it('says which plans include custom scales', async () => {
    render(PokerLanding);

    await expect.element(page.getByText(/complexity levels \(Team and Organization plans\)/)).toBeInTheDocument();
  });

  it('links to the Planning Poker guide', async () => {
    render(PokerLanding);

    await expect
      .element(page.getByRole('link', { name: 'New to Planning Poker? Read the guide' }))
      .toHaveAttribute('href', '/guides/planning-poker');
  });
});

describe('Poker Landing page refinement guide', () => {
  it('links to the Backlog Refinement guide', async () => {
    render(PokerLanding);

    await expect
      .element(page.getByRole('link', { name: 'New to backlog refinement? Read the guide' }))
      .toHaveAttribute('href', '/guides/backlog-refinement');
  });
});
