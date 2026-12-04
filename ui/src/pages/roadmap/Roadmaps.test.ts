import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import Roadmaps from './Roadmaps.svelte';
import { roadmapOwner, roadmapRows } from '../../components/roadmap/roadmapScope';
import { watchProject } from '../../components/project/projectLive';
import { user } from '../../stores';

vi.mock('../../components/project/projectLive', () => ({ watchProject: vi.fn(() => () => {}) }));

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
  canEdit: true,
  restricted: false,
  ...extra,
});

const ok = (body: any) => Promise.resolve({ json: () => Promise.resolve(body) } as Response);

function setup(teamRole: string, props: Record<string, any>, responses: Record<string, any>) {
  const xfetch = vi.fn((url: string, config?: any) => {
    const base: Record<string, any> = {
      '/api/teams/t1': { data: { team: { name: 'Core' }, teamRole } },
      '/api/teams/t1/roadmaps/r1/updates': { data: [] },
      '/api/teams/t1/roadmaps/r1/views': { data: [] },
      ...responses,
    };

    return ok(config?.method ? (base[`${config.method} ${url}`] ?? { data: roadmap('r9', 'Created') }) : base[url]);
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

describe('Roadmap view and dates', () => {
  const responses = {
    '/api/teams/t1/roadmaps/r1': { data: roadmap('r1', '2027 H1') },
    '/api/teams/t1/roadmaps/r1/items': {
      data: [
        item('a', { title: 'Login page', statusCategory: 'done' }),
        item('b', { itemKey: 'BIL-2', title: 'Invoices', projectId: 'p2', projectName: 'Billing' }),
        item('c', { kind: 'release', itemId: undefined, releaseId: 'rel-1', itemKey: '', title: 'Launch' }),
      ],
    },
  };

  beforeEach(() => {
    user.create({ id: 'u1', name: 'Sam', rank: 'REGISTERED' } as any);
    window.history.replaceState(null, '', window.location.pathname);
  });

  it('filters what is on the roadmap, and keeps the view in the address', async () => {
    setup('MEMBER', { roadmapId: 'r1' }, responses);

    await expect.element(page.getByTestId('roadmap-items').getByText('Invoices')).toBeVisible();
    await userEvent.fill(page.getByRole('searchbox', { name: 'Filter by key or title' }), 'login');

    await expect.element(page.getByTestId('roadmap-item')).toHaveLength(1);
    await expect.element(page.getByTestId('roadmap-items').getByText('Login page')).toBeVisible();
    expect(new URLSearchParams(window.location.search).get('q')).toBe('login');

    await userEvent.fill(page.getByRole('searchbox', { name: 'Filter by key or title' }), 'zzz');
    await expect.element(page.getByTestId('roadmap-items-nomatch')).toBeVisible();
    await userEvent.click(page.getByRole('button', { name: 'Clear filters' }));
    await expect.element(page.getByTestId('roadmap-item')).toHaveLength(3);
  });

  it('groups the timeline under headings', async () => {
    setup('MEMBER', { roadmapId: 'r1' }, responses);

    await expect.element(page.getByTestId('roadmap-items').getByText('Invoices')).toBeVisible();
    expect(page.getByTestId('timeline-group').query()).toBeNull();

    await userEvent.selectOptions(page.getByRole('combobox', { name: 'Group by' }), 'project');

    await expect.element(page.getByTestId('timeline-group')).toHaveLength(2);
    await expect.element(page.getByTestId('timeline-group').nth(0)).toHaveTextContent('App');
    await expect.element(page.getByTestId('timeline-group').nth(1)).toHaveTextContent('Billing');
    expect(new URLSearchParams(window.location.search).get('group')).toBe('project');
  });

  it('saves the dates of a work item moved with the keyboard, and a release', async () => {
    const { xfetch } = setup(
      'MEMBER',
      { roadmapId: 'r1' },
      {
        ...responses,
        '/api/projects/p1/releases/rel-1': { data: { name: 'Launch', description: 'v1' } },
      },
    );

    const bars = page.getByTestId('timeline-bar');
    await expect.element(bars).toHaveLength(3);
    (bars.nth(0).element() as HTMLElement).focus();
    await userEvent.keyboard('{ArrowRight}');
    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/items/item-a', {
      method: 'PATCH',
      body: { startDate: '2027-01-02', endDate: '2027-02-02' },
    });

    // shift changes the end
    (bars.nth(2).element() as HTMLElement).focus();
    await userEvent.keyboard('{Shift>}{ArrowRight}{/Shift}');
    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/releases/rel-1', {
        method: 'PUT',
        body: { name: 'Launch', description: 'v1', startDate: '2027-01-01', targetDate: '2027-02-02' },
      }),
    );
  });

  it('puts the dates back and says so when they cannot be saved', async () => {
    const xfetch = vi.fn((url: string, config?: any) =>
      config?.method === 'PATCH'
        ? Promise.reject([new Error('forbidden'), { status: 403 }])
        : ok(
            (
              {
                '/api/teams/t1': { data: { team: { name: 'Core' }, teamRole: 'MEMBER' } },
                ...responses,
              } as Record<string, any>
            )[url],
          ),
    );
    const notifications = { success: vi.fn(), danger: vi.fn() } as any;
    render(Roadmaps, { xfetch, notifications, router: { route: vi.fn() }, teamId: 't1', roadmapId: 'r1' });

    const bar = page.getByTestId('timeline-bar').nth(0);
    await expect.element(bar).toHaveAttribute('title', '2027-01-01 – 2027-02-01');
    (bar.element() as HTMLElement).focus();
    await userEvent.keyboard('{ArrowRight}');

    await vi.waitFor(() => expect(notifications.danger).toHaveBeenCalled());
    await expect.element(page.getByTestId('timeline-bar').nth(0)).toHaveAttribute('title', '2027-01-01 – 2027-02-01');
  });

  it('does not offer to change the dates of work in a project the viewer cannot open', async () => {
    setup(
      'MEMBER',
      { roadmapId: 'r1' },
      {
        ...responses,
        '/api/teams/t1/roadmaps/r1/items': {
          data: [item('a', { restricted: true, itemId: undefined, projectId: undefined, projectName: undefined })],
        },
      },
    );

    await expect.element(page.getByTestId('timeline-bar')).toBeInTheDocument();
    expect(page.getByTestId('timeline-handle-start').query()).toBeNull();
  });
});

