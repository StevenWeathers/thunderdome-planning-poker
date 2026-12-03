import { afterEach, describe, expect, it } from 'vitest';
import {
  emptyRoadmapView,
  roadmapViewFromSettings,
  roadmapViewSettings,
  filterRoadmapItems,
  groupRoadmapItems,
  roadmapBucketOf,
  roadmapPeopleAndPriorities,
  roadmapProjects,
  roadmapViewFromAddress,
  writeRoadmapViewToAddress,
  type RoadmapGroupNames,
} from './roadmapView';
import type { RoadmapItem } from '../../types/roadmap';

const names: RoadmapGroupNames = {
  todo: 'To do',
  in_progress: 'In progress',
  done: 'Done',
  release: 'Release',
  restricted: 'Restricted',
  noPriority: 'No priority',
  unassigned: 'Unassigned',
  other: 'Other',
};

const item = (id: string, extra: Partial<RoadmapItem> = {}): RoadmapItem => ({
  id,
  kind: 'item',
  position: 1,
  projectId: 'p1',
  projectName: 'App',
  itemKey: `APP-${id}`,
  title: `Work ${id}`,
  startDate: '',
  endDate: '',
  statusCategory: 'todo',
  type: { name: 'Story', key: 'story', isGlobal: true, color: '' },
  archived: false,
  canEdit: true,
  restricted: false,
  ...extra,
});

const items = [
  item('1', { title: 'Login page', statusCategory: 'done' }),
  item('2', { projectId: 'p2', projectName: 'Billing', type: { name: 'Bug', key: 'bug', isGlobal: true, color: '' } }),
  item('3', { kind: 'release', itemKey: '', title: 'Launch', statusCategory: '', projectId: 'p1', type: undefined }),
  item('4', { restricted: true, projectId: undefined, projectName: undefined, type: undefined, title: 'Secret' }),
];

afterEach(() => {
  writeRoadmapViewToAddress(emptyRoadmapView());
});

describe('roadmap view in the address', () => {
  it('reads the values the address has, and no others', () => {
    expect(
      roadmapViewFromAddress('?q=login&status=done&kind=release&projectId=p1&group=project&display=calendar&other=1'),
    ).toEqual({
      search: 'login',
      status: 'done',
      kind: 'release',
      projectId: 'p1',
      priority: '',
      assignee: '',
      label: '',
      group: 'project',
      display: 'calendar',
    });
    expect(roadmapViewFromAddress('?status=nope&kind=nope&group=nope&display=nope')).toEqual(emptyRoadmapView());
  });

  it('writes the view, keeping what else the address says', () => {
    window.history.replaceState(null, '', `${window.location.pathname}?other=1`);

    writeRoadmapViewToAddress({ ...emptyRoadmapView(), search: 'login', group: 'status', display: 'calendar' });
    let query = new URLSearchParams(window.location.search);
    expect([query.get('q'), query.get('group'), query.get('display'), query.get('other')]).toEqual([
      'login',
      'status',
      'calendar',
      '1',
    ]);

    writeRoadmapViewToAddress(emptyRoadmapView());
    query = new URLSearchParams(window.location.search);
    expect([query.get('q'), query.get('group'), query.get('display'), query.get('other')]).toEqual([
      null,
      null,
      null,
      '1',
    ]);
  });
});

describe('filterRoadmapItems', () => {
  const ids = (view = {}) => filterRoadmapItems(items, { ...emptyRoadmapView(), ...view }).map(found => found.id);

  it('shows everything without filters', () => {
    expect(ids()).toEqual(['1', '2', '3', '4']);
  });

  it('finds text in the key or title, ignoring case', () => {
    expect(ids({ search: ' LOGIN ' })).toEqual(['1']);
    expect(ids({ search: 'app-2' })).toEqual(['2']);
  });

  it('filters by status, which leaves out releases', () => {
    expect(ids({ status: 'done' })).toEqual(['1']);
    expect(ids({ status: 'todo' })).toEqual(['2', '4']);
  });

  it('hides what is done with the not done status, keeping releases not yet released', () => {
    expect(ids({ status: 'open' })).toEqual(['2', '3', '4']);
    const released = [item('r', { kind: 'release', statusCategory: '', releasedAt: '2027-01-01T00:00:00Z' })];
    expect(filterRoadmapItems(released, { ...emptyRoadmapView(), status: 'open' })).toEqual([]);
  });

  it('filters by priority, assignee and label', () => {
    const lookup = (name: string) => ({ name, key: name, isGlobal: true, color: '' });
    const people = [
      item('a', { priority: lookup('High'), priorityLevel: 10, assignees: ['Amy', 'Bob'], labels: ['ui'] }),
      item('b', { priority: lookup('Low'), priorityLevel: 30, assignees: ['Bob'], labels: ['api', 'ui'] }),
      item('c'),
    ];
    const found = (view = {}) => filterRoadmapItems(people, { ...emptyRoadmapView(), ...view }).map(i => i.id);
    expect(found({ priority: 'Low' })).toEqual(['b']);
    expect(found({ assignee: 'Bob' })).toEqual(['a', 'b']);
    expect(found({ assignee: 'Amy', priority: 'Low' })).toEqual([]);
    expect(found({ label: 'api' })).toEqual(['b']);
    expect(found({ label: 'ui' })).toEqual(['a', 'b']);
    expect(roadmapPeopleAndPriorities(people)).toEqual({
      priorities: ['High', 'Low'],
      assignees: ['Amy', 'Bob'],
      labels: ['api', 'ui'],
    });
  });

  it('filters by kind and project', () => {
    expect(ids({ kind: 'release' })).toEqual(['3']);
    expect(ids({ projectId: 'p2' })).toEqual(['2']);
    expect(ids({ projectId: 'p1', kind: 'item' })).toEqual(['1']);
  });
});

