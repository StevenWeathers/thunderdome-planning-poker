import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import ReviewsGuide from './ReviewsGuide.svelte';
import { AppConfig } from '../../config';

describe('Performance Reviews and Growth guide', () => {
  beforeEach(() => {
    AppConfig.OrganizationsEnabled = true;
    AppConfig.SubscriptionsEnabled = true;
  });

  afterEach(() => {
    delete AppConfig.OrganizationsEnabled;
    delete AppConfig.SubscriptionsEnabled;
  });

  it('sets its own title', async () => {
    render(ReviewsGuide);

    await expect.poll(() => document.title).toBe('Performance Reviews and Growth Guide | Thunderdome');
  });

  it('follows the shared outline, with a worked example on a real screen', async () => {
    const { container } = render(ReviewsGuide);

    await expect.element(page.getByRole('article')).toHaveAttribute('lang', 'en');
    expect([...container.querySelectorAll('h2[id]:not(#related-guides)')].map(h => h.textContent?.trim())).toEqual([
      'What it is',
      'When to use it, and who to invite',
      'The process, step by step',
      'A worked example: a quarter’s review',
      'Why teams do it',
      'Best practices',
      'Common pitfalls',
      'Running it in Thunderdome',
    ]);
    expect(container.querySelector('figure img')!.getAttribute('src')).toMatch(/org_growth_\d+_light\.png$/);
  });

  it('closes with a call to action', async () => {
    render(ReviewsGuide);

    await expect.element(page.getByRole('link', { name: 'Go to your teams' })).toHaveAttribute('href', '/teams');
  });

  it('marks what needs a paid plan only where there are subscriptions', async () => {
    const subscribed = render(ReviewsGuide);

    await expect.element(page.getByText(/\(Team and Organization plans\)/).first()).toBeInTheDocument();
    subscribed.unmount();

    AppConfig.SubscriptionsEnabled = false;
    render(ReviewsGuide);

    await expect.element(page.getByRole('article')).toBeInTheDocument();
    expect(page.getByText(/\(Team and Organization plans\)/).query()).toBeNull();
  });

  it('stays readable with its feature off, without the call to action or how to run it here', async () => {
    AppConfig.OrganizationsEnabled = false;
    render(ReviewsGuide);

    await expect.element(page.getByRole('heading', { name: 'Common pitfalls' })).toBeInTheDocument();
    expect(page.getByRole('heading', { name: 'Running it in Thunderdome' }).query()).toBeNull();
    expect(page.getByRole('link', { name: 'Go to your teams' }).query()).toBeNull();
  });
});
