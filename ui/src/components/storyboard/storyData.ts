import { getContext, setContext } from 'svelte';

import type {
  StoryboardGoal,
  StoryboardRelease,
  StoryboardStory,
  StoryboardLabel,
  StoryboardUser,
} from '../../types/storyboard';

/** a story as the places that point at one name it: where it is, and whether it is done */
export type StoryRef = {
  id: string;
  name: string;
  goal: string;
  column: string;
  closed: boolean;
};

export type StoryData = {
  storyboardId: string;
  labels: () => StoryboardLabel[];
  /** the users a story can be assigned to: the storyboard's, then the project's */
  assignees: () => StoryboardUser[];
  stories: () => StoryRef[];
  /** every story of the board by ID */
  storyMap: () => Map<string, StoryboardStory>;
  releases: () => StoryboardRelease[];
  /** the user knows the board's facilitators, who may remove what others added */
  isFacilitator: () => boolean;
  /** the user may edit and delete anyone's comments, as a facilitator or an admin of the board's team */
  moderatesComments: () => boolean;
  /** the people who can be mentioned in a comment */
  mentionable: () => { id: string; name: string }[];
  /** the stories that wait on a story, and the ones it waits on */
  relation: (hovered: string, id: string) => 'self' | 'waits-on' | 'blocks' | null;
  /** how many wiki pages, diagrams and sketchboards a story lists, on boards that show them */
  linkCount?: (id: string) => number;
  /** changes when the links have, so that they are read again */
  linksVersion?: () => number;
};

const key = Symbol('storyboardStoryData');

const empty: StoryData = {
  storyboardId: '',
  labels: () => [],
  assignees: () => [],
  stories: () => [],
  storyMap: () => new Map(),
  releases: () => [],
  isFacilitator: () => false,
  moderatesComments: () => false,
  mentionable: () => [],
  relation: () => null,
};

/** lets the cards and the story form offer the labels, people and stories of the board, without passing them down */
export function provideStoryData(data: StoryData) {
  setContext(key, data);
}

export function useStoryData(): StoryData {
  return getContext<StoryData | undefined>(key) ?? empty;
}

/** every story of the goals, in the order they are on the board */
export function storyRefs(goals: StoryboardGoal[]): StoryRef[] {
  return goals.flatMap(goal =>
    goal.columns.flatMap(column =>
      column.stories.map(story => ({
        id: story.id,
        name: story.name,
        goal: goal.name,
        column: column.name,
        closed: story.closed,
      })),
    ),
  );
}

/** the users of the storyboard and then of its project, each once */
export function mergeAssignees(users: StoryboardUser[], projectUsers: StoryboardUser[]): StoryboardUser[] {
  const seen = new Set<string>();

  return [...users, ...projectUsers].filter(user => {
    if (seen.has(user.id)) {
      return false;
    }
    seen.add(user.id);

    return true;
  });
}

/** how many of a story's acceptance criteria are done */
export function criteriaProgress(story: StoryboardStory): { done: number; total: number } {
  const criteria = story.criteria ?? [];

  return { done: criteria.filter(criterion => criterion.done).length, total: criteria.length };
}

export type DueState = 'overdue' | 'soon' | 'later' | 'done';

const DAY = 24 * 60 * 60 * 1000;

/** a YYYY-MM-DD date as a date in the local time zone, null when it can't be read */
export function parseDueDate(dueDate: string): Date | null {
  const [year, month, day] = dueDate.split('-').map(Number);
  if (!year || !month || !day) {
    return null;
  }

  return new Date(year, month - 1, day);
}

/** whether a due date has passed, is within two days, or is further off, a done story is never late */
export function dueState(dueDate: string, closed: boolean, today: Date = new Date()): DueState {
  if (closed) {
    return 'done';
  }
  const due = parseDueDate(dueDate);
  if (!due) {
    return 'later';
  }
  const start = new Date(today.getFullYear(), today.getMonth(), today.getDate());
  const days = Math.round((due.getTime() - start.getTime()) / DAY);
  if (days < 0) {
    return 'overdue';
  }

  return days <= 2 ? 'soon' : 'later';
}

