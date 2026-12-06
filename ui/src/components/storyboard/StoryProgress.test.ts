import { describe, expect, it } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import StoryProgress from './StoryProgress.svelte';
import type { StoryboardStory } from '../../types/storyboard';

const story = (over: Partial<StoryboardStory> = {}): StoryboardStory =>
  ({
    id: 's',
    name: 'Story',
    content: '',
    color: 'gray',
    points: '',
    closed: false,
    link: '',
    status: 'todo',
    notes: [],
    sort_order: 'a',
    comments: [],
    ...over,
  }) as StoryboardStory;

describe('StoryProgress', () => {
  it('measures the closed points over all the points', async () => {
    render(StoryProgress, {
      stories: [story({ points: '3', closed: true }), story({ points: '1' }), story({ points: '4' })],
    });

    await expect.element(page.getByTestId('story-progress-percent')).toHaveTextContent('38%');
    const bar = page.getByRole('progressbar');
    await expect.element(bar).toHaveAttribute('aria-valuenow', '38');
    await expect.element(bar).toHaveAttribute('aria-valuetext', expect.stringContaining('3 of 8 points closed'));
    await expect.element(page.getByTestId('story-progress-fill')).toHaveStyle({ width: '38%' });
  });

  it('measures the closed stories where none of them have points', async () => {
    render(StoryProgress, {
      stories: [story({ closed: true }), story({ closed: true }), story({ points: 'M' }), story({})],
    });

    await expect.element(page.getByTestId('story-progress-percent')).toHaveTextContent('50%');
    await expect
      .element(page.getByRole('progressbar'))
      .toHaveAttribute('aria-valuetext', expect.stringContaining('2 of 4 stories closed'));
  });

  it('is full when everything is closed and empty when nothing is', async () => {
    render(StoryProgress, { stories: [story({ points: '2', closed: true })] });
    await expect.element(page.getByTestId('story-progress-percent')).toHaveTextContent('100%');
  });

  it('shows nothing for a goal or release without stories', async () => {
    render(StoryProgress, { stories: [] });

    expect(page.getByTestId('story-progress').query()).toBeNull();
  });
});
