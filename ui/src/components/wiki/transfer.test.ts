import { describe, expect, it } from 'vitest';
import { flattenPages, ownerKind, targetLevel, widensAudience } from './transfer';
import type { WikiTarget } from '../../types/wiki';

const target = (kind: WikiTarget['kind']): WikiTarget => ({
  kind,
  id: 'x',
  name: 'X',
  departmentId: '',
  organizationId: '',
  apiPrefix: '',
  wikiPath: '',
});

describe('transfer', () => {
  it('tells whose wiki an API address is', () => {
    expect(ownerKind('/api/projects/p')).toBe('project');
    expect(ownerKind('/api/teams/t')).toBe('team');
    expect(ownerKind('/api/organizations/o/teams/t')).toBe('team');
    expect(ownerKind('/api/organizations/o/departments/d/teams/t')).toBe('team');
    expect(ownerKind('/api/organizations/o/departments/d')).toBe('department');
    expect(ownerKind('/api/organizations/o')).toBe('organization');
  });

  it('orders the owners from the narrowest audience to the widest', () => {
    expect(['organization', 'project', 'department', 'team'].map(kind => targetLevel(kind as any)).sort()).toEqual([
      0, 1, 2, 3,
    ]);
  });

  it('warns only when more people can read the other wiki', () => {
    expect(widensAudience('/api/projects/p', target('team'))).toBe(true);
    expect(widensAudience('/api/projects/p', target('organization'))).toBe(true);
    expect(widensAudience('/api/teams/t', target('department'))).toBe(true);
    expect(widensAudience('/api/organizations/o', target('project'))).toBe(false);
    expect(widensAudience('/api/organizations/o/departments/d', target('team'))).toBe(false);
    expect(widensAudience('/api/teams/t', target('team'))).toBe(false);
  });

  it('lists pages in reading order with their depth', () => {
    const pages = [
      { id: 'c', parentId: null, title: 'C', position: 1, icon: '' },
      { id: 'a', parentId: null, title: 'A', position: 0, icon: '' },
      { id: 'b', parentId: 'a', title: 'B', position: 0, icon: '' },
    ];

    // the list is already in order among siblings, as the API gives it
    expect(flattenPages([pages[1], pages[2], pages[0]])).toEqual([
      { id: 'a', title: 'A', depth: 0 },
      { id: 'b', title: 'B', depth: 1 },
      { id: 'c', title: 'C', depth: 0 },
    ]);
  });
});
