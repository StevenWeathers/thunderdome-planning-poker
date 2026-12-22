import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import FeedbackLoopsGuide from './FeedbackLoopsGuide.svelte';
import { AppConfig } from '../../config';

describe('Customer Feedback Loops guide', () => {
  beforeEach(() => {
    AppConfig.FeatureProject = true;
    AppConfig.FeatureFeedbackPortal = true;
    AppConfig.SubscriptionsEnabled = true;
  });

  afterEach(() => {
    delete AppConfig.FeatureProject;
    delete AppConfig.FeatureFeedbackPortal;
    delete AppConfig.SubscriptionsEnabled;
  });

  it('sets its own title', async () => {
    render(FeedbackLoopsGuide);

    await expect.poll(() => document.title).toBe('Customer Feedback Loops Guide | Thunderdome');
  });

  it('follows the shared outline, with a worked example on a real screen', async () => {
    const { container } = render(FeedbackLoopsGuide);

    await expect.element(page.getByRole('article')).toHaveAttribute('lang', 'en');
    expect([...container.querySelectorAll('h2[id]:not(#related-guides)')].map(h => h.textContent?.trim())).toEqual([
      'What it is',
      'When to use it, and who to invite',
      'The process, step by step',
      'A worked example: the export everyone asked for',
      'Why teams do it',
      'Best practices',
      'Common pitfalls',
      'Running it in Thunderdome',
    ]);
    expect(container.querySelector('figure img')!.getAttribute('src')).toMatch(/feedback_loop_guide_\d+_light\.png$/);
  });

  it('closes with a call to action', async () => {
    render(FeedbackLoopsGuide);

    await expect.element(page.getByRole('link', { name: 'Open a portal' })).toHaveAttribute('href', '/projects');
  });

  it('marks what needs a paid plan only where there are subscriptions', async () => {
    const subscribed = render(FeedbackLoopsGuide);

    await expect.element(page.getByText(/\(Team and Organization plans\)/).first()).toBeInTheDocument();
    subscribed.unmount();

    AppConfig.SubscriptionsEnabled = false;
    render(FeedbackLoopsGuide);

    await expect.element(page.getByRole('article')).toBeInTheDocument();
    expect(page.getByText(/\(Team and Organization plans\)/).query()).toBeNull();
  });

  it('stays readable with its feature off, without the call to action or how to run it here', async () => {
    AppConfig.FeatureFeedbackPortal = false;
    render(FeedbackLoopsGuide);

    await expect.element(page.getByRole('heading', { name: 'Common pitfalls' })).toBeInTheDocument();
    expect(page.getByRole('heading', { name: 'Running it in Thunderdome' }).query()).toBeNull();
    expect(page.getByRole('link', { name: 'Open a portal' }).query()).toBeNull();
  });
});
