import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import SprintReviewGuide from './SprintReviewGuide.svelte';
import { AppConfig } from '../../config';

const outline = [
  'What it is',
  'When to use it, and who to invite',
  'The process, step by step',
  'A worked example: feedback that changes the backlog',
  'Why teams do it',
  'Best practices',
  'Common pitfalls',
  'Running it in Thunderdome',
];

describe('Sprint Review guide', () => {
  beforeEach(() => {
    AppConfig.FeatureSprintReview = true;
    AppConfig.FeatureProject = true;
    AppConfig.FeatureWiki = true;
    AppConfig.SubscriptionsEnabled = true;
  });

  afterEach(() => {
    delete AppConfig.FeatureSprintReview;
    delete AppConfig.FeatureProject;
    delete AppConfig.FeatureWiki;
    delete AppConfig.SubscriptionsEnabled;
  });

  it('sets its own title', async () => {
    render(SprintReviewGuide);

    await expect.poll(() => document.title).toBe('Sprint Review Guide | Thunderdome');
  });

  it('follows the shared outline, as English read left to right', async () => {
    const { container } = render(SprintReviewGuide);

    const article = page.getByRole('article');
    await expect.element(article).toHaveAttribute('lang', 'en');
    await expect.element(article).toHaveAttribute('dir', 'ltr');
    expect([...container.querySelectorAll('h2[id]:not(#related-guides)')].map(h => h.textContent?.trim())).toEqual(
      outline,
    );
  });

  it('runs the worked example through a review on the real screens', async () => {
    const { container } = render(SprintReviewGuide);

    await expect.element(page.getByRole('figure').first()).toBeInTheDocument();
    const shots = [...container.querySelectorAll('figure')].map(figure =>
      figure.querySelector('img')!.getAttribute('src'),
    );
    expect(shots).toEqual([
      expect.stringMatching(/sprint_review_guide_\d+_light\.png$/),
      expect.stringMatching(/sprint_review_guide_follow_ups_\d+_light\.png$/),
      expect.stringMatching(/sprint_review_guide_summary_\d+_light\.png$/),
    ]);
  });

  it('closes with a call to action into Sprint Reviews', async () => {
    render(SprintReviewGuide);

    await expect
      .element(page.getByRole('link', { name: 'Run a Sprint Review' }))
      .toHaveAttribute('href', '/sprint-reviews');
  });

  it('marks what needs a paid plan only where there are subscriptions', async () => {
    render(SprintReviewGuide);

    await expect.element(page.getByRole('heading', { name: 'What needs a paid plan' })).toBeInTheDocument();
  });

  it('leaves out paid notes on an instance without subscriptions', async () => {
    AppConfig.SubscriptionsEnabled = false;
    render(SprintReviewGuide);

    await expect.element(page.getByRole('article')).toBeInTheDocument();
    expect(page.getByRole('article').element().textContent).not.toMatch(/paid plan|subscription|Organization plans/i);
  });

  it('says how to run a review without Projects, leaving out what needs them', async () => {
    AppConfig.FeatureProject = false;
    render(SprintReviewGuide);

    await expect.element(page.getByRole('heading', { name: 'Running it in Thunderdome' })).toBeInTheDocument();
    await expect.element(page.getByRole('link', { name: 'Run a Sprint Review' })).toBeInTheDocument();
    expect(page.getByRole('article').element().textContent).not.toMatch(/work item|burndown|in a project/i);
  });

  it('leaves out publishing to the team wiki where there is none', async () => {
    AppConfig.FeatureWiki = false;
    render(SprintReviewGuide);

    await expect.element(page.getByRole('article')).toBeInTheDocument();
    expect(page.getByRole('article').element().textContent).not.toMatch(/team's wiki/);
  });

  it('stays readable with Sprint Reviews turned off, without the call to action or how to run it here', async () => {
    AppConfig.FeatureSprintReview = false;
    render(SprintReviewGuide);

    await expect.element(page.getByRole('heading', { name: 'Common pitfalls' })).toBeInTheDocument();
    expect(page.getByRole('heading', { name: 'Running it in Thunderdome' }).query()).toBeNull();
    expect(page.getByRole('link', { name: 'Run a Sprint Review' }).query()).toBeNull();
  });
});
