import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import ShapeUpGuide from './ShapeUpGuide.svelte';
import { AppConfig } from '../../config';

const outline = [
  'What it is',
  'When to use it, and who to invite',
  'The process, step by step',
  'A worked example: one bet',
  'Why teams do it',
  'Best practices',
  'Common pitfalls',
  'Running it in Thunderdome',
];

describe('Shape Up guide', () => {
  beforeEach(() => {
    AppConfig.FeatureProject = true;
  });

  afterEach(() => {
    delete AppConfig.FeatureProject;
  });

  it('sets its own title', async () => {
    render(ShapeUpGuide);

    await expect.poll(() => document.title).toBe('Shape Up Guide | Thunderdome');
  });

  it('follows the shared outline, as English read left to right', async () => {
    const { container } = render(ShapeUpGuide);

    const article = page.getByRole('article');
    await expect.element(article).toHaveAttribute('lang', 'en');
    await expect.element(article).toHaveAttribute('dir', 'ltr');
    expect([...container.querySelectorAll('h2[id]:not(#related-guides)')].map(h => h.textContent?.trim())).toEqual(
      outline,
    );
  });

  it('shows the worked example on the real screen', async () => {
    const { container } = render(ShapeUpGuide);

    await expect.element(page.getByRole('figure')).toBeInTheDocument();
    expect(container.querySelector('figure img')!.getAttribute('src')).toMatch(/shape_up_guide_\d+_light\.png$/);
  });

  it('closes with a call to action into the feature', async () => {
    render(ShapeUpGuide);

    await expect
      .element(page.getByRole('link', { name: 'Start a Shape Up project' }))
      .toHaveAttribute('href', '/projects');
  });

  it('links to Basecamp’s book', async () => {
    render(ShapeUpGuide);

    await expect
      .element(page.getByRole('link', { name: 'Basecamp’s free book, Shape Up' }))
      .toHaveAttribute('href', 'https://basecamp.com/shapeup');
  });

  it('stays readable with Projects turned off, without the call to action or how to run it here', async () => {
    AppConfig.FeatureProject = false;
    render(ShapeUpGuide);

    await expect.element(page.getByRole('heading', { name: 'Common pitfalls' })).toBeInTheDocument();
    expect(page.getByRole('heading', { name: 'Running it in Thunderdome' }).query()).toBeNull();
    expect(page.getByRole('link', { name: 'Start a Shape Up project' }).query()).toBeNull();
  });
});
