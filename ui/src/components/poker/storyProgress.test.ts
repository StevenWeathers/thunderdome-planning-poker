import { describe, expect, it } from 'vitest';
import { getNextStory, getStoryProgress, isReadyToComplete } from './storyProgress';

const story = (id: string, points = '', extra = {}) => ({ id, points, ...extra });

describe('getStoryProgress', () => {
  it('counts pointed stories against all stories', () => {
    expect(getStoryProgress([story('a', '3'), story('b'), story('c', '5')])).toEqual({
      estimated: 2,
      total: 3,
      skipped: 0,
    });
    expect(getStoryProgress([])).toEqual({ estimated: 0, total: 0, skipped: 0 });
  });

  it('counts skipped stories that are still not estimated', () => {
    const plans = [
      story('a', '3', { skipped: true }),
      story('b', '', { skipped: true }),
      story('c', '', { skipped: true }),
    ];

    expect(getStoryProgress(plans)).toEqual({ estimated: 1, total: 3, skipped: 2 });
  });
});

describe('getNextStory', () => {
  it('picks the first unpointed story after the current one', () => {
    const plans = [story('a'), story('b', '3'), story('c'), story('d')];
    expect(getNextStory(plans, 'a')?.id).toBe('c');
  });

  it('wraps to earlier stories left unpointed', () => {
    const plans = [story('a'), story('b', '3'), story('c', '5')];
    expect(getNextStory(plans, 'c')?.id).toBe('a');
  });

  it('skips skipped and active stories', () => {
    const plans = [story('a'), story('b', '', { skipped: true }), story('c', '', { active: true }), story('d')];
    expect(getNextStory(plans, 'a')?.id).toBe('d');
  });

  it('starts at the top with no current story', () => {
    expect(getNextStory([story('a', '1'), story('b')])?.id).toBe('b');
  });

  it('returns undefined when everything is estimated', () => {
    expect(getNextStory([story('a', '1'), story('b', '2')], 'a')).toBeUndefined();
  });
});

describe('isReadyToComplete', () => {
  it('needs every story estimated, and at least one', () => {
    expect(isReadyToComplete({ estimated: 2, total: 2, skipped: 0 }, false)).toBe(true);
    expect(isReadyToComplete({ estimated: 1, total: 2, skipped: 0 }, false)).toBe(false);
    expect(isReadyToComplete({ estimated: 0, total: 0, skipped: 0 }, false)).toBe(false);
  });

  it('is not ready while a skipped story is left, or while votes are collected', () => {
    expect(isReadyToComplete({ estimated: 2, total: 3, skipped: 1 }, false)).toBe(false);
    expect(isReadyToComplete({ estimated: 2, total: 2, skipped: 0 }, true)).toBe(false);
  });
});
