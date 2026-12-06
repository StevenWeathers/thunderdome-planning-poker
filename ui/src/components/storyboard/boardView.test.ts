import { beforeEach, describe, expect, it } from 'vitest';

import { BoardView, ZOOM_MAX, ZOOM_MIN } from './boardView.svelte';
import type { StoryboardGoal } from '../../types/storyboard';

const goals = [
  {
    id: 'g1',
    name: 'Goal',
    sort_order: 'a',
    personas: [],
    columns: [
      { id: 'c1', name: 'One', sort_order: 'a', personas: [], stories: [{ id: 's1' }, { id: 's2' }] },
      { id: 'c2', name: 'Two', sort_order: 'b', personas: [], stories: [{ id: 's3' }] },
    ],
  },
] as unknown as StoryboardGoal[];

beforeEach(() => {
  window.localStorage.clear();
  window.history.replaceState(null, '', window.location.pathname);
});

describe('BoardView', () => {
  it('remembers the zoom, density and collapsed goals and columns of each storyboard', () => {
    const view = new BoardView('board-1');
    view.zoomOut();
    view.toggleCompact();
    view.toggleGoal('g1');
    view.toggleColumn('c2');

    const again = new BoardView('board-1');
    expect(again.scale).toBe(0.9);
    expect(again.compact).toBe(true);
    expect(again.isGoalCollapsed('g1')).toBe(true);
    expect(again.isColumnCollapsed('c2')).toBe(true);

    const other = new BoardView('board-2');
    expect(other.scale).toBe(1);
    expect(other.compact).toBe(false);
    expect(other.isGoalCollapsed('g1')).toBe(false);
  });

  it('keeps the zoom within its limits', () => {
    const view = new BoardView('board-1');
    for (let i = 0; i < 20; i++) view.zoomOut();
    expect(view.scale).toBe(ZOOM_MIN);
    for (let i = 0; i < 20; i++) view.zoomIn();
    expect(view.scale).toBe(ZOOM_MAX);
  });

  it('starts with the default view when what is saved can not be read', () => {
    window.localStorage.setItem('thunderdome.storyboard.view.board-1', '{not json');

    const view = new BoardView('board-1');

    expect(view.scale).toBe(1);
    expect(view.collapsedGoals).toEqual([]);
  });

  it('keeps the filter and search in the URL', () => {
    const view = new BoardView('board-1');
    view.setFilter({ ...view.filter, colors: ['red'] });
    view.setSearch('login');

    expect(window.location.search).toBe('?color=red&q=login');
    const again = new BoardView('board-1');
    expect(again.filter.colors).toEqual(['red']);
    expect(again.search).toBe('login');

    view.clearFilter();
    view.setSearch('');
    expect(window.location.search).toBe('');
  });

  it('hides the closed stories, or shows them again', () => {
    const view = new BoardView('board-1');

    view.toggleHideClosed();
    expect(view.filter.closed).toBe('open');
    expect(view.filtering).toBe(true);
    view.toggleHideClosed();
    expect(view.filter.closed).toBe('all');
  });

  it('selects and deselects stories for a bulk change', () => {
    const view = new BoardView();

    view.startSelecting();
    view.toggleSelected('s1');
    view.toggleSelected('s2');
    view.toggleSelected('s1');
    expect(view.selected).toEqual(['s2']);

    view.stopSelecting();
    expect(view.selecting).toBe(false);
    expect(view.selected).toEqual([]);
  });

  it('steps through the hits of a search, round to the other end', () => {
    const view = new BoardView();
    const hits = ['s1', 's3'];

    expect(view.stepHit(hits, 1)).toBe('s1');
    expect(view.stepHit(hits, 1)).toBe('s3');
    expect(view.stepHit(hits, 1)).toBe('s1');
    expect(view.stepHit(hits, -1)).toBe('s3');
    expect(view.stepHit([], 1)).toBeNull();
  });

  it('opens the goal and column of the story a search jumps to', () => {
    const view = new BoardView('board-1');
    view.toggleGoal('g1');
    view.toggleColumn('c2');

    view.reveal(goals, 's3');

    expect(view.isGoalCollapsed('g1')).toBe(false);
    expect(view.isColumnCollapsed('c2')).toBe(false);
  });
});
