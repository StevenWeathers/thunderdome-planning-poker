import { describe, expect, it } from 'vitest';

import {
  criteriaProgress,
  dueState,
  hasBadges,
  mergeAssignees,
  openDependencies,
  relationOf,
  scheduleConflicts,
  storiesById,
  storyRefs,
  labelColorClass,
  labelColors,
} from './storyData';
import type { StoryboardGoal, StoryboardRelease, StoryboardStory } from '../../types/storyboard';

const story = (id: string, extra: Partial<StoryboardStory> = {}): StoryboardStory =>
  ({ id, name: id, closed: false, notes: [], ...extra }) as StoryboardStory;

const releases: StoryboardRelease[] = [
  { id: 'r1', name: 'One', description: '', targetDate: '', sortOrder: 'a' },
  { id: 'r2', name: 'Two', description: '', targetDate: '', sortOrder: 'b' },
];

describe('story data', () => {
  it('counts the criteria that are done', () => {
    expect(criteriaProgress(story('a'))).toEqual({ done: 0, total: 0 });
    expect(
      criteriaProgress(
        story('a', {
          criteria: [
            { id: '1', text: 'x', done: true },
            { id: '2', text: 'y', done: false },
          ],
        }),
      ),
    ).toEqual({ done: 1, total: 2 });
  });

  it('judges a due date from the day it is', () => {
    const today = new Date(2027, 2, 10);

    expect(dueState('2027-03-09', false, today)).toBe('overdue');
    expect(dueState('2027-03-10', false, today)).toBe('soon');
    expect(dueState('2027-03-12', false, today)).toBe('soon');
    expect(dueState('2027-03-13', false, today)).toBe('later');
    // a done story is never late
    expect(dueState('2027-03-01', true, today)).toBe('done');
  });

  it('lists the users of the board and then of the project once each', () => {
    const user = (id: string) => ({ id, name: id }) as never;

    expect(mergeAssignees([user('a'), user('b')], [user('b'), user('c')]).map(entry => entry.id)).toEqual([
      'a',
      'b',
      'c',
    ]);
  });

  it('lists only the dependencies that are not done', () => {
    const map = new Map([
      ['b', story('b')],
      ['c', story('c', { closed: true })],
    ]);

    expect(openDependencies(story('a', { depends_on: ['b', 'c', 'gone'] }), map).map(entry => entry.id)).toEqual(['b']);
  });

  it('warns about a story scheduled before what it waits on', () => {
    const map = new Map([
      ['early', story('early', { release_id: 'r1' })],
      ['late', story('late', { release_id: 'r2' })],
      ['loose', story('loose')],
      ['done', story('done', { release_id: 'r2', closed: true })],
    ]);

    const conflicts = (dependsOn: string[], releaseId: string | null) =>
      scheduleConflicts(story('s', { release_id: releaseId, depends_on: dependsOn }), map, releases).map(
        entry => entry.id,
      );

    expect(conflicts(['late'], 'r1')).toEqual(['late']);
    // a story that isn't scheduled yet is not in conflict with anything
    expect(conflicts(['late'], null)).toEqual([]);
    expect(conflicts(['early'], 'r2')).toEqual([]);
    expect(conflicts(['early'], 'r1')).toEqual([]);
    // what isn't scheduled comes after every release
    expect(conflicts(['loose'], 'r2')).toEqual(['loose']);
    expect(conflicts(['done'], 'r1')).toEqual([]);
  });

  it('relates a hovered story to the ones it waits on and holds up', () => {
    const a = story('a', { depends_on: ['b'] });
    const b = story('b');
    const c = story('c', { depends_on: ['a'] });

    expect(relationOf(a, a)).toBe('self');
    expect(relationOf(a, b)).toBe('blocks');
    expect(relationOf(a, c)).toBe('waits-on');
    expect(relationOf(b, c)).toBeNull();
    expect(relationOf(undefined, a)).toBeNull();
  });

  it('indexes the stories of the goals', () => {
    const goals = [
      {
        id: 'g',
        name: 'Goal',
        columns: [{ id: 'c', name: 'Column', stories: [story('a'), story('b', { closed: true })] }],
      },
    ] as unknown as StoryboardGoal[];

    expect([...storiesById(goals).keys()]).toEqual(['a', 'b']);
    expect(storyRefs(goals)).toEqual([
      { id: 'a', name: 'a', goal: 'Goal', column: 'Column', closed: false },
      { id: 'b', name: 'b', goal: 'Goal', column: 'Column', closed: true },
    ]);
  });

  it('shows a card badges only for what a story has', () => {
    expect(hasBadges(story('a'))).toBe(false);
    expect(hasBadges(story('a', { assignee_id: 'u' }))).toBe(true);
    expect(hasBadges(story('a', { attachment_count: 2 }))).toBe(true);
    expect(hasBadges(story('a', { depends_on: ['b'] }))).toBe(true);
  });

  it('falls back to gray for a color that is not in the palette', () => {
    expect(labelColorClass('red')).toBe(labelColors.red);
    expect(labelColorClass('chartreuse')).toBe(labelColors.gray);
  });
});
