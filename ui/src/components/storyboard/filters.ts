import { hasStoryboardPoints } from './storyPoints';
import { UNSCHEDULED } from './releases';
import type {
  StoryboardColumn,
  StoryboardGoal,
  StoryboardRelease,
  StoryboardStory,
  StoryboardStoryStatus,
} from '../../types/storyboard';

export type PointsFilter = 'any' | 'set' | 'none';
export type LinkFilter = 'any' | 'linked' | 'unlinked';
export type ClosedFilter = 'all' | 'open' | 'closed';

export type StoryFilter = {
  colors: string[];
  /** stories of a column or goal the persona belongs to */
  personas: string[];
  statuses: StoryboardStoryStatus[];
  points: PointsFilter;
  link: LinkFilter;
  /** a release id, or UNSCHEDULED, empty for any */
  release: string;
  /** a user id, or UNASSIGNED, empty for anyone */
  assignee: string;
  /** a label id, empty for any */
  label: string;
  closed: ClosedFilter;
};

/** the filter value for the stories nobody is assigned to */
export const UNASSIGNED = 'none';

export const STORY_STATUSES: StoryboardStoryStatus[] = ['todo', 'in_progress', 'done'];

export const emptyFilter = (): StoryFilter => ({
  colors: [],
  personas: [],
  statuses: [],
  points: 'any',
  link: 'any',
  release: '',
  assignee: '',
  label: '',
  closed: 'all',
});

export function isFiltering(filter: StoryFilter): boolean {
  return countFilters(filter) > 0;
}

/** how many of the filters narrow the stories */
export function countFilters(filter: StoryFilter): number {
  return [
    filter.colors.length > 0,
    filter.personas.length > 0,
    filter.statuses.length > 0,
    filter.points !== 'any',
    filter.link !== 'any',
    filter.release !== '',
    filter.assignee !== '',
    filter.label !== '',
    filter.closed !== 'all',
  ].filter(Boolean).length;
}

const oneOf = <T extends string>(value: string | null, allowed: T[], fallback: T): T =>
  allowed.includes(value as T) ? (value as T) : fallback;

const list = (value: string | null): string[] => (value ?? '').split(',').filter(item => item !== '');

/** reads the filter and search from a URL query, what is not understood is left out */
export function parseFilterQuery(query: string): { filter: StoryFilter; search: string } {
  const params = new URLSearchParams(query);

  return {
    filter: {
      colors: list(params.get('color')),
      personas: list(params.get('persona')),
      statuses: list(params.get('status')).filter((status): status is StoryboardStoryStatus =>
        STORY_STATUSES.includes(status as StoryboardStoryStatus),
      ),
      points: oneOf(params.get('points'), ['any', 'set', 'none'], 'any'),
      link: oneOf(params.get('link'), ['any', 'linked', 'unlinked'], 'any'),
      release: params.get('release') ?? '',
      assignee: params.get('assignee') ?? '',
      label: params.get('label') ?? '',
      closed: oneOf(params.get('closed'), ['all', 'open', 'closed'], 'all'),
    },
    search: params.get('q') ?? '',
  };
}

/** writes the filter and search to a URL query, leaving the other parameters of the query as they are */
export function filterQuery(filter: StoryFilter, search: string, current = ''): string {
  const params = new URLSearchParams(current);
  const set = (name: string, value: string) => (value ? params.set(name, value) : params.delete(name));

  set('color', filter.colors.join(','));
  set('persona', filter.personas.join(','));
  set('status', filter.statuses.join(','));
  set('points', filter.points === 'any' ? '' : filter.points);
  set('link', filter.link === 'any' ? '' : filter.link);
  set('release', filter.release);
  set('assignee', filter.assignee);
  set('label', filter.label);
  set('closed', filter.closed === 'all' ? '' : filter.closed);
  set('q', search.trim());

  return params.toString();
}

/** a persona filter value that picks stories whose column and goal have no persona */
export const NO_PERSONA = 'none';

/** whether a column and its goal have no persona, so none of their stories speak for anyone */
export function hasNoPersona(goal: StoryboardGoal, column: StoryboardColumn): boolean {
  return (goal.personas ?? []).length === 0 && (column.personas ?? []).length === 0;
}