describe('Roadmap dates the viewer may not change', () => {
  beforeEach(() => {
    user.create({ id: 'u1', name: 'Sam', rank: 'REGISTERED' } as any);
    window.history.replaceState(null, '', window.location.pathname);
  });

  it('only offers dragging to the work the viewer may change', async () => {
    const { xfetch } = setup(
      'MEMBER',
      { roadmapId: 'r1' },
      {
        '/api/teams/t1/roadmaps/r1': { data: roadmap('r1', '2027 H1') },
        '/api/teams/t1/roadmaps/r1/items': {
          data: [
            item('a', { title: 'Login page' }),
            item('b', {
              kind: 'release',
              itemId: undefined,
              releaseId: 'rel-1',
              itemKey: '',
              title: 'Launch',
              canEdit: false,
            }),
          ],
        },
      },
    );

    const bars = page.getByTestId('timeline-bar');
    await expect.element(bars).toHaveLength(2);
    // handles are those of the one bar that can be changed
    await expect.element(page.getByTestId('timeline-handle-start')).toHaveLength(1);
    await expect.element(bars.nth(0).getByTestId('timeline-handle-start')).toBeInTheDocument();

    (bars.nth(1).element() as HTMLElement).focus();
    await userEvent.keyboard('{ArrowRight}');
    expect(xfetch).not.toHaveBeenCalledWith(expect.stringContaining('/releases/rel-1'), expect.anything());
  });
});

