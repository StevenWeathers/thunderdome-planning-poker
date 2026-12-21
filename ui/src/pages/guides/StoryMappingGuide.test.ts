import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import StoryMappingGuide from './StoryMappingGuide.svelte';
import { AppConfig } from '../../config';

const outline = [
  'What it is',
  'When to use it, and who to invite',
  'The process, step by step',
  'A worked example: online store checkout',
  'Why teams do it',
  'Best practices',
  'Common pitfalls',
  'Running it in Thunderdome',
];

describe('Story Mapping guide', () => {
  beforeEach(() => {
    AppConfig.FeatureStoryboard = true;
    AppConfig.SubscriptionsEnabled = true;
  });

  afterEach(() => {
    delete AppConfig.FeatureStoryboard;
    delete AppConfig.SubscriptionsEnabled;
  });

  it('sets its own title', async () => {
    render(StoryMappingGuide);

    await expect.poll(() => document.title).toBe('Story Mapping Guide | Thunderdome');
  });

  it('follows the shared outline, with a table of contents linking to each section', async () => {
    const { container } = render(StoryMappingGuide);

    await expect.element(page.getByRole('navigation', { name: 'On this page' })).toBeInTheDocument();
    const headings = [...container.querySelectorAll('h2[id]:not(#related-guides)')];
    expect(headings.map(h => h.textContent?.trim())).toEqual(outline);

    const links = [...container.querySelectorAll('nav a')];
    expect(links.map(a => a.getAttribute('href'))).toEqual(headings.map(h => `#${h.id}`));
  });

  it('reads as English, left to right, whatever language the app is in', async () => {
    render(StoryMappingGuide);

    const article = page.getByRole('article');
    await expect.element(article).toHaveAttribute('lang', 'en');
    await expect.element(article).toHaveAttribute('dir', 'ltr');
  });

  it('shows the worked example on a storyboard, with the map also written out as a table', async () => {
    const { container } = render(StoryMappingGuide);

    await expect.element(page.getByRole('figure', { name: /story map of an online store/i })).toBeInTheDocument();
    const figure = container.querySelector('figure')!;
    expect(figure.querySelector('img')!.getAttribute('src')).toMatch(/story_mapping_guide_\d+_light\.png$/);
    expect(figure.querySelector('img')!.getAttribute('alt')).toContain('storyboard');
    expect(figure.querySelector('details table')!.textContent).toContain('Pay with a digital wallet');
  });

  it('lists the other guides as related', async () => {
    render(StoryMappingGuide);

    await expect
      .element(page.getByRole('link', { name: 'Planning Poker', exact: true }))
      .toHaveAttribute('href', '/guides/planning-poker');
  });

  it('closes with a call to action into Story Mapping', async () => {
    render(StoryMappingGuide);

    await expect.element(page.getByRole('link', { name: 'Start a story map' })).toHaveAttribute('href', '/storyboards');
  });

  it('marks what needs a paid plan only where there are subscriptions', async () => {
    render(StoryMappingGuide);
    await expect.element(page.getByText(/\(paid plans\)/).first()).toBeInTheDocument();
  });

  it('leaves out paid notes on an instance without subscriptions', async () => {
    AppConfig.SubscriptionsEnabled = false;
    render(StoryMappingGuide);

    await expect.element(page.getByRole('article')).toBeInTheDocument();
    expect(page.getByText(/\(paid plans\)/).query()).toBeNull();
  });

  it('stays readable with Story Mapping turned off, without the call to action or how to run it here', async () => {
    AppConfig.FeatureStoryboard = false;
    const { container } = render(StoryMappingGuide);

    await expect.element(page.getByRole('heading', { name: 'Common pitfalls' })).toBeInTheDocument();
    expect(page.getByRole('heading', { name: 'Running it in Thunderdome' }).query()).toBeNull();
    expect(page.getByRole('link', { name: 'Start a story map' }).query()).toBeNull();
    expect(container.querySelector('a[href="#in-thunderdome"]')).toBeNull();
  });
});
