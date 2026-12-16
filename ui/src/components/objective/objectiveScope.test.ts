import { describe, expect, it } from 'vitest';
import {
  currentQuarter,
  formatValue,
  objectiveHref,
  objectiveOwner,
  objectiveQuery,
  objectiveRelatedHref,
  objectiveScopeOf,
  objectiveTree,
  percent,
  periodQuarter,
  quarterOptions,
  quarterRange,
} from './objectiveScope';
import { objectiveErrorKey, sourceKey, statusBar, statusColor, statusKey } from './objectiveLabels';

import type { Objective } from '../../types/objective';

const objective = (id: string, extra: Partial<Objective> = {}): Objective => ({
  id,
  title: id,
  description: '',
  periodKind: 'quarter',
  periodStart: '2027-01-01',
  periodEnd: '2027-03-31',
  status: 'on_track',
  statusNote: '',
  progress: 0,
  scopeName: 'Core',
  keyResultCount: 0,
  childCount: 0,
  context: false,
  createdAt: '',
  updatedAt: '',
  ...extra,
});

describe('objectiveOwner', () => {
  it.each([
    [{ teamId: 't1' }, '/api/teams/t1', '/team/t1/objectives'],
    [{ teamId: 't1', organizationId: 'o1' }, '/api/organizations/o1/teams/t1', '/organization/o1/team/t1/objectives'],
    [
      { teamId: 't1', organizationId: 'o1', departmentId: 'd1' },
      '/api/organizations/o1/departments/d1/teams/t1',
      '/organization/o1/department/d1/team/t1/objectives',
    ],
    [
      { departmentId: 'd1', organizationId: 'o1' },
      '/api/organizations/o1/departments/d1',
      '/organization/o1/department/d1/objectives',
    ],
    [{ organizationId: 'o1' }, '/api/organizations/o1', '/organization/o1/objectives'],
  ])('finds the API and page of %j', (ids, apiPrefix, route) => {
    expect(objectiveOwner(ids)).toMatchObject({ apiPrefix, route });
  });
});

describe('where an objective is', () => {
  it('is by the scope that owns it, whichever page lists it', () => {
    expect(objectiveScopeOf({ teamId: 't1' })).toEqual({ apiPrefix: '/api/teams/t1', route: '/team/t1/objectives' });
    expect(objectiveScopeOf({ departmentId: 'd1', organizationId: 'o1' })).toEqual({
      apiPrefix: '/api/organizations/o1/departments/d1',
      route: '/organization/o1/department/d1/objectives',
    });
    expect(objectiveScopeOf({ organizationId: 'o1' })).toEqual({
      apiPrefix: '/api/organizations/o1',
      route: '/organization/o1/objectives',
    });
    expect(objectiveHref(objective('a', { teamId: 't1' }))).toBe('/team/t1/objectives/a');
    expect(objectiveHref(objective('b', { organizationId: 'o1' }))).toBe('/organization/o1/objectives/b');
  });

  it('links to the work or release a key result counts', () => {
    expect(objectiveRelatedHref('items', { id: 'i1', projectId: 'p1' })).toBe('/projects/p1/items/i1');
    expect(objectiveRelatedHref('epics', { id: 'i1', projectId: 'p1' })).toBe('/projects/p1/items/i1');
    expect(objectiveRelatedHref('releases', { id: 'r1', projectId: 'p1' })).toBe('/projects/p1/releases/r1');
    expect(objectiveRelatedHref('items', { id: 'i1' })).toBe('');
    expect(objectiveRelatedHref('initiatives', { id: 'n1', teamId: 't1' })).toBe('/team/t1/initiatives/n1');
    expect(objectiveRelatedHref('initiatives', { id: 'n1', departmentId: 'd1', organizationId: 'o1' })).toBe(
      '/organization/o1/department/d1/initiatives/n1',
    );
    expect(objectiveRelatedHref('initiatives', { id: 'n1', organizationId: 'o1' })).toBe(
      '/organization/o1/initiatives/n1',
    );
    expect(objectiveRelatedHref('initiatives', { id: 'n1' })).toBe('');
  });
});

