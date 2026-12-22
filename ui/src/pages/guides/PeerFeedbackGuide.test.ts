import { describe, expect, it } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import PeerFeedbackGuide from './PeerFeedbackGuide.svelte';

describe('Peer Feedback and Recognition guide', () => {
  it('sets its own title', async () => {
    render(PeerFeedbackGuide);

    await expect.poll(() => document.title).toBe('Peer Feedback and Recognition Guide | Thunderdome');
  });

  it('follows the shared outline, with a worked example on a real screen', async () => {
    const { container } = render(PeerFeedbackGuide);

    await expect.element(page.getByRole('article')).toHaveAttribute('lang', 'en');
    expect([...container.querySelectorAll('h2[id]:not(#related-guides)')].map(h => h.textContent?.trim())).toEqual([
      'What it is',
      'When to use it, and who to invite',
      'The process, step by step',
      'A worked example: the help nobody saw',
      'Why teams do it',
      'Best practices',
      'Common pitfalls',
      'Running it in Thunderdome',
    ]);
    expect(container.querySelector('figure img')!.getAttribute('src')).toMatch(/org_shoutouts_\d+_light\.png$/);
  });

  it('closes with a call to action', async () => {
    render(PeerFeedbackGuide);

    await expect.element(page.getByRole('link', { name: 'Go to your teams' })).toHaveAttribute('href', '/teams');
  });
});
