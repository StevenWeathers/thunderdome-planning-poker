import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import WaysOfWorkingGuide from './WaysOfWorkingGuide.svelte';
import { AppConfig } from '../../config';

const outline = [
  'What it is',
  'When to use it, and who to invite',
  'The process, step by step',
  'A worked example: a team that does both',
  'Why teams do it',
  'Best practices',
  'Common pitfalls',
  'Running it in Thunderdome',
];

describe('Choosing a Way of Working guide', () => {
  beforeEach(() => {
    AppConfig.FeatureProject = true;
  });

  afterEach(() => {
    delete AppConfig.FeatureProject;
  });

  it('sets its own title', async () => {
    render(WaysOfWorkingGuide);

    await expect.poll(() => document.title).toBe('Choosing a Way of Working Guide | Thunderdome');
  });

  it('follows the shared outline, as English read left to right', async () => {
    const { container } = render(WaysOfWorkingGuide);

    const article = page.getByRole('article');
    await expect.element(article).toHaveAttribute('lang', 'en');
    await expect.element(article).toHaveAttribute('dir', 'ltr');
    expect([...container.querySelectorAll('h2[id]:not(#related-guides)')].map(h => h.textContent?.trim())).toEqual(
      outline,
    );
  });

  it('shows the worked example on the real screen', async () => {
    const { container } = render(WaysOfWorkingGuide);

    await expect.element(page.getByRole('figure')).toBeInTheDocument();
    expect(container.querySelector('figure img')!.getAttribute('src')).toMatch(/ways_of_working_guide_\d+_light\.png$/);
  });

  it('closes with a call to action into the feature', async () => {
    render(WaysOfWorkingGuide);

    await expect.element(page.getByRole('link', { name: 'Set up a project' })).toHaveAttribute('href', '/projects');
  });

  it('stays readable with Projects turned off, without the call to action or how to run it here', async () => {
    AppConfig.FeatureProject = false;
    render(WaysOfWorkingGuide);

    await expect.element(page.getByRole('heading', { name: 'Common pitfalls' })).toBeInTheDocument();
    expect(page.getByRole('heading', { name: 'Running it in Thunderdome' }).query()).toBeNull();
    expect(page.getByRole('link', { name: 'Set up a project' }).query()).toBeNull();
  });

  it('compares the three ways side by side, and links to the guides there are', async () => {
    render(WaysOfWorkingGuide);

    for (const name of ['Scrum', 'Kanban', 'Shape Up']) {
      await expect.element(page.getByRole('columnheader', { name })).toBeInTheDocument();
    }
    expect(document.querySelector('article a[href="/guides/scrum"]')).not.toBeNull();
    expect(document.querySelector('article a[href="/guides/kanban"]')).not.toBeNull();
  });
});
