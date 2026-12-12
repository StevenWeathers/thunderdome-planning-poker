import { describe, expect, it } from 'vitest';
import { getNextStory, getStoryProgress } from './storyProgress';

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
