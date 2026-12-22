import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import SkillsMatrixGuide from './SkillsMatrixGuide.svelte';
import { AppConfig } from '../../config';

describe('Skills Matrices guide', () => {
  beforeEach(() => {
    AppConfig.FeatureProject = true;
    AppConfig.OrganizationsEnabled = true;
  });

  afterEach(() => {
    delete AppConfig.FeatureProject;
    delete AppConfig.OrganizationsEnabled;
  });

  it('sets its own title', async () => {
    render(SkillsMatrixGuide);

    await expect.poll(() => document.title).toBe('Skills Matrices Guide | Thunderdome');
  });

  it('follows the shared outline, with a worked example on a real screen', async () => {
    const { container } = render(SkillsMatrixGuide);

    await expect.element(page.getByRole('article')).toHaveAttribute('lang', 'en');
    expect([...container.querySelectorAll('h2[id]:not(#related-guides)')].map(h => h.textContent?.trim())).toEqual([
      'What it is',
      'When to use it, and who to invite',
      'The process, step by step',
      'A worked example: the only payments person',
      'Why teams do it',
      'Best practices',
      'Common pitfalls',
      'Running it in Thunderdome',
    ]);
    expect(container.querySelector('figure img')!.getAttribute('src')).toMatch(/org_skills_\d+_light\.png$/);
  });

  it('closes with a call to action', async () => {
    render(SkillsMatrixGuide);

    await expect.element(page.getByRole('link', { name: 'Go to your teams' })).toHaveAttribute('href', '/teams');
  });

  it('stays readable with its feature off, without the call to action or how to run it here', async () => {
    AppConfig.OrganizationsEnabled = false;
    render(SkillsMatrixGuide);

    await expect.element(page.getByRole('heading', { name: 'Common pitfalls' })).toBeInTheDocument();
    expect(page.getByRole('heading', { name: 'Running it in Thunderdome' }).query()).toBeNull();
    expect(page.getByRole('link', { name: 'Go to your teams' }).query()).toBeNull();
  });
});
