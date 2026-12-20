import { describe, it, expect } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import StoryboardLanding from '../storyboard/StoryboardLanding.svelte';

describe('Storyboard Landing page', () => {
  it('sets its own title', async () => {
    render(StoryboardLanding);

    await expect.poll(() => document.title).toBe('Story Mapping | Thunderdome');
  });

  it('shows the storyboard in the hero', async () => {
    render(StoryboardLanding);

    await expect
      .element(page.getByAltText('A storyboard with goals, journey steps and color-coded stories').first())
      .toHaveAttribute('loading', 'eager');
    await expect.element(page.getByText('Release lanes and progress')).toBeInTheDocument();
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

  it('describes what the workshop, the import and export, and the release lanes do', async () => {
    render(StoryboardLanding);

    for (const text of [
      'Plan releases:',
      'Run the workshop:',
      'Keep the thread:',
      'Take it with you:',
      'Never lose a good map:',
    ]) {
      await expect.element(page.getByText(text)).toBeInTheDocument();
    }
  });
});
