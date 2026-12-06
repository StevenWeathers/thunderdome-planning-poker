import { getContext, setContext } from 'svelte';

import { parseStoryboardPoints } from './storyPoints';
import type { StoryboardGoal, StoryboardRelease, StoryboardStory } from '../../types/storyboard';

/** the lane of the stories that aren't scheduled into a release */
export const UNSCHEDULED = 'unscheduled';

const key = Symbol('storyboardReleases');

/** lets everything below the storyboard page offer its releases, without passing them down every level */
export function provideReleases(releases: () => StoryboardRelease[]) {
  setContext(key, releases);
}

export function useReleases(): () => StoryboardRelease[] {
  return getContext<(() => StoryboardRelease[]) | undefined>(key) ?? (() => []);
}

export type StoryRollup = {
  /** the numeric story points added up, as a goal's estimate is */
  points: number;
  /** the points of the stories that are closed, which the progress is measured by */
  closedPoints: number;
  open: number;
  closed: number;
};

export function rollupStories(stories: StoryboardStory[]): StoryRollup {
  const rollup: StoryRollup = { points: 0, closedPoints: 0, open: 0, closed: 0 };
  for (const story of stories) {
    const points = parseStoryboardPoints(story.points);
    if (points !== null) {
      rollup.points += points;
      if (story.closed) {
        rollup.closedPoints += points;
      }
    }
    if (story.closed) {
      rollup.closed += 1;
    } else {
      rollup.open += 1;
    }
  }

  return rollup;
}

export function goalStories(goal: StoryboardGoal): StoryboardStory[] {
  return goal.columns.flatMap(column => column.stories);
}

/** a target date as the person's locale writes it, the date as given when it can't be read */
export function formatReleaseDate(date: string): string {
  const [year, month, day] = date.split('-').map(Number);
  if (!year || !month || !day) {
    return date;
  }

  return new Date(year, month - 1, day).toLocaleDateString(undefined, { dateStyle: 'medium' });
}