describe('roadmapProjects', () => {
  it('lists the projects of the items by name, leaving out restricted ones', () => {
    expect(roadmapProjects(items)).toEqual([
      { id: 'p1', name: 'App' },
      { id: 'p2', name: 'Billing' },
    ]);
  });
});

describe('groupRoadmapItems', () => {
  const grouped = (grouping: Parameters<typeof groupRoadmapItems>[1]) =>
    groupRoadmapItems(items, grouping, names).map(group => [group.name, group.items.map(found => found.id)]);

  it('does not group by default', () => {
    expect(grouped('none')).toEqual([['', ['1', '2', '3', '4']]]);
  });

  it('groups by status in its order, with releases last', () => {
    expect(grouped('status')).toEqual([
      ['To do', ['2', '4']],
      ['Done', ['1']],
      ['Release', ['3']],
    ]);
  });

  it('groups by project, with the restricted ones apart', () => {
    expect(grouped('project')).toEqual([
      ['App', ['1', '3']],
      ['Billing', ['2']],
      ['Restricted', ['4']],
    ]);
  });

  it('groups by type', () => {
    expect(grouped('type')).toEqual([
      ['Bug', ['2']],
      ['Release', ['3']],
      ['Restricted', ['4']],
      ['Story', ['1']],
    ]);
  });

  it('groups by priority, the most urgent first and those with none last', () => {
    const lookup = (name: string) => ({ name, key: name, isGlobal: true, color: '' });
    const prioritized = [
      item('a', { priority: lookup('Low'), priorityLevel: 30 }),
      item('b'),
      item('c', { priority: lookup('High'), priorityLevel: 10 }),
      item('d', { priority: lookup('High'), priorityLevel: 10 }),
    ];
    expect(groupRoadmapItems(prioritized, 'priority', names).map(g => [g.name, g.items.map(i => i.id)])).toEqual([
      ['High', ['c', 'd']],
      ['Low', ['a']],
      ['No priority', ['b']],
    ]);
  });

  it('groups by the first assignee, with those of nobody apart', () => {
    const assigned = [
      item('a', { assignees: ['Zed', 'Amy'] }),
      item('b'),
      item('c', { assignees: ['Bob'] }),
      item('r', { kind: 'release' }),
    ];
    expect(groupRoadmapItems(assigned, 'assignee', names).map(g => [g.name, g.items.map(i => i.id)])).toEqual([
      ['Bob', ['c']],
      ['Release', ['r']],
      ['Unassigned', ['b']],
      ['Zed', ['a']],
    ]);
  });
});

describe('saved view settings', () => {
  it('holds what is not the default, and gives the view back', () => {
    const view = { ...emptyRoadmapView(), search: 'login', status: 'done' as const, display: 'calendar' as const };

    expect(roadmapViewSettings(view)).toEqual({ q: 'login', status: 'done', display: 'calendar' });
    expect(roadmapViewFromSettings(roadmapViewSettings(view))).toEqual(view);
    expect(roadmapViewSettings(emptyRoadmapView())).toEqual({});
    expect(roadmapViewFromSettings({ status: 'nope', group: 'project' })).toEqual({
      ...emptyRoadmapView(),
      group: 'project',
    });
  });
});

describe('roadmapBucketOf', () => {
  const bucket = (extra: Partial<RoadmapItem>) => roadmapBucketOf(item('x', extra), '2027-03-01');

  it('puts what is done or released in done', () => {
    expect(bucket({ statusCategory: 'done', startDate: '2027-06-01' })).toBe('done');
    expect(bucket({ kind: 'release', statusCategory: '', releasedAt: '2027-01-01T00:00:00Z' })).toBe('done');
  });

  it('puts what is under way, started or overdue in now', () => {
    expect(bucket({ statusCategory: 'in_progress', startDate: '2027-09-01' })).toBe('now');
    expect(bucket({ statusCategory: 'todo', startDate: '2027-03-01' })).toBe('now');
    expect(bucket({ statusCategory: 'todo', startDate: '', endDate: '2027-02-01' })).toBe('now');
  });

  it('puts what starts within sixty days in next, the rest and the undated in later', () => {
    expect(bucket({ statusCategory: 'todo', startDate: '2027-04-30' })).toBe('next');
    expect(bucket({ statusCategory: 'todo', startDate: '2027-05-01' })).toBe('later');
    expect(bucket({ statusCategory: 'todo', startDate: '', endDate: '' })).toBe('later');
  });
});
