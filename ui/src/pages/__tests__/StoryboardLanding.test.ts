import { describe, it, expect } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import StoryboardLanding from '../storyboard/StoryboardLanding.svelte';

describe('Storyboard Landing page', () => {
  it('sets its own title', async () => {
    render(StoryboardLanding);

    await expect.poll(() => document.title).toBe('Story Mapping | Thunderdome');
  });

  it('shows the story map in the hero', async () => {
    render(StoryboardLanding);

    await expect
      .element(page.getByAltText('A story map with goals, journey steps and color-coded stories').first())
      .toHaveAttribute('loading', 'eager');
    await expect.element(page.getByText('Personas and color legends')).toBeInTheDocument();
  });

  it('presents each feature', async () => {
    render(StoryboardLanding);

    for (const name of [
      'Build Stories Visually, Not Just Verbally',
      'Map Together, Ship Faster',
      'Stories That Actually Tell a Story',
    ]) {
      await expect.element(page.getByRole('heading', { name })).toBeInTheDocument();
    }
  });
});
