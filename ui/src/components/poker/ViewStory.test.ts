import { describe, expect, it } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import ViewStory from './ViewStory.svelte';

describe('ViewStory component', () => {
  it('opens links in the description and acceptance criteria in a new tab, also after they change', async () => {
    const screen = render(ViewStory, {
      description: '<p><a href="https://example.com/shot.png">shot.png</a></p>',
      acceptanceCriteria: '<a href="https://example.com/criteria">criteria</a>',
    });

    for (const name of ['shot.png', 'criteria']) {
      const link = page.getByRole('link', { name });
      await expect.element(link).toHaveAttribute('target', '_blank');
      await expect.element(link).toHaveAttribute('rel', 'noopener noreferrer nofollow');
    }

    await screen.rerender({ description: '<a href="https://example.com/other">other</a>' });

    await expect.element(page.getByRole('link', { name: 'other' })).toHaveAttribute('target', '_blank');
  });
});