/** the stories of a column belong to the personas of the column and of its goal */
export function matchesFilter(
  story: StoryboardStory,
  goal: StoryboardGoal,
  column: StoryboardColumn,
  filter: StoryFilter,
  releases: StoryboardRelease[],
): boolean {
  if (filter.colors.length > 0 && !filter.colors.includes(story.color)) {
    return false;
  }
  if (filter.statuses.length > 0 && !filter.statuses.includes(story.status)) {
    return false;
  }
  if (filter.personas.length > 0) {
    const ids = [...(goal.personas ?? []), ...(column.personas ?? [])].map(persona => persona.id);
    const noPersona = ids.length === 0 && filter.personas.includes(NO_PERSONA);
    if (!noPersona && !filter.personas.some(id => ids.includes(id))) {
      return false;
    }
  }
  if (filter.points === 'set' && !hasStoryboardPoints(story.points)) {
    return false;
  }
  if (filter.points === 'none' && hasStoryboardPoints(story.points)) {
    return false;
  }
  if (filter.link === 'linked' && story.link === '') {
    return false;
  }
  if (filter.link === 'unlinked' && story.link !== '') {
    return false;
  }
  if (filter.closed === 'open' && story.closed) {
    return false;
  }
  if (filter.closed === 'closed' && !story.closed) {
    return false;
  }
  if (filter.assignee === UNASSIGNED && story.assignee_id) {
    return false;
  }
  if (filter.assignee !== '' && filter.assignee !== UNASSIGNED && story.assignee_id !== filter.assignee) {
    return false;
  }
  if (filter.label !== '' && !(story.label_ids ?? []).includes(filter.label)) {
    return false;
  }
  if (filter.release !== '') {
    // a release that is gone leaves its stories unscheduled
    const scheduled = story.release_id && releases.some(release => release.id === story.release_id);
    if (filter.release === UNSCHEDULED ? scheduled : story.release_id !== filter.release) {
      return false;
    }
  }

  return true;
}

const textOf = (html: string): string =>
  html
    .replace(/<[^>]*>/g, ' ')
    .replace(/&nbsp;/g, ' ')
    .replace(/&amp;/g, '&')
    .replace(/&lt;/g, '<')
    .replace(/&gt;/g, '>')
    .replace(/&quot;/g, '"')
    .replace(/&#39;/g, "'")
    .replace(/\s+/g, ' ');

/** whether the name or content of a story has the search, which is not case sensitive */
export function matchesSearch(story: StoryboardStory, search: string): boolean {
  const query = search.trim().toLowerCase();
  if (query === '') {
    return false;
  }

  return (
    story.name.toLowerCase().includes(query) ||
    textOf(story.content ?? '')
      .toLowerCase()
      .includes(query)
  );
}

/** the ids of the stories that have the search, in the order of the board, among those the filter lets through */
export function searchHits(
  goals: StoryboardGoal[],
  search: string,
  filter: StoryFilter,
  releases: StoryboardRelease[],
): string[] {
  if (search.trim() === '') {
    return [];
  }

  const hits: string[] = [];
  for (const goal of goals) {
    for (const column of goal.columns) {
      for (const story of column.stories) {
        if (matchesSearch(story, search) && matchesFilter(story, goal, column, filter, releases)) {
          hits.push(story.id);
        }
      }
    }
  }

  return hits;
}

export type TextPart = { text: string; match: boolean };

/** splits text into the parts that are the search and those that are not */
export function highlightParts(text: string, search: string): TextPart[] {
  const query = search.trim().toLowerCase();
  if (query === '' || text === '') {
    return [{ text, match: false }];
  }

  const lower = text.toLowerCase();
  const parts: TextPart[] = [];
  let from = 0;
  for (let at = lower.indexOf(query); at !== -1; at = lower.indexOf(query, from)) {
    if (at > from) {
      parts.push({ text: text.slice(from, at), match: false });
    }
    parts.push({ text: text.slice(at, at + query.length), match: true });
    from = at + query.length;
  }
  if (from < text.length) {
    parts.push({ text: text.slice(from), match: false });
  }

  return parts;
}