/** a due date as the person's locale writes it, as given when it can't be read */
export function formatDueDate(dueDate: string): string {
  const due = parseDueDate(dueDate);

  return due ? due.toLocaleDateString(undefined, { dateStyle: 'medium' }) : dueDate;
}

/** the stories a story waits on that are not done yet */
export function openDependencies<T extends { closed: boolean }>(story: StoryboardStory, byId: Map<string, T>): T[] {
  return (story.depends_on ?? []).map(id => byId.get(id)).filter((ref): ref is T => !!ref && !ref.closed);
}

/** whether a story has anything to show on its card besides its name */
export const hasBadges = (story: StoryboardStory): boolean =>
  Boolean(
    story.assignee_id ||
    story.due_date ||
    (story.label_ids ?? []).length ||
    (story.notes ?? []).length ||
    (story.criteria ?? []).length ||
    (story.depends_on ?? []).length ||
    (story.attachment_count ?? 0) > 0,
  );

/** where in the order of the releases a story is, so it can be compared with another;
 * unscheduled stories are after them all */
function releaseRank(releaseId: string | null | undefined, releases: StoryboardRelease[]): number {
  const index = releaseId ? releases.findIndex(release => release.id === releaseId) : -1;

  return index === -1 ? releases.length : index;
}

/** the stories a story waits on that are scheduled after it, or aren't scheduled and aren't done, which is what a
 * story scheduled before its dependency is warned about. A story that isn't scheduled has nothing to warn about. */
export function scheduleConflicts(
  story: StoryboardStory,
  stories: Map<string, StoryboardStory>,
  releases: StoryboardRelease[],
): StoryboardStory[] {
  if (!story.release_id || !releases.some(release => release.id === story.release_id)) {
    return [];
  }
  const rank = releaseRank(story.release_id, releases);

  return (story.depends_on ?? [])
    .map(id => stories.get(id))
    .filter((dependency): dependency is StoryboardStory => {
      if (!dependency || dependency.closed) {
        return false;
      }

      return releaseRank(dependency.release_id, releases) > rank;
    });
}

/** the stories of the goals by ID */
export function storiesById(goals: StoryboardGoal[]): Map<string, StoryboardStory> {
  const map = new Map<string, StoryboardStory>();
  for (const goal of goals) {
    for (const column of goal.columns) {
      for (const story of column.stories) {
        map.set(story.id, story);
      }
    }
  }

  return map;
}

/** how a story is related to the one that is hovered: it is the one, waits on it, or is waited on by it */
export function relationOf(
  hovered: StoryboardStory | undefined,
  story: StoryboardStory,
): 'self' | 'waits-on' | 'blocks' | null {
  if (!hovered) {
    return null;
  }
  if (hovered.id === story.id) {
    return 'self';
  }
  if ((hovered.depends_on ?? []).includes(story.id)) {
    // the hovered story waits on this one
    return 'blocks';
  }
  if ((story.depends_on ?? []).includes(hovered.id)) {
    return 'waits-on';
  }

  return null;
}

/** the classes of a label, from the name of its color, gray for one that isn't known */
export const labelColors: Record<string, string> = {
  gray: 'bg-gray-200 text-gray-800 dark:bg-gray-600 dark:text-gray-100',
  red: 'bg-red-200 text-red-900 dark:bg-red-800 dark:text-red-100',
  orange: 'bg-orange-200 text-orange-900 dark:bg-orange-800 dark:text-orange-100',
  yellow: 'bg-yellow-200 text-yellow-900 dark:bg-yellow-700 dark:text-yellow-50',
  green: 'bg-green-200 text-green-900 dark:bg-green-800 dark:text-green-100',
  teal: 'bg-teal-200 text-teal-900 dark:bg-teal-800 dark:text-teal-100',
  blue: 'bg-blue-200 text-blue-900 dark:bg-blue-800 dark:text-blue-100',
  indigo: 'bg-indigo-200 text-indigo-900 dark:bg-indigo-800 dark:text-indigo-100',
  purple: 'bg-purple-200 text-purple-900 dark:bg-purple-800 dark:text-purple-100',
  pink: 'bg-pink-200 text-pink-900 dark:bg-pink-800 dark:text-pink-100',
};

export const labelColorNames = Object.keys(labelColors);

export const labelColorClass = (color: string): string => labelColors[color] ?? labelColors.gray;
