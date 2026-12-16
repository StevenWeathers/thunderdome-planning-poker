import { describe, expect, it } from 'vitest';
import {
  initiativeHref,
  initiativeOwner,
  initiativePlanQuery,
  validPeriod,
  initiativeQuery,
  initiativeRoadmapLayout,
  initiativeScopeOf,
} from './initiativeScope';

import type { Initiative } from '../../types/initiative';

const initiative = (id: string, startDate: string, endDate: string, extra: Partial<Initiative> = {}): Initiative =>
  ({
    id,
    title: id,
    description: '',
    startDate,
    endDate,
    status: 'planned',
    workTotal: 0,
    workDone: 0,
    progress: 0,
    itemCount: 0,
    teamIds: [],
    scopeName: 'Core',
    teamId: 't1',
    ...extra,
  }) as Initiative;

describe('initiativeScope', () => {
  it('finds the page and API path of each owner', () => {
    expect(initiativeOwner({ teamId: 't1' }).route).toBe('/team/t1/initiatives');
    expect(initiativeOwner({ organizationId: 'o1' }).route).toBe('/organization/o1/initiatives');
    expect(initiativeOwner({ organizationId: 'o1', departmentId: 'd1' }).route).toBe(
      '/organization/o1/department/d1/initiatives',
    );
    expect(initiativeScopeOf({ departmentId: 'd1', organizationId: 'o1' })).toEqual({
      apiPrefix: '/api/organizations/o1/departments/d1',
      route: '/organization/o1/department/d1/initiatives',
    });
    expect(initiativeHref(initiative('i1', '2027-01-01', '2027-03-31'))).toBe('/team/t1/initiatives/i1');
    expect(
      initiativeHref(initiative('i2', '2027-01-01', '2027-03-31', { teamId: undefined, organizationId: 'o1' })),
    ).toBe('/organization/o1/initiatives/i2');
  });

  it('writes the filters as a query', () => {
    expect(initiativeQuery({ period: '', ownerId: '', status: '' })).toBe('');
    expect(initiativeQuery({ period: '2027-Q2', ownerId: 'u1', status: 'at_risk' })).toBe(
      '?periodFrom=2027-04-01&periodTo=2027-06-30&ownerId=u1&status=at_risk',
    );
    expect(initiativePlanQuery('2027-Q4')).toBe('?periodFrom=2027-10-01&periodTo=2027-12-31');
    expect(initiativePlanQuery('')).toBe('');
    expect(initiativePlanQuery('custom', { from: '2027-02-15', to: '2027-05-01' })).toBe(
      '?periodFrom=2027-02-15&periodTo=2027-05-01',
    );
    expect(initiativePlanQuery('custom', { from: '2027-05-02', to: '2027-05-01' })).toBe('');
    expect(initiativePlanQuery('custom', { from: '', to: '2027-05-01' })).toBe('');
    expect(initiativePlanQuery('custom')).toBe('');
    expect(validPeriod('2027-05-01', '2027-05-01')).toBe(true);
    expect(validPeriod('2027-05-02', '2027-05-01')).toBe(false);
  });

  it('lays initiatives out on one axis cut into months', () => {
    expect(initiativeRoadmapLayout([])).toEqual({ from: '', to: '', months: [], bars: [] });

    const layout = initiativeRoadmapLayout([
      initiative('a', '2027-01-01', '2027-01-31'),
      initiative('b', '2027-02-01', '2027-03-31'),
    ]);
    expect(layout.from).toBe('2027-01-01');
    expect(layout.to).toBe('2027-03-31');
    expect(layout.months.map(month => month.key)).toEqual(['2027-01', '2027-02', '2027-03']);
    // the axis runs from the first day of the first month to the end of the last, 90 days
    const [a, b] = layout.bars;
    expect(a.left).toBeCloseTo(0, 5);
    expect(a.width).toBeCloseTo((31 / 90) * 100, 5);
    expect(b.left).toBeCloseTo((31 / 90) * 100, 5);
    expect(b.left + b.width).toBeCloseTo(100, 5);
    expect(layout.months.reduce((sum, month) => sum + month.width, 0)).toBeCloseTo(100, 5);
  });
});
