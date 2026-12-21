import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import PlanningPokerGuide from './PlanningPokerGuide.svelte';
import { AppConfig } from '../../config';

const outline = [
  'What it is',
  'When to use it, and who to invite',
  'The process, step by step',
  'A worked example: one story, two rounds',
  'Why teams do it',
  'Best practices',
  'Common pitfalls',
  'Running it in Thunderdome',
];

describe('Planning Poker guide', () => {
  beforeEach(() => {
    AppConfig.FeaturePoker = true;
    AppConfig.SubscriptionsEnabled = true;
  });

  afterEach(() => {
    delete AppConfig.FeaturePoker;
    delete AppConfig.SubscriptionsEnabled;
  });

  it('sets its own title', async () => {
    render(PlanningPokerGuide);

    await expect.poll(() => document.title).toBe('Planning Poker Guide | Thunderdome');
  });

  it('follows the shared outline, as English read left to right', async () => {
    const { container } = render(PlanningPokerGuide);

    const article = page.getByRole('article');
    await expect.element(article).toHaveAttribute('lang', 'en');
    await expect.element(article).toHaveAttribute('dir', 'ltr');
    expect([...container.querySelectorAll('h2[id]:not(#related-guides)')].map(h => h.textContent?.trim())).toEqual(
      outline,
    );
  });

  it('shows the votes of the worked example as revealed in a game', async () => {
    const { container } = render(PlanningPokerGuide);

    await expect.element(page.getByRole('figure', { name: /revealed votes/i })).toBeInTheDocument();
    expect(container.querySelector('figure img')!.getAttribute('src')).toMatch(/planning_poker_guide_\d+_light\.png$/);
  });

  it('lists the other guides as related', async () => {
    render(PlanningPokerGuide);

    await expect
      .element(page.getByRole('link', { name: 'Story Mapping', exact: true }))
      .toHaveAttribute('href', '/guides/story-mapping');
  });

  it('closes with a call to action into Planning Poker', async () => {
    render(PlanningPokerGuide);

    await expect
      .element(page.getByRole('link', { name: 'Start a Planning Poker game' }))
      .toHaveAttribute('href', '/games');
  });

  it('marks what needs a paid plan only where there are subscriptions', async () => {
    render(PlanningPokerGuide);

    await expect.element(page.getByText(/\(paid plans\)/).first()).toBeInTheDocument();
  });

  it('leaves out paid notes on an instance without subscriptions', async () => {
    AppConfig.SubscriptionsEnabled = false;
    render(PlanningPokerGuide);

    await expect.element(page.getByRole('article')).toBeInTheDocument();
    expect(page.getByText(/\(paid plans\)/).query()).toBeNull();
  });

  it('stays readable with Planning Poker turned off, without the call to action or how to run it here', async () => {
    AppConfig.FeaturePoker = false;
    render(PlanningPokerGuide);

    await expect.element(page.getByRole('heading', { name: 'Common pitfalls' })).toBeInTheDocument();
    expect(page.getByRole('heading', { name: 'Running it in Thunderdome' }).query()).toBeNull();
    expect(page.getByRole('link', { name: 'Start a Planning Poker game' }).query()).toBeNull();
  });
});
