import { describe, expect, it } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import GuideIndex from './GuideIndex.svelte';

describe('Guides index', () => {
  it('sets its own title', async () => {
    render(GuideIndex);

    await expect.poll(() => document.title).toBe('Agile Guides | Thunderdome');
  });

  it('links to each guide', async () => {
    render(GuideIndex);

    await expect
      .element(page.getByRole('link', { name: /Story Mapping/ }))
      .toHaveAttribute('href', '/guides/story-mapping');
  });

  it('reads as English, left to right, whatever language the app is in', async () => {
    render(GuideIndex);

    const content = page.getByTestId('guide-index');
    await expect.element(content).toHaveAttribute('lang', 'en');
    await expect.element(content).toHaveAttribute('dir', 'ltr');
  });
});
