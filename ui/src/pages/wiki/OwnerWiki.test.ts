import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import OwnerWiki from './OwnerWiki.svelte';
import { loadWikiOwner, wikiOwner } from '../../components/wiki/wikiOwner';
import { user } from '../../stores';

const ok = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) } as Response);

describe('wikiOwner', () => {
  it.each([
    [{ teamId: 't' }, '/api/teams/t', '/team/t/wiki', '/api/teams/t'],
    [
      { organizationId: 'o', teamId: 't' },
      '/api/organizations/o/teams/t',
      '/organization/o/team/t/wiki',
      '/api/teams/t',
    ],
    [
      { organizationId: 'o', departmentId: 'd', teamId: 't' },
      '/api/organizations/o/departments/d/teams/t',
      '/organization/o/department/d/team/t/wiki',
      '/api/teams/t',
    ],
    [
      { organizationId: 'o', departmentId: 'd' },
      '/api/organizations/o/departments/d',
      '/organization/o/department/d/wiki',
      '/api/organizations/o/departments/d',
    ],
    [{ organizationId: 'o' }, '/api/organizations/o', '/organization/o/wiki', '/api/organizations/o'],
  ])('finds the wiki of %j', (ids, apiPrefix, basePath, imagePrefix) => {
    expect(wikiOwner(ids)).toMatchObject({ apiPrefix, basePath, imagePrefix });
  });
});

describe('loadWikiOwner', () => {
  const team = (roles: Record<string, string>) => ({ team: { name: 'Core' }, ...roles });
  const department = (roles: Record<string, string>) => ({ department: { name: 'Design' }, ...roles });
  const organization = (role: string) => ({ organization: { name: 'Acme' }, role });

  it.each([
    ['a team member', { teamId: 't' }, team({ teamRole: 'MEMBER' }), true, false],
    ['a team viewer', { teamId: 't' }, team({ teamRole: 'VIEWER', organizationRole: 'MEMBER' }), false, false],
    ['a team admin', { teamId: 't' }, team({ teamRole: 'ADMIN' }), true, true],
    ["a team's department admin", { teamId: 't' }, team({ teamRole: 'VIEWER', departmentRole: 'ADMIN' }), true, true],
    ['a department member', { departmentId: 'd' }, department({ departmentRole: 'MEMBER' }), true, false],
    [
      'a department viewer',
      { departmentId: 'd' },
      department({ departmentRole: 'VIEWER', organizationRole: 'MEMBER' }),
      false,
      false,
    ],
    ['an organization member', { organizationId: 'o' }, organization('MEMBER'), true, false],
    ['an organization viewer', { organizationId: 'o' }, organization('VIEWER'), false, false],
    ['an organization admin', { organizationId: 'o' }, organization('ADMIN'), true, true],
  ])('knows what %s may do', async (_who, ids, data, canWrite, isAdmin) => {
    const info = await loadWikiOwner((() => ok(data)) as any, wikiOwner(ids), false);

    expect(info).toMatchObject({ canWrite, isAdmin });
  });

  it('lets a global admin do anything', async () => {
    const info = await loadWikiOwner(
      (() => ok(organization('VIEWER'))) as any,
      wikiOwner({ organizationId: 'o' }),
      true,
    );

    expect(info).toEqual({ name: 'Acme', canWrite: true, isAdmin: true });
  });
});

describe('OwnerWiki', () => {
  beforeEach(() => {
    user.create({ id: 'u1', name: 'Sam', rank: 'REGISTERED' } as any);
  });

  it("shows the team's wiki under its name", async () => {
    const xfetch = vi.fn((path: string) =>
      path.endsWith('/wiki-favorites') || path.endsWith('/wiki/recent')
        ? ok([])
        : path.endsWith('/wiki/home')
          ? ok({ homePageId: '', pinnedIds: [] })
          : path === '/api/teams/t1'
            ? ok({ team: { name: 'Core' }, teamRole: 'MEMBER' })
            : ok([{ id: 'a', parentId: null, title: 'Handbook', position: 0 }]),
    );
    render(OwnerWiki, {
      xfetch: xfetch as any,
      router: { route: vi.fn() },
      notifications: { danger: vi.fn(), success: vi.fn() } as any,
      teamId: 't1',
    });

    await expect.element(page.getByRole('heading', { level: 1 })).toHaveTextContent(/Team\s*Core\s*Wiki/);
    await expect.element(page.getByRole('link', { name: 'Core' })).toHaveAttribute('href', '/team/t1');
    await expect.element(page.getByRole('link', { name: 'Handbook' })).toHaveAttribute('href', '/team/t1/wiki/a');
    await expect.element(page.getByTestId('wiki-add-page')).toBeVisible();
    expect(xfetch).toHaveBeenCalledWith('/api/teams/t1/wiki/pages', undefined);
  });
});
