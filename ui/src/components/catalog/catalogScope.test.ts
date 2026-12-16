import { describe, expect, it, vi } from 'vitest';
import {
  catalogLinkKinds,
  catalogOwner,
  catalogQuery,
  catalogRelatedHref,
  catalogServiceHref,
  loadCatalogTeams,
} from './catalogScope';
import { catalogErrorKey, linkKindKey } from './catalogLabels';

describe('catalogOwner', () => {
  it.each([
    [{ teamId: 't1' }, '/api/teams/t1', '/team/t1/services'],
    [{ teamId: 't1', organizationId: 'o1' }, '/api/organizations/o1/teams/t1', '/organization/o1/team/t1/services'],
    [
      { teamId: 't1', organizationId: 'o1', departmentId: 'd1' },
      '/api/organizations/o1/departments/d1/teams/t1',
      '/organization/o1/department/d1/team/t1/services',
    ],
    [
      { departmentId: 'd1', organizationId: 'o1' },
      '/api/organizations/o1/departments/d1',
      '/organization/o1/department/d1/services',
    ],
    [{ organizationId: 'o1' }, '/api/organizations/o1', '/organization/o1/services'],
  ])('finds the API and page of %j', (ids, apiPrefix, route) => {
    expect(catalogOwner(ids)).toMatchObject({ apiPrefix, route });
  });
});

describe('catalogQuery', () => {
  it('has only the filters that are set', () => {
    const none = { q: '', ownerTeamId: '', tier: '', lifecycle: '', label: '', unowned: false };

    expect(catalogQuery(none)).toBe('');
    expect(
      catalogQuery({ ...none, q: ' api ', tier: '2', lifecycle: 'production', label: 'edge', unowned: true }),
    ).toBe('?q=api&tier=2&lifecycle=production&label=edge&unowned=true');
  });
});

describe('catalogServiceHref', () => {
  it('is the page of the owner the service is in', () => {
    const base = { id: 's1' } as any;

    expect(catalogServiceHref({ ...base, teamId: 't1' })).toBe('/team/t1/services/s1');
    expect(catalogServiceHref({ ...base, departmentId: 'd1', organizationId: 'o1' })).toBe(
      '/organization/o1/department/d1/services/s1',
    );
    expect(catalogServiceHref({ ...base, organizationId: 'o1' })).toBe('/organization/o1/services/s1');
  });
});

describe('catalogRelatedHref', () => {
  it('is the page of what is linked, empty when it is not known', () => {
    expect(catalogRelatedHref('projects', { id: 'p1' })).toBe('/projects/p1');
    expect(catalogRelatedHref('items', { id: 'i1', projectId: 'p1' })).toBe('/projects/p1/items/i1');
    expect(catalogRelatedHref('releases', { id: 'r1', projectId: 'p1' })).toBe('/projects/p1/releases/r1');
    expect(catalogRelatedHref('wiki-pages', { id: 'w1', wikiOwner: '/team/t1' })).toBe('/team/t1/wiki/w1');
    expect(catalogRelatedHref('items', { id: 'i1' })).toBe('');
    expect(catalogRelatedHref('wiki-pages', { id: 'w1' })).toBe('');
  });
});

describe('loadCatalogTeams', () => {
  it('is the team itself for a team, the teams of a department or organization otherwise', async () => {
    const xfetch = vi.fn(() =>
      Promise.resolve({ json: () => Promise.resolve({ data: [{ id: 't1', name: 'Core', color: 'x' }] }) }),
    ) as any;

    expect(await loadCatalogTeams(xfetch, catalogOwner({ teamId: 't9' }), { id: 't9', name: 'Me' })).toEqual([
      { id: 't9', name: 'Me' },
    ]);
    expect(xfetch).not.toHaveBeenCalled();
    expect(await loadCatalogTeams(xfetch, catalogOwner({ organizationId: 'o1' }))).toEqual([
      { id: 't1', name: 'Core' },
    ]);
    expect(xfetch).toHaveBeenCalledWith('/api/organizations/o1/teams?limit=100');
  });
});

describe('catalogErrorKey', () => {
  it('says what went wrong when it is known', () => {
    expect(catalogErrorKey('CATALOG_SERVICE_EXISTS')).toBe('serviceExists');
    expect(catalogErrorKey('CATALOG_SERVICE_INVALID')).toBe('serviceInvalid');
    expect(catalogErrorKey('TEAM_SUBSCRIPTION_REQUIRED')).toBe('serviceSubscription');
    expect(catalogErrorKey('ORGANIZATION_SUBSCRIPTION_REQUIRED')).toBe('serviceSubscription');
    expect(catalogErrorKey('OTHER')).toBeNull();
  });
});

describe('link kinds', () => {
  it('are the ones the server takes, each with its own name', () => {
    expect(catalogLinkKinds).toEqual(['repository', 'dashboard', 'on_call', 'documentation', 'other']);
    expect(new Set(catalogLinkKinds.map(linkKindKey)).size).toBe(catalogLinkKinds.length);
  });
});
