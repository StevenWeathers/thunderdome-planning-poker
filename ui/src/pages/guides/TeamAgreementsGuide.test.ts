import { describe, expect, it } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import TeamAgreementsGuide from './TeamAgreementsGuide.svelte';

describe('Definition of Ready, Done and Working Agreements guide', () => {
  it('sets its own title', async () => {
    render(TeamAgreementsGuide);

    await expect
      .poll(() => document.title)
      .toBe('Definition of Ready, Done and Working Agreements Guide | Thunderdome');
  });

  it('follows the shared outline, with a worked example on a real screen', async () => {
    const { container } = render(TeamAgreementsGuide);

    await expect.element(page.getByRole('article')).toHaveAttribute('lang', 'en');
    expect([...container.querySelectorAll('h2[id]:not(#related-guides)')].map(h => h.textContent?.trim())).toEqual([
      'What it is',
      'When to use it, and who to invite',
      'The process, step by step',
      'A worked example: the review that waited',
      'Why teams do it',
      'Best practices',
      'Common pitfalls',
      'Running it in Thunderdome',
    ]);
    expect(container.querySelector('figure img')!.getAttribute('src')).toMatch(/team_agreement_\d+_light\.png$/);
  });

  it('closes with a call to action', async () => {
    render(TeamAgreementsGuide);

    await expect.element(page.getByRole('link', { name: 'Write your agreement' })).toHaveAttribute('href', '/teams');
  });
});
