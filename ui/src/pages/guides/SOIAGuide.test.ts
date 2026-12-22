import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import SOIAGuide from './SOIAGuide.svelte';
import { AppConfig } from '../../config';

describe('SOIA Feedback guide', () => {
  beforeEach(() => {
    AppConfig.SubscriptionsEnabled = true;
  });

  afterEach(() => {
    delete AppConfig.SubscriptionsEnabled;
  });

  it('sets its own title', async () => {
    render(SOIAGuide);

    await expect.poll(() => document.title).toBe('SOIA Feedback Guide | Thunderdome');
  });

  it('follows the shared outline, with a worked example on a real screen', async () => {
    const { container } = render(SOIAGuide);

    await expect.element(page.getByRole('article')).toHaveAttribute('lang', 'en');
    expect([...container.querySelectorAll('h2[id]:not(#related-guides)')].map(h => h.textContent?.trim())).toEqual([
      'What it is',
      'When to use it, and who to invite',
      'The process, step by step',
      'A worked example: the demo that ran over',
      'Why teams do it',
      'Best practices',
      'Common pitfalls',
      'Running it in Thunderdome',
    ]);
    expect(container.querySelector('figure img')!.getAttribute('src')).toMatch(/soia_guide_\d+_light\.png$/);
  });

  it('closes with a call to action', async () => {
    render(SOIAGuide);

    await expect.element(page.getByRole('link', { name: 'Go to your teams' })).toHaveAttribute('href', '/teams');
  });

  it('marks what needs a paid plan only where there are subscriptions', async () => {
    const subscribed = render(SOIAGuide);

    await expect.element(page.getByText(/\(Team and Organization plans\)/).first()).toBeInTheDocument();
    subscribed.unmount();

    AppConfig.SubscriptionsEnabled = false;
    render(SOIAGuide);

    await expect.element(page.getByRole('article')).toBeInTheDocument();
    expect(page.getByText(/\(Team and Organization plans\)/).query()).toBeNull();
  });
});