describe('Roadmap planning', () => {
  beforeEach(() => {
    user.create({ id: 'u1', name: 'Sam', rank: 'REGISTERED' } as any);
    window.history.replaceState(null, '', window.location.pathname);
  });

  const planned = {
    '/api/teams/t1/roadmaps/r1': { data: roadmap('r1', '2027 H1') },
    '/api/teams/t1/roadmaps/r1/items': {
      data: [
        item('a', {
          itemKey: 'APP-1',
          title: 'Backend',
          startDate: '2027-01-01',
          endDate: '2027-02-20',
          progress: { toDo: 1, inProgress: 0, done: 3 },
        }),
        item('b', {
          itemKey: 'APP-2',
          title: 'Frontend',
          startDate: '2027-02-01',
          endDate: '2027-03-01',
          blockedBy: ['a'],
        }),
      ],
    },
  };

  it('shows progress, dependencies and a warning when the blocker ends late', async () => {
    setup('MEMBER', { roadmapId: 'r1' }, planned);

    await expect.element(page.getByTestId('roadmap-progress')).toHaveTextContent('0 of 2 work items done');
    await expect.element(page.getByTestId('roadmap-item-progress')).toHaveTextContent('3 of 4 done');
    await expect.element(page.getByTestId('timeline-progress')).toBeInTheDocument();
    await expect.element(page.getByTestId('timeline-arrow-late')).toBeInTheDocument();
    await expect.element(page.getByTestId('roadmap-item-conflict')).toHaveTextContent('Blocked by APP-1');
  });

  it('draws an arrow that is not late when the blocker ends first', async () => {
    const early = structuredClone(planned);
    early['/api/teams/t1/roadmaps/r1/items'].data[0].endDate = '2027-01-20';
    setup('MEMBER', { roadmapId: 'r1' }, early);

    await expect.element(page.getByTestId('timeline-arrow')).toBeInTheDocument();
    expect(page.getByTestId('timeline-arrow-late').query()).toBeNull();
    expect(page.getByTestId('roadmap-item-conflict').query()).toBeNull();
  });

  it('shows how the roadmap is going, and lets an admin post an update', async () => {
    const { xfetch } = setup(
      'ADMIN',
      { roadmapId: 'r1' },
      {
        ...planned,
        '/api/teams/t1/roadmaps/r1/updates': {
          data: [
            {
              id: 'u1',
              health: 'at_risk',
              body: 'Behind on the backend',
              authorName: 'Sam',
              createdAt: '2027-01-05T10:00:00Z',
            },
          ],
        },
      },
    );

    await expect.element(page.getByTestId('roadmap-update')).toHaveTextContent('Behind on the backend');
    await expect.element(page.getByTestId('roadmap-health').first()).toHaveTextContent('At risk');

    await userEvent.click(page.getByTestId('roadmap-update-open'));
    await userEvent.fill(page.getByTestId('roadmap-update-note'), 'Back on track');
    await userEvent.click(page.getByTestId('roadmap-update-post'));

    expect(xfetch).toHaveBeenCalledWith('/api/teams/t1/roadmaps/r1/updates', {
      method: 'POST',
      body: { health: 'at_risk', body: 'Back on track' },
    });
  });

  it('shows the latest update, and all of them on request', async () => {
    setup(
      'MEMBER',
      { roadmapId: 'r1' },
      {
        ...planned,
        '/api/teams/t1/roadmaps/r1/updates': {
          data: [
            { id: 'u2', health: 'on_track', body: 'Recovered', authorName: 'Sam', createdAt: '2027-01-12T10:00:00Z' },
            { id: 'u1', health: 'at_risk', body: 'Behind', authorName: 'Sam', createdAt: '2027-01-05T10:00:00Z' },
          ],
        },
      },
    );

    await expect.element(page.getByTestId('roadmap-update')).toHaveLength(1);
    await expect.element(page.getByTestId('roadmap-update')).toHaveTextContent('Recovered');
    await userEvent.click(page.getByTestId('roadmap-updates-toggle'));
    await expect.element(page.getByTestId('roadmap-update')).toHaveLength(2);
    await userEvent.click(page.getByTestId('roadmap-updates-toggle'));
    await expect.element(page.getByTestId('roadmap-update')).toHaveLength(1);
  });

  it('has nothing to expand with one update', async () => {
    setup(
      'MEMBER',
      { roadmapId: 'r1' },
      {
        ...planned,
        '/api/teams/t1/roadmaps/r1/updates': {
          data: [{ id: 'u1', health: 'at_risk', body: 'Behind', authorName: 'Sam', createdAt: '2027-01-05T10:00:00Z' }],
        },
      },
    );

    await expect.element(page.getByTestId('roadmap-update')).toHaveLength(1);
    expect(page.getByTestId('roadmap-updates-toggle').query()).toBeNull();
  });

  it('exports what the view shows as a CSV file', async () => {
    let blob: Blob | undefined;
    vi.spyOn(URL, 'createObjectURL').mockImplementation(value => {
      blob = value as Blob;
      return 'blob:test';
    });
    vi.spyOn(URL, 'revokeObjectURL').mockImplementation(() => {});
    vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => {});
    setup('MEMBER', { roadmapId: 'r1' }, planned);

    await userEvent.click(page.getByTestId('roadmap-export'));

    const lines = (await blob!.text()).split('\r\n');
    expect(lines[0]).toBe('Key,Title,Type,Project,Status,Start date,End date,Progress,Blocked by');
    expect(lines[1]).toBe('APP-1,Backend,,App,To do,2027-01-01,2027-02-20,3/4,');
    expect(lines[2]).toBe('APP-2,Frontend,,App,To do,2027-02-01,2027-03-01,,APP-1');
  });

  it('exports the timeline of what the view shows as a png', async () => {
    let blob: Blob | undefined;
    let name = '';
    vi.spyOn(URL, 'createObjectURL').mockImplementation(value => {
      blob = value as Blob;
      return 'blob:test';
    });
    vi.spyOn(URL, 'revokeObjectURL').mockImplementation(() => {});
    vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(function (this: HTMLAnchorElement) {
      name = this.download;
    });
    setup('MEMBER', { roadmapId: 'r1' }, planned);

    await userEvent.click(page.getByTestId('roadmap-image'));

    await vi.waitFor(() => expect(blob).toBeDefined());
    expect(blob!.type).toBe('image/png');
    expect(name).toBe('roadmap-2027-H1.png');
  });

  it('leaves posting updates to admins', async () => {
    setup('MEMBER', { roadmapId: 'r1' }, planned);

    await expect.element(page.getByTestId('roadmap-updates')).toBeVisible();
    expect(page.getByTestId('roadmap-update-open').query()).toBeNull();
  });
});

