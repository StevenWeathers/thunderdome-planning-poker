import { getContext, setContext } from 'svelte';

import { releaseRows } from './releases';
import type { ReleaseRow } from './releases';
import { emptyFilter, filterQuery, matchesFilter, parseFilterQuery, isFiltering } from './filters';
import type { StoryFilter } from './filters';
import type { StoryboardColumn, StoryboardGoal, StoryboardRelease, StoryboardStory } from '../../types/storyboard';

export const ZOOM_MIN = 0.6;
export const ZOOM_MAX = 1.5;
const ZOOM_STEP = 0.1;

const storageKey = (storyboardId: string) => `thunderdome.storyboard.view.${storyboardId}`;

type SavedView = {
  scale: number;
  compact: boolean;
  swimlanes: boolean;
  collapsedGoals: string[];
  collapsedColumns: string[];
};

const strings = (value: unknown): string[] =>
  Array.isArray(value) ? value.filter((item): item is string => typeof item === 'string') : [];

/**
 * How a person looks at a storyboard: the zoom, collapsed goals and columns, the density of the cards and the
 * release swimlanes stay on their device, the filter and search are in the URL so they can be shared, and a selection is for the moment.
 */
export class BoardView {
  filter: StoryFilter = $state(emptyFilter());
  search = $state('');
  scale = $state(1);
  compact = $state(false);
  /** the Goals view splits its columns into a row for each release */
  swimlanes = $state(false);
  collapsedGoals: string[] = $state([]);
  collapsedColumns: string[] = $state([]);
  selecting = $state(false);
  selected: string[] = $state([]);
  /** a story to open as soon as the column or lane that holds it shows, as when a link to it is followed */
  openStoryId: string | null = $state(null);
  /** the story the search jumped to */
  activeHit: string | null = $state(null);
  /** the dots each story got, while the columns are shown by them instead of by the order they were saved in */
  sortVotes: Record<string, number> | null = $state(null);
  /** the story the pointer or the focus is on, whose dependencies the others show */
  hovered: string | null = $state(null);

  private storyboardId: string;
  /** the releases of the storyboard being viewed */
  readonly releases: () => StoryboardRelease[];

  constructor(storyboardId = '', releases: () => StoryboardRelease[] = () => []) {
    this.storyboardId = storyboardId;
    this.releases = releases;
    this.load();
  }

  private load() {
    if (typeof window === 'undefined') {
      return;
    }

    const { filter, search } = parseFilterQuery(window.location.search);
    this.filter = filter;
    this.search = search;

    if (this.storyboardId === '') {
      return;
    }
    try {
      const saved = JSON.parse(
        window.localStorage.getItem(storageKey(this.storyboardId)) ?? '{}',
      ) as Partial<SavedView>;
      if (typeof saved.scale === 'number') {
        this.scale = Math.min(Math.max(saved.scale, ZOOM_MIN), ZOOM_MAX);
      }
      this.compact = saved.compact === true;
      this.swimlanes = saved.swimlanes === true;
      this.collapsedGoals = strings(saved.collapsedGoals);
      this.collapsedColumns = strings(saved.collapsedColumns);
    } catch {
      // a view that can't be read is the default one
    }
  }

  private save() {
    if (this.storyboardId === '') {
      return;
    }
    const saved: SavedView = {
      scale: this.scale,
      compact: this.compact,
      swimlanes: this.swimlanes,
      collapsedGoals: $state.snapshot(this.collapsedGoals),
      collapsedColumns: $state.snapshot(this.collapsedColumns),
    };
    try {
      window.localStorage.setItem(storageKey(this.storyboardId), JSON.stringify(saved));
    } catch {
      // storage that is full or blocked only means the view isn't remembered
    }
  }

  private writeUrl() {
    if (typeof window === 'undefined' || this.storyboardId === '') {
      return;
    }
    const query = filterQuery(this.filter, this.search, window.location.search);
    const url = `${window.location.pathname}${query ? `?${query}` : ''}${window.location.hash}`;
    window.history.replaceState(window.history.state, '', url);
  }

  get filtering(): boolean {
    return isFiltering(this.filter);
  }

  setFilter(filter: StoryFilter) {
    this.filter = filter;
    this.writeUrl();
  }

  clearFilter() {
    this.setFilter(emptyFilter());
  }