describe('quarters', () => {
  it('are the first to the last day', () => {
    expect(quarterRange('2027-Q1')).toEqual({ from: '2027-01-01', to: '2027-03-31' });
    expect(quarterRange('2027-Q2')).toEqual({ from: '2027-04-01', to: '2027-06-30' });
    expect(quarterRange('2027-Q3')).toEqual({ from: '2027-07-01', to: '2027-09-30' });
    expect(quarterRange('2027-Q4')).toEqual({ from: '2027-10-01', to: '2027-12-31' });
    expect(quarterRange('2028-Q1')).toEqual({ from: '2028-01-01', to: '2028-03-31' });
  });

  it('are none when not named as one', () => {
    expect(quarterRange('')).toBeNull();
    expect(quarterRange('2027-Q5')).toBeNull();
    expect(quarterRange('soon')).toBeNull();
  });

  it('are found from the dates of a period', () => {
    expect(periodQuarter('2027-04-01', '2027-06-30')).toBe('2027-Q2');
    expect(periodQuarter('2027-04-01', '2027-05-30')).toBe('');
    expect(periodQuarter('2027-02-01', '2027-04-30')).toBe('');
  });

  it('are offered around a day', () => {
    const options = quarterOptions(new Date(2027, 5, 10));
    expect(options).toHaveLength(12);
    expect(options[0]).toBe('2026-Q1');
    expect(options[11]).toBe('2028-Q4');
    expect(currentQuarter(new Date(2027, 5, 10))).toBe('2027-Q2');
    expect(currentQuarter(new Date(2027, 0, 1))).toBe('2027-Q1');
    expect(currentQuarter(new Date(2027, 11, 31))).toBe('2027-Q4');
  });
});

describe('objectiveQuery', () => {
  it('has only the filters that are set', () => {
    const none = { period: '', ownerId: '', teamId: '', status: '' };

    expect(objectiveQuery(none)).toBe('');
    expect(objectiveQuery({ period: '2027-Q2', ownerId: 'u1', teamId: 't1', status: 'at_risk' })).toBe(
      '?periodFrom=2027-04-01&periodTo=2027-06-30&ownerId=u1&teamIdFilter=t1&status=at_risk',
    );
  });
});

describe('objectiveTree', () => {
  it('puts each objective under the one it rolls up to', () => {
    const tree = objectiveTree([
      objective('company'),
      objective('division', { parentId: 'company' }),
      objective('squad', { parentId: 'division' }),
      objective('other', { parentId: 'company' }),
    ]);

    expect(tree.map(node => node.objective.id)).toEqual(['company']);
    expect(tree[0].children.map(node => node.objective.id)).toEqual(['division', 'other']);
    expect(tree[0].children[0].children.map(node => node.objective.id)).toEqual(['squad']);
  });

  it('makes a root of one whose parent is not listed', () => {
    const tree = objectiveTree([objective('squad', { parentId: 'hidden' }), objective('solo')]);

    expect(tree.map(node => node.objective.id)).toEqual(['squad', 'solo']);
  });

  it('does not loop on objectives that roll up to each other', () => {
    const tree = objectiveTree([objective('a', { parentId: 'b' }), objective('b', { parentId: 'a' })]);

    expect(tree).toHaveLength(2);
  });
});

describe('numbers', () => {
  it('are whole percentages kept between none and all', () => {
    expect(percent(0.456)).toBe(46);
    expect(percent(1.4)).toBe(100);
    expect(percent(-1)).toBe(0);
  });

  it('are written without float noise', () => {
    expect(formatValue(0.1 + 0.2)).toBe('0.3');
    expect(formatValue(12)).toBe('12');
    expect(formatValue(33.3333)).toBe('33.33');
  });
});

describe('labels', () => {
  it('name the statuses and sources', () => {
    expect(statusKey('at_risk')).toBe('objectiveStatusAtRisk');
    expect(sourceKey('epics')).toBe('keyResultSourceEpics');
    expect(sourceKey('initiatives')).toBe('keyResultSourceInitiatives');
    expect(statusColor('on_track')).toBe('green');
    expect(statusColor('at_risk')).toBe('yellow');
    expect(statusColor('off_track')).toBe('red');
    expect(statusBar('at_risk')).toBe('bg-yellow-500');
  });

  it('name the problems the API reports', () => {
    expect(objectiveErrorKey('OBJECTIVE_INVALID')).toBe('objectiveInvalid');
    expect(objectiveErrorKey('OBJECTIVE_FORBIDDEN')).toBe('objectiveForbidden');
    expect(objectiveErrorKey('OBJECTIVE_KEY_RESULTS_FULL')).toBe('objectiveKeyResultsFull');
    expect(objectiveErrorKey('TEAM_SUBSCRIPTION_REQUIRED')).toBe('objectiveSubscription');
    expect(objectiveErrorKey('SOMETHING')).toBeNull();
  });
});