describe('Roadmap sharing', () => {
  beforeEach(() => {
    user.create({ id: 'u1', name: 'Sam', rank: 'REGISTERED' } as any);
    window.history.replaceState(null, '', window.location.pathname);
  });

  function setupShare(teamRole: string, initialToken: string) {
    const xfetch = vi.fn((url: string, config?: any) => {
      if (url === '/api/teams/t1/roadmaps/r1/share') {
        if (config?.method === 'POST') return ok({ data: { token: 'newtoken' } });
        if (config?.method === 'DELETE') return ok({ data: null });
        return ok({ data: { token: initialToken } });
      }
      const base: Record<string, any> = {
        '/api/teams/t1': { data: { team: { name: 'Core' }, teamRole } },
        '/api/teams/t1/roadmaps/r1': { data: roadmap('r1', '2027 H1') },
        '/api/teams/t1/roadmaps/r1/items': { data: [] },
        '/api/teams/t1/roadmaps/r1/updates': { data: [] },
        '/api/teams/t1/roadmaps/r1/views': { data: [] },
      };

      return ok(base[url]);
    });
    const notifications = { success: vi.fn(), danger: vi.fn() } as any;
    render(Roadmaps, { xfetch, notifications, router: { route: vi.fn() }, teamId: 't1', roadmapId: 'r1' });

    return { xfetch, notifications };
  }

  it('lets an admin create a share link, and stop sharing', async () => {
    const { xfetch } = setupShare('ADMIN', '');

    await userEvent.click(page.getByTestId('roadmap-share'));
    await userEvent.click(page.getByTestId('roadmap-share-create'));
    expect(xfetch).toHaveBeenCalledWith('/api/teams/t1/roadmaps/r1/share', { method: 'POST' });
    await expect
      .element(page.getByLabelText('Share link'))
      .toHaveValue(`${window.location.origin}/shared/roadmaps/newtoken`);

    await userEvent.click(page.getByTestId('roadmap-share-stop'));
    expect(xfetch).toHaveBeenCalledWith('/api/teams/t1/roadmaps/r1/share', { method: 'DELETE' });
    await expect.element(page.getByTestId('roadmap-share-create')).toBeInTheDocument();
  });

  it('shows the link a roadmap already has', async () => {
    setupShare('ADMIN', 'oldtoken');

    await userEvent.click(page.getByTestId('roadmap-share'));
    await expect
      .element(page.getByLabelText('Share link'))
      .toHaveValue(`${window.location.origin}/shared/roadmaps/oldtoken`);
  });

  it('is left to admins', async () => {
    setupShare('MEMBER', 'oldtoken');

    await expect.element(page.getByTestId('roadmap-updates')).toBeInTheDocument();
    expect(page.getByTestId('roadmap-share').query()).toBeNull();
  });
});

