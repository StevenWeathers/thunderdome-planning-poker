import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import ObjectivesGuide from './ObjectivesGuide.svelte';
import { AppConfig } from '../../config';

describe('Objectives and Key Results guide', () => {
  beforeEach(() => {
    AppConfig.SubscriptionsEnabled = true;
  });

  afterEach(() => {
    delete AppConfig.SubscriptionsEnabled;
  });

  it('sets its own title', async () => {
    render(ObjectivesGuide);

    await expect.poll(() => document.title).toBe('Objectives and Key Results Guide | Thunderdome');
  });

  it('follows the shared outline, with a worked example on a real screen', async () => {
    const { container } = render(ObjectivesGuide);

    await expect.element(page.getByRole('article')).toHaveAttribute('lang', 'en');
    expect([...container.querySelectorAll('h2[id]:not(#related-guides)')].map(h => h.textContent?.trim())).toEqual([
      'What it is',
      'When to use it, and who to invite',
      'The process, step by step',
      'A worked example: faster checkout',
      'Why teams do it',
      'Best practices',
      'Common pitfalls',
      'Running it in Thunderdome',
    ]);
    expect(container.querySelector('figure img')!.getAttribute('src')).toMatch(/team_objective_detail_\d+_light\.png$/);
  });

  it('closes with a call to action', async () => {
    render(ObjectivesGuide);

    await expect.element(page.getByRole('link', { name: 'Go to your teams' })).toHaveAttribute('href', '/teams');
  });

  it('marks what needs a paid plan only where there are subscriptions', async () => {
    const subscribed = render(ObjectivesGuide);

    await expect.element(page.getByText(/\(Team and Organization plans\)/).first()).toBeInTheDocument();
    subscribed.unmount();

    AppConfig.SubscriptionsEnabled = false;
    render(ObjectivesGuide);

    await expect.element(page.getByRole('article')).toBeInTheDocument();
    expect(page.getByText(/\(Team and Organization plans\)/).query()).toBeNull();
  });
});
