import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import DailyStandupGuide from './DailyStandupGuide.svelte';
import { AppConfig } from '../../config';

const outline = [
  'What it is',
  'When to use it, and who to invite',
  'The process, step by step',
  'A worked example: a blocker that is two days old',
  'Why teams do it',
  'Best practices',
  'Common pitfalls',
  'Running it in Thunderdome',
];

describe('Daily Standup guide', () => {
  beforeEach(() => {
    AppConfig.FeatureProject = true;
    AppConfig.SubscriptionsEnabled = true;
  });

  afterEach(() => {
    delete AppConfig.FeatureProject;
    delete AppConfig.SubscriptionsEnabled;
  });

  it('sets its own title', async () => {
    render(DailyStandupGuide);

    await expect.poll(() => document.title).toBe('Daily Standup Guide | Thunderdome');
  });

  it('follows the shared outline, as English read left to right', async () => {
    const { container } = render(DailyStandupGuide);

    const article = page.getByRole('article');
    await expect.element(article).toHaveAttribute('lang', 'en');
    await expect.element(article).toHaveAttribute('dir', 'ltr');
    expect([...container.querySelectorAll('h2[id]:not(#related-guides)')].map(h => h.textContent?.trim())).toEqual(
      outline,
    );
  });

  it('shows the worked example on the real screen', async () => {
    const { container } = render(DailyStandupGuide);

    await expect.element(page.getByRole('figure')).toBeInTheDocument();
    expect(container.querySelector('figure img')!.getAttribute('src')).toMatch(/daily_standup_guide_\d+_light\.png$/);
  });

  it('closes with a call to action into the feature', async () => {
    render(DailyStandupGuide);

    await expect
      .element(page.getByRole('link', { name: 'See the daily standup in Thunderdome' }))
      .toHaveAttribute('href', '/daily-standup');
  });

  it('marks what needs a paid plan only where there are subscriptions', async () => {
    render(DailyStandupGuide);

    await expect.element(page.getByText(/\(Team and Organization plans\)/).first()).toBeInTheDocument();
  });

  it('leaves out paid notes on an instance without subscriptions', async () => {
    AppConfig.SubscriptionsEnabled = false;
    render(DailyStandupGuide);

    await expect.element(page.getByRole('article')).toBeInTheDocument();
    expect(page.getByText(/\(Team and Organization plans\)/).query()).toBeNull();
  });
});