describe('Roadmap board', () => {
  beforeEach(() => {
    user.create({ id: 'u1', name: 'Sam', rank: 'REGISTERED' } as any);
    window.history.replaceState(null, '', window.location.pathname);
  });

  it('puts the work in now, later and done by its status and dates', async () => {
    setup(
      'MEMBER',
      { roadmapId: 'r1' },
      {
        '/api/teams/t1/roadmaps/r1': { data: roadmap('r1', '2027 H1') },
        '/api/teams/t1/roadmaps/r1/items': {
          data: [
            item('a', { itemKey: 'APP-1', title: 'Backend', statusCategory: 'in_progress' }),
            item('b', { itemKey: 'APP-2', title: 'Frontend', statusCategory: 'todo', startDate: '2090-01-01' }),
            item('c', { itemKey: 'APP-3', title: 'Shipped', statusCategory: 'done' }),
          ],
        },
      },
    );

    await userEvent.selectOptions(page.getByRole('combobox', { name: 'Show as' }), 'board');
    expect(window.location.search).toContain('display=board');

    await expect.element(page.getByTestId('roadmap-board-now')).toHaveTextContent('Backend');
    await expect.element(page.getByTestId('roadmap-board-later')).toHaveTextContent('Frontend');
    await expect.element(page.getByTestId('roadmap-board-done')).toHaveTextContent('Shipped');
    await expect.element(page.getByTestId('roadmap-board-next')).not.toHaveTextContent('APP-');
    expect(page.getByTestId('roadmap-timeline').query()).toBeNull();
  });
});

describe('Roadmap history', () => {
  beforeEach(() => {
    user.create({ id: 'u1', name: 'Sam', rank: 'REGISTERED' } as any);
    window.history.replaceState(null, '', window.location.pathname);
  });

  it('shows who did what once opened', async () => {
    setup(
      'MEMBER',
      { roadmapId: 'r1' },
      {
        '/api/teams/t1/roadmaps/r1': { data: roadmap('r1', '2027 H1') },
        '/api/teams/t1/roadmaps/r1/items': { data: [item('a', { itemKey: 'APP-1', title: 'Backend' })] },
        '/api/teams/t1/roadmaps/r1/events': {
          data: [
            {
              id: 'e2',
              kind: 'item_added',
              subject: 'APP-1 Backend',
              actorName: 'Amy',
              createdAt: '2027-01-02T10:00:00Z',
            },
            { id: 'e1', kind: 'health_updated', subject: 'at_risk', actorName: '', createdAt: '2027-01-01T10:00:00Z' },
          ],
        },
      },
    );

    const history = page.getByTestId('roadmap-history');
    await expect.element(history).toBeInTheDocument();
    await userEvent.click(history.getByText('History'));

    await expect.element(history).toHaveTextContent('Amy added APP-1 Backend');
    await expect.element(history).toHaveTextContent('someone posted a status update: At risk');
  });
});

