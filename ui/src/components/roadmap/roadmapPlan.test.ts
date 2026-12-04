import { describe, expect, it } from 'vitest';

import {
  blockerConflicts,
  moveRoadmapItem,
  roadmapCsv,
  roadmapItemProgress,
  roadmapLiveProjects,
  roadmapProgress,
} from './roadmapPlan';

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

describe('roadmapCsv', () => {
  const labels = {
    key: 'Key',
    title: 'Title',
    type: 'Type',
    release: 'Release',
    project: 'Project',
    status: 'Status',
    start: 'Start',
    end: 'End',
    progress: 'Progress',
    blockedBy: 'Blocked by',
    categories: { todo: 'To do', in_progress: 'In progress', done: 'Done' },
  };

  it('has a line for each item, with what blocks it and how far it is', () => {
    const blocker = item('p', { itemKey: 'APP-1', title: 'Backend, API', projectName: 'App', statusCategory: 'done' });
    const blocked = item('q', {
      itemKey: 'APP-2',
      title: 'Frontend',
      projectName: 'App',
      startDate: '2027-02-01',
      endDate: '2027-03-01',
      blockedBy: ['p'],
      progress: { toDo: 1, inProgress: 0, done: 3 },
    });
    const release = item('r', { kind: 'release', itemKey: '', title: 'v1', statusCategory: '' });

    expect(roadmapCsv([blocker, blocked, release], labels).split('\r\n')).toEqual([
      'Key,Title,Type,Project,Status,Start,End,Progress,Blocked by',
      'APP-1,"Backend, API",,App,Done,,,,',
      'APP-2,Frontend,,App,To do,2027-02-01,2027-03-01,3/4,APP-1',
      ',v1,Release,,,,,,',
      '',
    ]);
  });

  it('keeps a title from running as a formula and gives restricted work no project', () => {
    const restricted = item('a', { title: '=HYPERLINK("x")', restricted: true });

    expect(roadmapCsv([restricted], labels).split('\r\n')[1]).toBe('a,"\'=HYPERLINK(""x"")",,,To do,,,,');
  });
});

describe('moveRoadmapItem', () => {
  const items = [item('a'), item('b'), item('c'), item('d')];

  it('swaps an item with the one next to it', () => {
    expect(moveRoadmapItem(items, items, 'b', -1)).toEqual(['b', 'a', 'c', 'd']);
    expect(moveRoadmapItem(items, items, 'b', 1)).toEqual(['a', 'c', 'b', 'd']);
  });

  it('has nowhere to go past the ends, or when it is not shown', () => {
    expect(moveRoadmapItem(items, items, 'a', -1)).toBeNull();
    expect(moveRoadmapItem(items, items, 'd', 1)).toBeNull();
    expect(moveRoadmapItem(items, [items[0]], 'c', 1)).toBeNull();
  });

  it('moves past the next one that is shown, keeping what is hidden where it is', () => {
    const shown = [items[0], items[2]];

    expect(moveRoadmapItem(items, shown, 'a', 1)).toEqual(['c', 'b', 'a', 'd']);
  });
});

describe('roadmapLiveProjects', () => {
  it('lists each project once, with the roadmap own, and not those it cannot open', () => {
    const items = [
      item('a', { projectId: 'p2' }),
      item('b', { projectId: 'p1' }),
      item('c', { projectId: 'p2' }),
      item('d', { restricted: true }),
    ];

    expect(roadmapLiveProjects(items, 'p3')).toEqual(['p1', 'p2', 'p3']);
    expect(roadmapLiveProjects([])).toEqual([]);
  });

  it('is limited', () => {
    const many = Array.from({ length: 15 }, (_, index) =>
      item(`i${index}`, { projectId: `p${String(index).padStart(2, '0')}` }),
    );

    expect(roadmapLiveProjects(many)).toHaveLength(10);
  });
});
