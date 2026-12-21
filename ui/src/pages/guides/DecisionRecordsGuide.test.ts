import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import DecisionRecordsGuide from './DecisionRecordsGuide.svelte';
import { AppConfig } from '../../config';

describe('Decision Records and Team Documentation guide', () => {
  beforeEach(() => {
    AppConfig.FeatureWiki = true;
  });

  afterEach(() => {
    delete AppConfig.FeatureWiki;
  });

  it('sets its own title', async () => {
    render(DecisionRecordsGuide);

    await expect.poll(() => document.title).toBe('Decision Records and Team Documentation Guide | Thunderdome');
  });

  it('follows the shared outline, with a worked example on a real screen', async () => {
    const { container } = render(DecisionRecordsGuide);

    await expect.element(page.getByRole('article')).toHaveAttribute('lang', 'en');
    expect([...container.querySelectorAll('h2[id]:not(#related-guides)')].map(h => h.textContent?.trim())).toEqual([
      'What it is',
      'When to use it, and who to invite',
      'The process, step by step',
      'A worked example: choosing a payment provider',
      'Why teams do it',
      'Best practices',
      'Common pitfalls',
      'Running it in Thunderdome',
    ]);
    expect(container.querySelector('figure img')!.getAttribute('src')).toMatch(/project_wiki_\d+_light\.png$/);
  });

  it('closes with a call to action', async () => {
    render(DecisionRecordsGuide);

    await expect.element(page.getByRole('link', { name: 'Go to your teams' })).toHaveAttribute('href', '/teams');
  });

  it('stays readable with its feature off, without the call to action or how to run it here', async () => {
    AppConfig.FeatureWiki = false;
    render(DecisionRecordsGuide);

    await expect.element(page.getByRole('heading', { name: 'Common pitfalls' })).toBeInTheDocument();
    expect(page.getByRole('heading', { name: 'Running it in Thunderdome' }).query()).toBeNull();
    expect(page.getByRole('link', { name: 'Go to your teams' }).query()).toBeNull();
  });
});