describe('Roadmap table', () => {
  beforeEach(() => {
    user.create({ id: 'u1', name: 'Sam', rank: 'REGISTERED' } as any);
    window.history.replaceState(null, '', window.location.pathname);
  });

  it('lists the work with its priority, assignees and labels, and follows the filters', async () => {
    setup(
      'MEMBER',
      { roadmapId: 'r1' },
      {
        '/api/teams/t1/roadmaps/r1': { data: roadmap('r1', '2027 H1') },
        '/api/teams/t1/roadmaps/r1/items': {
          data: [
            item('a', {
              itemKey: 'APP-1',
              title: 'Backend',
              priority: { name: 'High', key: 'high', isGlobal: true, color: '' },
              priorityLevel: 10,
              assignees: ['Amy', 'Bob'],
              labels: ['api'],
            }),
            item('b', { itemKey: 'APP-2', title: 'Frontend' }),
          ],
        },
      },
    );

    await userEvent.selectOptions(page.getByRole('combobox', { name: 'Show as' }), 'table');
    expect(window.location.search).toContain('display=table');

    const table = page.getByTestId('roadmap-table');
    await expect.element(table).toHaveTextContent('Backend');
    await expect.element(table).toHaveTextContent('Amy, Bob');
    await expect.element(table).toHaveTextContent('api');
    await expect.element(table).toHaveTextContent('Frontend');

    await userEvent.selectOptions(page.getByRole('combobox', { name: 'Assignee' }), 'Bob');
    await expect.element(table).not.toHaveTextContent('Frontend');
    expect(page.getByTestId('roadmap-timeline').query()).toBeNull();
  });
});

describe('Roadmap calendar', () => {
  beforeEach(() => {
    user.create({ id: 'u1', name: 'Sam', rank: 'REGISTERED' } as any);
    window.history.replaceState(null, '', window.location.pathname);
  });

  const dated = {
    '/api/teams/t1/roadmaps/r1': { data: roadmap('r1', '2027 H1') },
    '/api/teams/t1/roadmaps/r1/items': {
      data: [
        item('a', { itemKey: 'APP-1', title: 'Backend', startDate: '2027-02-03', endDate: '2027-02-09' }),
        item('b', { itemKey: 'APP-2', title: 'Frontend', startDate: '2027-03-02', endDate: '2027-03-02' }),
        item('c', { itemKey: 'APP-3', title: 'Later', startDate: '', endDate: '' }),
      ],
    },
  };

  it('shows the work in a month, moves between months, and keeps the choice in the address', async () => {
    setup('MEMBER', { roadmapId: 'r1' }, dated);

    await userEvent.selectOptions(page.getByRole('combobox', { name: 'Show as' }), 'calendar');
    expect(window.location.search).toContain('display=calendar');
    expect(page.getByTestId('roadmap-timeline').query()).toBeNull();

    // the calendar opens on the month of today, so go to the work
    await expect.element(page.getByTestId('roadmap-calendar')).toBeInTheDocument();
    const month = page.getByTestId('calendar-month');
    for (let guard = 0; guard < 400; guard++) {
      const text = (month.element() as HTMLElement).textContent ?? '';
      if (text.includes('February 2027')) break;
      const target = new Date(Date.UTC(2027, 1, 1));
      const [name, year] = text.trim().split(' ');
      const shown = new Date(Date.parse(`${name} 1, ${year} UTC`));
      await userEvent.click(page.getByTestId(shown > target ? 'calendar-previous' : 'calendar-next'));
    }

    await expect
      .element(page.getByTestId('calendar-bar').first())
      .toHaveAttribute('aria-label', 'APP-1 Backend, 2027-02-03 – 2027-02-09');
    await userEvent.click(page.getByTestId('calendar-next'));
    await expect.element(page.getByTestId('calendar-month')).toHaveTextContent('March 2027');
    await expect
      .element(page.getByTestId('calendar-bar').first())
      .toHaveAttribute('aria-label', 'APP-2 Frontend, 2027-03-02 – 2027-03-02');
    await expect.element(page.getByTestId('roadmap-calendar-undated')).toHaveTextContent('APP-3');
  });
});

