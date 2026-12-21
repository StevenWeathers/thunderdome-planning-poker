import { describe, expect, it } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import GuideIndex from './GuideIndex.svelte';

describe('Guides index', () => {
  it('sets its own title', async () => {
    render(GuideIndex);

    await expect.poll(() => document.title).toBe('Guides | Thunderdome');
  });

  it('links to each guide', async () => {
    render(GuideIndex);

    await expect
      .element(page.getByRole('link', { name: /Story Mapping/ }))
      .toHaveAttribute('href', '/guides/story-mapping');
  });

  it('shows a picture on each tile, in both themes, above the title and summary', async () => {
    const { container } = render(GuideIndex);

    await expect.element(page.getByRole('link', { name: /Story Mapping/ })).toBeInTheDocument();
    const tile = container.querySelector('a[href="/guides/story-mapping"]')!;
    const pictures = [...tile.querySelectorAll('img')];
    expect(pictures.map(img => img.getAttribute('src'))).toEqual([
      expect.stringMatching(/story_mapping_guide_tile_\d+_light\.png$/),
      expect.stringMatching(/story_mapping_guide_tile_\d+_dark\.png$/),
    ]);
    // the title names the link, so the pictures add nothing to read
    expect(pictures.map(img => img.getAttribute('alt'))).toEqual(['', '']);
    expect(tile.firstElementChild).toBe(pictures[0]);
  });

  it('lists the Planning Poker guide', async () => {
    render(GuideIndex);

    await expect
      .element(page.getByRole('link', { name: /^Planning Poker/ }))
      .toHaveAttribute('href', '/guides/planning-poker');
  });

  it('lists the Retrospectives guide', async () => {
    render(GuideIndex);

    await expect
      .element(page.getByRole('link', { name: /^Retrospectives/ }))
      .toHaveAttribute('href', '/guides/retrospectives');
  });

  it.each([
    ['Daily Standup', 'daily-standup'],
    ['Sprint Planning', 'sprint-planning'],
    ['Sprint Review', 'sprint-review'],
    ['Backlog Refinement', 'backlog-refinement'],
  ])('lists the %s guide', async (title, slug) => {
    render(GuideIndex);

    await expect
      .element(page.getByRole('link', { name: new RegExp(`^${title}`) }))
      .toHaveAttribute('href', `/guides/${slug}`);
  });

  it('groups the guides under their category, leaving out the empty ones', async () => {
    render(GuideIndex);

    const category = page.getByRole('link', { name: 'Agile Ceremonies', exact: true });
    await expect.element(category).toHaveAttribute('href', '/guides/agile-ceremonies');
    expect(page.getByRole('heading', { level: 2 }).elements()).toHaveLength(3);
    expect(page.getByText('Feedback and Growth').query()).toBeNull();
  });

  it('reads as English, left to right, whatever language the app is in', async () => {
    render(GuideIndex);

    const content = page.getByTestId('guide-index');
    await expect.element(content).toHaveAttribute('lang', 'en');
    await expect.element(content).toHaveAttribute('dir', 'ltr');
  });
});
