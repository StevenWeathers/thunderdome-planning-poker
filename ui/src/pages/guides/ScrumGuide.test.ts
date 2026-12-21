import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import ScrumGuide from './ScrumGuide.svelte';
import { AppConfig } from '../../config';

const outline = [
  'What it is',
  'When to use it, and who to invite',
  'The process, step by step',
  'A worked example: a two week sprint',
  'Why teams do it',
  'Best practices',
  'Common pitfalls',
  'Running it in Thunderdome',
];

describe('Scrum guide', () => {
  beforeEach(() => {
    AppConfig.FeatureProject = true;
    AppConfig.SubscriptionsEnabled = true;
  });

  afterEach(() => {
    delete AppConfig.FeatureProject;
    delete AppConfig.SubscriptionsEnabled;
  });

  it('sets its own title', async () => {
    render(ScrumGuide);

    await expect.poll(() => document.title).toBe('Scrum Guide | Thunderdome');
  });

  it('follows the shared outline, as English read left to right', async () => {
    const { container } = render(ScrumGuide);

    const article = page.getByRole('article');
    await expect.element(article).toHaveAttribute('lang', 'en');
    await expect.element(article).toHaveAttribute('dir', 'ltr');
    expect([...container.querySelectorAll('h2[id]:not(#related-guides)')].map(h => h.textContent?.trim())).toEqual(
      outline,
    );
  });

  it('shows the worked example on the real screen', async () => {
    const { container } = render(ScrumGuide);

    await expect.element(page.getByRole('figure')).toBeInTheDocument();
    expect(container.querySelector('figure img')!.getAttribute('src')).toMatch(/scrum_guide_\d+_light\.png$/);
  });

  it('closes with a call to action into the feature', async () => {
    render(ScrumGuide);

    await expect
      .element(page.getByRole('link', { name: 'Start a Scrum project' }))
      .toHaveAttribute('href', '/projects');
  });

  it('marks what needs a paid plan only where there are subscriptions', async () => {
    render(ScrumGuide);

    await expect.element(page.getByText(/\(Team and Organization plans\)/).first()).toBeInTheDocument();
  });

  it('leaves out paid notes on an instance without subscriptions', async () => {
    AppConfig.SubscriptionsEnabled = false;
    render(ScrumGuide);

    await expect.element(page.getByRole('article')).toBeInTheDocument();
    expect(page.getByText(/\(Team and Organization plans\)/).query()).toBeNull();
  });

  it('stays readable with Projects turned off, without the call to action or how to run it here', async () => {
    AppConfig.FeatureProject = false;
    render(ScrumGuide);

    await expect.element(page.getByRole('heading', { name: 'Common pitfalls' })).toBeInTheDocument();
    expect(page.getByRole('heading', { name: 'Running it in Thunderdome' }).query()).toBeNull();
    expect(page.getByRole('link', { name: 'Start a Scrum project' }).query()).toBeNull();
  });

  it('credits the Scrum Guide, and links to the guides of its events', async () => {
    render(ScrumGuide);

    await expect
      .element(page.getByRole('link', { name: 'The Scrum Guide' }))
      .toHaveAttribute('href', 'https://scrumguides.org');
    for (const slug of ['sprint-planning', 'daily-standup', 'sprint-review', 'retrospectives', 'backlog-refinement']) {
      expect(
        document.querySelector(`section:not([aria-labelledby="related-guides"]) a[href="/guides/${slug}"]`),
      ).not.toBeNull();
    }
  });
});