describe('Roadmap saved views', () => {
  beforeEach(() => {
    user.create({ id: 'u1', name: 'Sam', rank: 'REGISTERED' } as any);
    window.history.replaceState(null, '', window.location.pathname);
  });

  const items = {
    '/api/teams/t1/roadmaps/r1': { data: roadmap('r1', '2027 H1') },
    '/api/teams/t1/roadmaps/r1/items': {
      data: [
        item('a', { title: 'Done work', statusCategory: 'done' }),
        item('b', { itemKey: 'APP-2', title: 'Open work' }),
      ],
    },
  };

  it('saves the filters as a named view', async () => {
    const { xfetch } = setup(
      'MEMBER',
      { roadmapId: 'r1' },
      {
        ...items,
        'POST /api/teams/t1/roadmaps/r1/views': {
          data: { id: 'v1', name: 'Finished', settings: { status: 'done' }, createdAt: '' },
        },
      },
    );

    // there is nothing to save while the roadmap is as it is
    await expect.element(page.getByRole('combobox', { name: 'Status' })).toBeInTheDocument();
    expect(page.getByTestId('roadmap-view-save').query()).toBeNull();

    await userEvent.selectOptions(page.getByRole('combobox', { name: 'Status' }), 'done');
    await userEvent.click(page.getByTestId('roadmap-view-save'));
    await userEvent.fill(page.getByRole('dialog').getByLabelText('View name'), 'Finished');
    await userEvent.click(page.getByTestId('roadmap-view-confirm'));

    expect(xfetch).toHaveBeenCalledWith('/api/teams/t1/roadmaps/r1/views', {
      method: 'POST',
      body: { name: 'Finished', settings: { status: 'done' } },
    });
    // it is the view the roadmap is looked at as now
    await expect.element(page.getByTestId('roadmap-view-delete')).toBeInTheDocument();
  });

  it('applies a saved view, and removes it', async () => {
    const { xfetch } = setup(
      'MEMBER',
      { roadmapId: 'r1' },
      {
        ...items,
        '/api/teams/t1/roadmaps/r1/views': {
          data: [{ id: 'v1', name: 'Finished', settings: { status: 'done', display: 'calendar' }, createdAt: '' }],
        },
      },
    );

    await userEvent.selectOptions(page.getByRole('combobox', { name: 'Saved views' }), 'v1');
    expect(window.location.search).toContain('status=done');
    expect(window.location.search).toContain('display=calendar');
    await expect.element(page.getByTestId('roadmap-calendar')).toBeInTheDocument();
    await expect.element(page.getByTestId('roadmap-item')).toHaveLength(1);

    await userEvent.click(page.getByTestId('roadmap-view-delete'));
    expect(xfetch).toHaveBeenCalledWith('/api/teams/t1/roadmaps/r1/views/v1', { method: 'DELETE' });
    await expect.element(page.getByRole('combobox', { name: 'Saved views' })).not.toBeInTheDocument();
  });
});

describe('Roadmap printing', () => {
  beforeEach(() => {
    user.create({ id: 'u1', name: 'Sam', rank: 'REGISTERED' } as any);
    window.history.replaceState(null, '', window.location.pathname);
  });

  it('prints the timeline at the zoom that fits a page, and puts the zoom back', async () => {
    const print = vi.spyOn(window, 'print').mockImplementation(() => {});
    setup(
      'MEMBER',
      { roadmapId: 'r1' },
      {
        '/api/teams/t1/roadmaps/r1': { data: roadmap('r1', '2027 H1') },
        '/api/teams/t1/roadmaps/r1/items': { data: [item('a', { startDate: '2027-01-01', endDate: '2027-02-01' })] },
      },
    );
    const zoom = page.getByRole('combobox', { name: 'Zoom' });
    await expect.element(zoom).toHaveValue('months');

    await userEvent.click(page.getByTestId('roadmap-print'));
    expect(print).toHaveBeenCalledTimes(1);
    await expect.element(zoom).toHaveValue('quarters');

    window.dispatchEvent(new Event('afterprint'));
    await expect.element(zoom).toHaveValue('months');
  });
});

describe('Roadmap zoom to fit', () => {
  beforeEach(() => {
    user.create({ id: 'u1', name: 'Sam', rank: 'REGISTERED' } as any);
    window.history.replaceState(null, '', window.location.pathname);
  });

  it('makes a long timeline as wide as the page, with no scrolling sideways', async () => {
    setup(
      'MEMBER',
      { roadmapId: 'r1' },
      {
        '/api/teams/t1/roadmaps/r1': { data: roadmap('r1', '2027 H1') },
        '/api/teams/t1/roadmaps/r1/items': { data: [item('a', { startDate: '2020-01-01', endDate: '2090-12-31' })] },
      },
    );
    const timeline = page.getByTestId('roadmap-timeline');
    await expect.element(timeline).toBeInTheDocument();
    const element = timeline.element() as HTMLElement;
    // seventy years, with a month heading each, is far wider than the page
    expect(element.scrollWidth).toBeGreaterThan(element.clientWidth);

    await userEvent.selectOptions(page.getByRole('combobox', { name: 'Zoom' }), 'fit');
    await vi.waitFor(() => expect(element.scrollWidth).toBeLessThanOrEqual(element.clientWidth));
  });
});

