import { describe, expect, it } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import FeedbackCyclesGuide from './FeedbackCyclesGuide.svelte';

describe('Feedback Loops in Agile guide', () => {
  it('sets its own title', async () => {
    render(FeedbackCyclesGuide);

    await expect.poll(() => document.title).toBe('Feedback Loops in Agile Guide | Thunderdome');
  });

  it('follows the shared outline, with a worked example on a real screen', async () => {
    const { container } = render(FeedbackCyclesGuide);

    await expect.element(page.getByRole('article')).toHaveAttribute('lang', 'en');
    expect([...container.querySelectorAll('h2[id]:not(#related-guides)')].map(h => h.textContent?.trim())).toEqual([
      'What it is',
      'When to use it, and who to invite',
      'The process, step by step',
      'A worked example: an action that stuck',
      'Why teams do it',
      'Best practices',
      'Common pitfalls',
      'Running it in Thunderdome',
    ]);
    expect(container.querySelector('figure img')!.getAttribute('src')).toMatch(/retro_actions_\d+_light\.png$/);
  });

  it('closes with a call to action', async () => {
    render(FeedbackCyclesGuide);

    await expect.element(page.getByRole('link', { name: 'Go to your teams' })).toHaveAttribute('href', '/teams');
  });
});