  setSearch(search: string) {
    this.search = search;
    this.activeHit = null;
    this.writeUrl();
  }

  /** hides the closed stories, or shows them again */
  toggleHideClosed() {
    this.setFilter({ ...this.filter, closed: this.filter.closed === 'open' ? 'all' : 'open' });
  }

  zoomIn() {
    this.scale = Math.min(Math.round((this.scale + ZOOM_STEP) * 10) / 10, ZOOM_MAX);
    this.save();
  }

  zoomOut() {
    this.scale = Math.max(Math.round((this.scale - ZOOM_STEP) * 10) / 10, ZOOM_MIN);
    this.save();
  }

  toggleCompact() {
    this.compact = !this.compact;
    this.save();
  }

  toggleSwimlanes() {
    this.swimlanes = !this.swimlanes;
    this.save();
  }

  /** the release rows of the Goals view, none while it isn't split or there is no release to split it by */
  get swimlaneRows(): ReleaseRow[] {
    const releases = this.releases();
    return this.swimlanes && releases.length > 0 ? releaseRows(releases) : [];
  }

  isGoalCollapsed(goalId: string) {
    return this.collapsedGoals.includes(goalId);
  }

  toggleGoal(goalId: string) {
    this.collapsedGoals = this.isGoalCollapsed(goalId)
      ? this.collapsedGoals.filter(id => id !== goalId)
      : [...this.collapsedGoals, goalId];
    this.save();
  }

  isColumnCollapsed(columnId: string) {
    return this.collapsedColumns.includes(columnId);
  }

  toggleColumn(columnId: string) {
    this.collapsedColumns = this.isColumnCollapsed(columnId)
      ? this.collapsedColumns.filter(id => id !== columnId)
      : [...this.collapsedColumns, columnId];
    this.save();
  }

  /** the stories of a column the filter lets through, the column's own list when nothing is filtered or sorted */
  visibleStories(goal: StoryboardGoal, column: StoryboardColumn): StoryboardStory[] {
    const shown = this.filtering
      ? column.stories.filter(story => matchesFilter(story, goal, column, this.filter, this.releases()))
      : column.stories;
    const votes = this.sortVotes;
    if (!votes) {
      return shown;
    }

    // the most dots first, and the saved order among those with as many
    return [...shown].sort((a, b) => (votes[b.id] ?? 0) - (votes[a.id] ?? 0));
  }

  startSelecting() {
    this.selecting = true;
    this.selected = [];
  }

  stopSelecting() {
    this.selecting = false;
    this.selected = [];
  }

  toggleSelected(storyId: string) {
    this.selected = this.selected.includes(storyId)
      ? this.selected.filter(id => id !== storyId)
      : [...this.selected, storyId];
  }

  selectStories(storyIds: string[]) {
    this.selected = storyIds;
  }

  /** opens the goal and column of a story, which a jump to it would otherwise land in unseen */
  reveal(goals: StoryboardGoal[], storyId: string) {
    for (const goal of goals) {
      for (const column of goal.columns) {
        if (column.stories.some(story => story.id === storyId)) {
          let changed = false;
          if (this.isGoalCollapsed(goal.id)) {
            this.collapsedGoals = this.collapsedGoals.filter(id => id !== goal.id);
            changed = true;
          }
          if (this.isColumnCollapsed(column.id)) {
            this.collapsedColumns = this.collapsedColumns.filter(id => id !== column.id);
            changed = true;
          }
          if (changed) {
            this.save();
          }
          return;
        }
      }
    }
  }

  /** moves to the next or previous hit of the search, round to the other end, and returns it */
  stepHit(hits: string[], direction: 1 | -1): string | null {
    if (hits.length === 0) {
      this.activeHit = null;
      return null;
    }
    const at = this.activeHit ? hits.indexOf(this.activeHit) : -1;
    const next = at === -1 ? (direction === 1 ? 0 : hits.length - 1) : (at + direction + hits.length) % hits.length;
    this.activeHit = hits[next];

    return this.activeHit;
  }
}

const key = Symbol('storyboardBoardView');

export function provideBoardView(view: BoardView) {
  setContext(key, view);
}

/** the view of the storyboard above, or a plain one where a component stands alone */
export function useBoardView(): BoardView {
  return getContext<BoardView | undefined>(key) ?? new BoardView();
}