describe('Roadmap order, creating and live changes', () => {
  beforeEach(() => {
    user.create({ id: 'u1', name: 'Sam', rank: 'REGISTERED' } as any);
    window.history.replaceState(null, '', window.location.pathname);
    vi.mocked(watchProject).mockClear();
  });

  const two = {
    '/api/teams/t1/roadmaps/r1': { data: roadmap('r1', '2027 H1') },
    '/api/teams/t1/roadmaps/r1/items': {
      data: [item('a', { itemKey: 'APP-1', title: 'First' }), item('b', { itemKey: 'APP-2', title: 'Second' })],
    },
  };

  it('moves an item down and up, with no way past the ends', async () => {
    const { xfetch } = setup('ADMIN', { roadmapId: 'r1' }, two);

    await expect.element(page.getByRole('button', { name: 'Move First up' })).toBeDisabled();
    await expect.element(page.getByRole('button', { name: 'Move Second down' })).toBeDisabled();

    await userEvent.click(page.getByRole('button', { name: 'Move First down' }));
    expect(xfetch).toHaveBeenCalledWith('/api/teams/t1/roadmaps/r1/items/order', {
      method: 'PUT',
      body: { ids: ['b', 'a'] },
    });
    await expect.element(page.getByRole('button', { name: 'Move First down' })).toBeDisabled();
  });

  it('leaves the order to admins', async () => {
    setup('MEMBER', { roadmapId: 'r1' }, two);

    await expect.element(page.getByTestId('roadmap-items')).toBeInTheDocument();
    expect(page.getByTestId('roadmap-item-up').query()).toBeNull();
  });

  it('makes a work item in a project of the team and puts it on the roadmap', async () => {
    const { xfetch } = setup(
      'ADMIN',
      { roadmapId: 'r1' },
      {
        ...two,
        '/api/teams/t1/projects?limit=100': { data: [{ id: 'p1', name: 'App' }] },
        '/api/projects/p1/item-options': {
          data: {
            types: [
              { id: 'ty-story', name: 'Story', key: 'story', isGlobal: true, hidden: false, hierarchyLevel: 1 },
              { id: 'ty-epic', name: 'Epic', key: 'epic', isGlobal: true, hidden: false, hierarchyLevel: 0 },
            ],
          },
        },
        'POST /api/projects/p1/items': { data: { id: 'new-item' } },
      },
    );

    await userEvent.click(page.getByTestId('roadmap-create-item'));
    await expect.element(page.getByRole('dialog').getByLabelText('Type')).toHaveValue('ty-epic');
    await userEvent.fill(page.getByRole('dialog').getByLabelText('Title'), 'Big bet');
    await userEvent.fill(page.getByRole('dialog').getByLabelText('Start date'), '2027-04-01');
    await userEvent.click(page.getByTestId('roadmap-item-create'));

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/teams/t1/roadmaps/r1/items', {
        method: 'POST',
        body: { itemId: 'new-item' },
      }),
    );
    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/items', {
      method: 'POST',
      body: { title: 'Big bet', typeId: 'ty-epic', startDate: '2027-04-01', endDate: '' },
    });
  });

  it('follows the projects whose work is on it, and reads it again when they change', async () => {
    const { xfetch } = setup('MEMBER', { roadmapId: 'r1' }, two);

    await expect.element(page.getByTestId('roadmap-items')).toBeInTheDocument();
    await vi.waitFor(() => expect(watchProject).toHaveBeenCalledWith('p1', expect.any(Function), false));
    expect(watchProject).toHaveBeenCalledTimes(1);

    const reads = () => xfetch.mock.calls.filter(([url]) => url === '/api/teams/t1/roadmaps/r1/items').length;
    const before = reads();
    vi.mocked(watchProject).mock.calls[0][1]({ section: 'items' });
    await vi.waitFor(() => expect(reads()).toBe(before + 1));
  });
});
