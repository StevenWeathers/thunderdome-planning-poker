import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import ServiceOwnershipGuide from './ServiceOwnershipGuide.svelte';
import { AppConfig } from '../../config';

describe('Service Ownership guide', () => {
  beforeEach(() => {
    AppConfig.SubscriptionsEnabled = true;
  });

  afterEach(() => {
    delete AppConfig.SubscriptionsEnabled;
  });

  it('sets its own title', async () => {
    render(ServiceOwnershipGuide);

    await expect.poll(() => document.title).toBe('Service Ownership Guide | Thunderdome');
  });

  it('follows the shared outline, with a worked example on a real screen', async () => {
    const { container } = render(ServiceOwnershipGuide);

    await expect.element(page.getByRole('article')).toHaveAttribute('lang', 'en');
    expect([...container.querySelectorAll('h2[id]:not(#related-guides)')].map(h => h.textContent?.trim())).toEqual([
      'What it is',
      'When to use it, and who to invite',
      'The process, step by step',
      'A worked example: the service nobody owned',
      'Why teams do it',
      'Best practices',
      'Common pitfalls',
      'Running it in Thunderdome',
    ]);
    expect(container.querySelector('figure img')!.getAttribute('src')).toMatch(/team_services_\d+_light\.png$/);
  });

  it('closes with a call to action', async () => {
    render(ServiceOwnershipGuide);

    await expect.element(page.getByRole('link', { name: 'List your services' })).toHaveAttribute('href', '/teams');
  });

  it('marks what needs a paid plan only where there are subscriptions', async () => {
    const subscribed = render(ServiceOwnershipGuide);

    await expect.element(page.getByText(/\(Team and Organization plans\)/).first()).toBeInTheDocument();
    subscribed.unmount();

    AppConfig.SubscriptionsEnabled = false;
    render(ServiceOwnershipGuide);

    await expect.element(page.getByRole('article')).toBeInTheDocument();
    expect(page.getByText(/\(Team and Organization plans\)/).query()).toBeNull();
  });
});
