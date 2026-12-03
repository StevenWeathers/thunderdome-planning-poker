import { describe, expect, it } from 'vitest';

import { blockerConflicts, roadmapItemProgress, roadmapProgress } from './roadmapPlan';

import type { RoadmapItem } from '../../types/roadmap';

const item = (id: string, values: Partial<RoadmapItem> = {}): RoadmapItem => ({
  id,
  kind: 'item',
  position: 1,
  itemKey: id,
  title: id,
  startDate: '',
  endDate: '',
  statusCategory: 'todo',
  archived: false,
  canEdit: true,
  restricted: false,
  ...values,
});

describe('roadmapItemProgress', () => {
  it('counts the work under an epic', () => {
    expect(roadmapItemProgress(item('a', { progress: { toDo: 2, inProgress: 1, done: 1 } }))).toEqual({
      done: 1,
      total: 4,
    });
  });

  it('is none for work without any under it', () => {
    expect(roadmapItemProgress(item('a'))).toBeNull();
    expect(roadmapItemProgress(item('a', { progress: { toDo: 0, inProgress: 0, done: 0 } }))).toBeNull();
  });
});

describe('roadmapProgress', () => {
  it('counts work items that are done, leaving out releases and archived ones', () => {
    const items = [
      item('a', { statusCategory: 'done' }),
      item('b'),
      item('c', { statusCategory: 'done', archived: true }),
      item('r', { kind: 'release', statusCategory: '' }),
    ];

    expect(roadmapProgress(items)).toEqual({ done: 1, total: 2 });
  });
});

describe('blockerConflicts', () => {
  it('finds blockers that end after the blocked work starts', () => {
    const blocker = item('a', { startDate: '2027-01-01', endDate: '2027-02-10' });
    const blocked = item('b', { startDate: '2027-02-01', endDate: '2027-03-01', blockedBy: ['a'] });

    expect(blockerConflicts([blocker, blocked]).get('b')).toEqual([blocker]);
  });

  it('is fine when the blocker ends first, or is done, or a date is missing', () => {
    const early = item('a', { endDate: '2027-01-31' });
    const done = item('b', { endDate: '2027-04-01', statusCategory: 'done' });
    const undated = item('c');
    const blocked = item('d', { startDate: '2027-02-01', blockedBy: ['a', 'b', 'c'] });
    const noStart = item('e', { blockedBy: ['a'] });

    expect(blockerConflicts([early, done, undated, blocked, noStart]).size).toBe(0);
  });
});
