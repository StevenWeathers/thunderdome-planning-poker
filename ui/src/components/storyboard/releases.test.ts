import { describe, expect, it } from 'vitest';

import { formatReleaseDate, goalStories, rollupStories } from './releases';
import type { StoryboardGoal, StoryboardStory } from '../../types/storyboard';

const story = (over: Partial<StoryboardStory> = {}): StoryboardStory => ({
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
});

describe('rollupStories', () => {
  it('counts open and closed stories and adds up their points', () => {
    const rollup = rollupStories([
      story({ points: '3' }),
      story({ points: '1/2', closed: true, status: 'done' }),
      story({ points: '5', closed: true, status: 'done' }),
    ]);

    expect(rollup).toEqual({ points: 8.5, closedPoints: 5.5, open: 1, closed: 2 });
  });

  it('leaves out points that are not numbers, as a goal does', () => {
    expect(rollupStories([story({ points: 'M' }), story({ points: '' }), story({ points: '2' })])).toEqual({
      points: 2,
      closedPoints: 0,
      open: 3,
      closed: 0,
    });
  });

  it('has nothing to count without stories', () => {
    expect(rollupStories([])).toEqual({ points: 0, closedPoints: 0, open: 0, closed: 0 });
  });
});

describe('goalStories', () => {
  it('lists the stories of all the columns of a goal', () => {
    const goal = {
      id: 'g',
      name: 'Goal',
      sort_order: 'a',
      personas: [],
      columns: [
        { id: 'c1', name: 'One', sort_order: 'a', personas: [], stories: [story({ id: 'a' }), story({ id: 'b' })] },
        { id: 'c2', name: 'Two', sort_order: 'b', personas: [], stories: [story({ id: 'c' })] },
      ],
    } as StoryboardGoal;

    expect(goalStories(goal).map(s => s.id)).toEqual(['a', 'b', 'c']);
  });
});

describe('formatReleaseDate', () => {
  it('writes the date it was given, whatever the time zone', () => {
    expect(formatReleaseDate('2027-03-01')).toBe(
      new Date(2027, 2, 1).toLocaleDateString(undefined, { dateStyle: 'medium' }),
    );
  });

  it('returns what it can not read as it is', () => {
    expect(formatReleaseDate('soon')).toBe('soon');
  });
});
