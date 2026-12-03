import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import Roadmaps from './Roadmaps.svelte';
import { roadmapOwner, roadmapRows } from '../../components/roadmap/roadmapScope';
import { user } from '../../stores';

const roadmap = (id: string, name: string, extra: Record<string, any> = {}) => ({
  id,
  name,
  description: '',
  teamId: 't1',
  itemCount: 2,
  ...extra,
});

const item = (id: string, extra: Record<string, any> = {}) => ({
  id,
  kind: 'item',
  position: 1,
  itemId: `item-${id}`,
  projectId: 'p1',
  projectName: 'App',
  itemKey: 'APP-1',
  title: 'Login page',
  startDate: '2027-01-01',
  endDate: '2027-02-01',
  statusCategory: 'todo',
  archived: false,
  restricted: false,
  ...extra,
});

const ok = (body: any) => Promise.resolve({ json: () => Promise.resolve(body) } as Response);

function setup(teamRole: string, props: Record<string, any>, responses: Record<string, any>) {
  const xfetch = vi.fn((url: string, config?: any) => {
    const base: Record<string, any> = {
      '/api/teams/t1': { data: { team: { name: 'Core' }, teamRole } },
      ...responses,
    };

    return ok(config?.method ? { data: roadmap('r9', 'Created') } : base[url]);
  });
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  render(Roadmaps, { xfetch, notifications, router: { route: vi.fn() }, teamId: 't1', ...props });

  return { xfetch };
}

describe('Roadmaps', () => {
  beforeEach(() => {
    user.create({ id: 'u1', name: 'Sam', rank: 'REGISTERED' } as any);
  });

  it('lists the roadmaps of an owner, without the controls for members', async () => {
    setup('MEMBER', {}, { '/api/teams/t1/roadmaps': { data: [roadmap('r1', '2027 H1'), roadmap('r2', '2027 H2')] } });

    await expect.element(page.getByRole('link', { name: '2027 H1' })).toHaveAttribute('href', '/team/t1/roadmaps/r1');
    await expect.element(page.getByRole('link', { name: '2027 H2' })).toBeVisible();
    expect(page.getByTestId('roadmap-create').query()).toBeNull();
    expect(page.getByTestId('roadmap-delete').query()).toBeNull();
  });

  it('lets an admin create one', async () => {
    const { xfetch } = setup('ADMIN', {}, { '/api/teams/t1/roadmaps': { data: [] } });

    await expect.element(page.getByTestId('roadmaps-none')).toBeVisible();
    await userEvent.click(page.getByTestId('roadmap-create'));
    await userEvent.fill(page.getByRole('dialog').getByLabelText('Roadmap name'), '2027 H1');
    await userEvent.click(page.getByTestId('roadmap-save'));

    expect(xfetch).toHaveBeenCalledWith('/api/teams/t1/roadmaps', {
      method: 'POST',
      body: { name: '2027 H1', description: '' },
    });
  });

  it('shows what is on a roadmap, with the work of projects the viewer cannot open as text', async () => {
    setup(
      'MEMBER',
      { roadmapId: 'r1' },
      {
        '/api/teams/t1/roadmaps/r1': { data: roadmap('r1', '2027 H1') },
        '/api/teams/t1/roadmaps/r1/items': {
          data: [
            item('a'),
            item('b', {
              itemKey: 'HR-7',
              title: 'Hiring plan',
              itemId: undefined,
              projectId: undefined,
              projectName: undefined,
              restricted: true,
            }),
          ],
        },
      },
    );

    const open = page.getByTestId('roadmap-items').getByRole('link', { name: 'Login page' });
    await expect.element(open).toHaveAttribute('href', '/projects/p1/items/item-a');
    const restricted = page.getByTestId('roadmap-item').nth(1);
    await expect.element(restricted).toHaveTextContent('Hiring plan');
    await expect.element(page.getByTestId('roadmap-item-restricted')).toBeVisible();
    expect(restricted.getByRole('link').query()).toBeNull();
    // members can't change it
    expect(page.getByTestId('roadmap-add-items').query()).toBeNull();
    expect(page.getByTestId('roadmap-item-remove').query()).toBeNull();
  });

  it('lets an admin take an item off and add candidates', async () => {
    const { xfetch } = setup(
      'ADMIN',
      { roadmapId: 'r1' },
      {
        '/api/teams/t1/roadmaps/r1': { data: roadmap('r1', '2027 H1') },
        '/api/teams/t1/roadmaps/r1/items': { data: [item('a')] },
        '/api/teams/t1/roadmaps/r1/candidates?q=': {
          data: [
            item('', { itemId: 'item-new', itemKey: 'APP-2', title: 'Billing' }),
            item('', { kind: 'release', itemId: undefined, releaseId: 'rel-1', itemKey: '', title: 'v1' }),
          ],
        },
      },
    );

    await userEvent.click(page.getByTestId('roadmap-item-remove'));
    expect(xfetch).toHaveBeenCalledWith('/api/teams/t1/roadmaps/r1/items/a', { method: 'DELETE' });

    await userEvent.click(page.getByTestId('roadmap-add-items'));
    const dialog = page.getByRole('dialog');
    await userEvent.click(dialog.getByRole('checkbox').nth(0));
    await userEvent.click(dialog.getByRole('checkbox').nth(1));
    await userEvent.click(page.getByTestId('roadmap-add-selected'));

    expect(xfetch).toHaveBeenCalledWith('/api/teams/t1/roadmaps/r1/items', {
      method: 'POST',
      body: { itemId: 'item-new' },
    });
    expect(xfetch).toHaveBeenCalledWith('/api/teams/t1/roadmaps/r1/items', {
      method: 'POST',
      body: { releaseId: 'rel-1' },
    });
  });
});

describe('roadmapOwner', () => {
  it.each([
    [{ projectId: 'p' }, 'project', '/api/projects/p', '/projects/p/roadmaps'],
    [{ teamId: 't' }, 'team', '/api/teams/t', '/team/t/roadmaps'],
    [{ organizationId: 'o', teamId: 't' }, 'team', '/api/organizations/o/teams/t', '/organization/o/team/t/roadmaps'],
    [
      { organizationId: 'o', departmentId: 'd', teamId: 't' },
      'team',
      '/api/organizations/o/departments/d/teams/t',
      '/organization/o/department/d/team/t/roadmaps',
    ],
    [
      { organizationId: 'o', departmentId: 'd' },
      'department',
      '/api/organizations/o/departments/d',
      '/organization/o/department/d/roadmaps',
    ],
    [{ organizationId: 'o' }, 'organization', '/api/organizations/o', '/organization/o/roadmaps'],
  ])('finds the owner of %j', (ids, kind, apiPrefix, route) => {
    expect(roadmapOwner(ids)).toEqual({ kind, apiPrefix, route });
  });
});

describe('roadmapRows', () => {
  it('colours work items by status and releases by whether they are released', () => {
    const rows = roadmapRows([
      item('a', { statusCategory: 'done' }) as any,
      item('b', { kind: 'release', releaseId: 'r', itemKey: '', title: 'v1' }) as any,
      item('c', { kind: 'release', releaseId: 'r2', itemKey: '', title: 'v0', releasedAt: '2026-01-01' }) as any,
      item('d', { restricted: true }) as any,
    ]);

    expect(rows.map(row => row.color)).toEqual(['bg-green-500', 'bg-violet-500', 'bg-green-500', 'bg-gray-400']);
    expect(rows[0].label).toBe('APP-1 Login page');
    expect(rows[1].href).toBe('/projects/p1/releases/r');
    expect(rows[3].href).toBe('');
  });
});
