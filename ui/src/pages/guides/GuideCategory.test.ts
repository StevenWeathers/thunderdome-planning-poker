import { describe, expect, it } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import GuideCategory from './GuideCategory.svelte';

describe('Guide category page', () => {
  it('sets its own title', async () => {
    render(GuideCategory, { slug: 'agile-ceremonies' });

    await expect.poll(() => document.title).toBe('Agile Ceremonies Guides | Thunderdome');
  });

  it('lists the guides of its category, and links back to all of them', async () => {
    render(GuideCategory, { slug: 'agile-ceremonies' });

    await expect.element(page.getByRole('heading', { level: 1, name: 'Agile Ceremonies' })).toBeInTheDocument();
    await expect
      .element(page.getByRole('link', { name: /^Planning Poker/ }))
      .toHaveAttribute('href', '/guides/planning-poker');
    await expect.element(page.getByRole('link', { name: 'Guides', exact: true })).toHaveAttribute('href', '/guides');
  });

  it('reads as English, left to right, whatever language the app is in', async () => {
    render(GuideCategory, { slug: 'agile-ceremonies' });

    const content = page.getByTestId('guide-category');
    await expect.element(content).toHaveAttribute('lang', 'en');
    await expect.element(content).toHaveAttribute('dir', 'ltr');
  });
});
