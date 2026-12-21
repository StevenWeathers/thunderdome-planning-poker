import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import RetrospectivesGuide from './RetrospectivesGuide.svelte';
import { AppConfig } from '../../config';

const outline = [
  'What it is',
  'When to use it, and who to invite',
  'The process, step by step',
  'A worked example: from one theme to one action',
  'Why teams do it',
  'Best practices',
  'Common pitfalls',
  'Running it in Thunderdome',
];

describe('Retrospectives guide', () => {
  beforeEach(() => {
    AppConfig.FeatureRetro = true;
    AppConfig.SubscriptionsEnabled = true;
  });

  afterEach(() => {
    delete AppConfig.FeatureRetro;
    delete AppConfig.SubscriptionsEnabled;
  });

  it('sets its own title', async () => {
    render(RetrospectivesGuide);

    await expect.poll(() => document.title).toBe('Retrospectives Guide | Thunderdome');
  });

  it('follows the shared outline, as English read left to right', async () => {
    const { container } = render(RetrospectivesGuide);

    const article = page.getByRole('article');
    await expect.element(article).toHaveAttribute('lang', 'en');
    await expect.element(article).toHaveAttribute('dir', 'ltr');
    expect([...container.querySelectorAll('h2[id]:not(#related-guides)')].map(h => h.textContent?.trim())).toEqual(
      outline,
    );
  });

  it('covers the stages, formats, safety, facilitation and follow up', async () => {
    render(RetrospectivesGuide);

    for (const name of ['Common formats', 'Psychological safety and anonymity', 'Facilitation and timeboxes']) {
      await expect.element(page.getByRole('heading', { name })).toBeInTheDocument();
    }
    for (const stage of ['Set the stage', 'Gather', 'Group', 'Vote', 'Decide actions', 'Close']) {
      await expect.element(page.getByText(stage, { exact: true })).toBeInTheDocument();
    }
  });

  it('shows the action items of the worked example as in a retro', async () => {
    const { container } = render(RetrospectivesGuide);

    await expect.element(page.getByRole('figure', { name: /action item/i })).toBeInTheDocument();
    expect(container.querySelector('figure img')!.getAttribute('src')).toMatch(/retrospective_guide_\d+_light\.png$/);
  });

  it('lists the other guides as related', async () => {
    render(RetrospectivesGuide);

    await expect
      .element(page.getByRole('link', { name: 'Planning Poker', exact: true }))
      .toHaveAttribute('href', '/guides/planning-poker');
  });

  it('relates only the guides of its own category', async () => {
    render(RetrospectivesGuide);

    await expect.element(page.getByRole('heading', { name: 'Related guides' })).toBeInTheDocument();
    const related = document.querySelector('section[aria-labelledby="related-guides"]')!;
    expect(related.querySelector('a[href="/guides/scrum"]')).toBeNull();
  });

  it('closes with a call to action into Retrospectives', async () => {
    render(RetrospectivesGuide);

    await expect.element(page.getByRole('link', { name: 'Start a retro' })).toHaveAttribute('href', '/retros');
  });

  it('marks what needs a paid plan only where there are subscriptions', async () => {
    render(RetrospectivesGuide);

    await expect.element(page.getByText(/\(paid plans\)/).first()).toBeInTheDocument();
    await expect.element(page.getByText(/\(Team and Organization plans\)/).first()).toBeInTheDocument();
  });

  it('leaves out paid notes on an instance without subscriptions', async () => {
    AppConfig.SubscriptionsEnabled = false;
    render(RetrospectivesGuide);

    await expect.element(page.getByRole('article')).toBeInTheDocument();
    expect(page.getByText(/\(paid plans\)/).query()).toBeNull();
    expect(page.getByText(/\(Team and Organization plans\)/).query()).toBeNull();
  });

  it('stays readable with Retrospectives turned off, without the call to action or how to run it here', async () => {
    AppConfig.FeatureRetro = false;
    render(RetrospectivesGuide);

    await expect.element(page.getByRole('heading', { name: 'Common pitfalls' })).toBeInTheDocument();
    expect(page.getByRole('heading', { name: 'Running it in Thunderdome' }).query()).toBeNull();
    expect(page.getByRole('link', { name: 'Start a retro' }).query()).toBeNull();
  });
});
