import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import PostmortemsGuide from './PostmortemsGuide.svelte';
import { AppConfig } from '../../config';

describe('Incidents and Blameless Postmortems guide', () => {
  beforeEach(() => {
    AppConfig.FeatureProject = true;
  });

  afterEach(() => {
    delete AppConfig.FeatureProject;
  });

  it('sets its own title', async () => {
    render(PostmortemsGuide);

    await expect.poll(() => document.title).toBe('Incidents and Blameless Postmortems Guide | Thunderdome');
  });

  it('follows the shared outline, with a worked example on a real screen', async () => {
    const { container } = render(PostmortemsGuide);

    await expect.element(page.getByRole('article')).toHaveAttribute('lang', 'en');
    expect([...container.querySelectorAll('h2[id]:not(#related-guides)')].map(h => h.textContent?.trim())).toEqual([
      'What it is',
      'When to use it, and who to invite',
      'The process, step by step',
      'A worked example: checkout goes down',
      'Why teams do it',
      'Best practices',
      'Common pitfalls',
      'Running it in Thunderdome',
    ]);
    expect(container.querySelector('figure img')!.getAttribute('src')).toMatch(/postmortem_guide_\d+_light\.png$/);
  });

  it('closes with a call to action', async () => {
    render(PostmortemsGuide);

    await expect.element(page.getByRole('link', { name: 'Track incidents' })).toHaveAttribute('href', '/projects');
  });

  it('stays readable with its feature off, without the call to action or how to run it here', async () => {
    AppConfig.FeatureProject = false;
    render(PostmortemsGuide);

    await expect.element(page.getByRole('heading', { name: 'Common pitfalls' })).toBeInTheDocument();
    expect(page.getByRole('heading', { name: 'Running it in Thunderdome' }).query()).toBeNull();
    expect(page.getByRole('link', { name: 'Track incidents' }).query()).toBeNull();
  });
});
