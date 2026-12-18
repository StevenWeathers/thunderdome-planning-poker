import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import Initiatives from './Initiatives.svelte';
import { user } from '../../stores';

const initiative = (id: string, title: string, extra: Record<string, any> = {}) => ({
  id,
  title,
  description: '',
  ownerId: 'u2',
  ownerName: 'Ann',
  startDate: '2027-01-01',
  endDate: '2027-03-31',
  status: 'on_track',
  workTotal: 4,
  workDone: 2,
  progress: 0.5,
  itemCount: 2,
  teamIds: [],
  teamId: 't1',
  scopeName: 'Core',
  ...extra,
});

const item = (id: string, title: string, extra: Record<string, any> = {}) => ({
  id,
  title,
  key: 'WEB-1',
  projectId: 'p1',
  project: 'Web',
  done: 1,
  total: 2,
  points: 3,
  ...extra,
});

const ok = (body: any) => Promise.resolve({ json: () => Promise.resolve(body) } as Response);

function setup(teamRole: string, props: Record<string, any>, responses: Record<string, any>) {
  const xfetch = vi.fn((url: string, config?: any) => {
    const path = url.split('?')[0];
    const base: Record<string, any> = {
      '/api/teams/t1': { data: { team: { name: 'Core' }, teamRole } },
      '/api/teams/t1/users': { data: [{ id: 'u2', name: 'Ann' }] },
      ...responses,
    };
    const key = config?.method ? `${config.method} ${path}` : path;

    return ok(base[key] ?? { data: initiative('i9', 'Created') });
  });
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  render(Initiatives, { xfetch, notifications, router: { route: vi.fn() }, teamId: 't1', ...props });

  return { xfetch, notifications };
}

describe('Initiatives', () => {
  beforeEach(() => {
    user.create({ id: 'u1', name: 'Sam', rank: 'REGISTERED' } as any);
  });

  it('lists the initiatives with their progress, without the controls for members', async () => {
    setup(
      'MEMBER',
      {},
      { '/api/teams/t1/initiatives': { data: [initiative('i1', 'Move to the new platform', { progress: 0.5 })] } },
    );

    await expect
      .element(page.getByRole('link', { name: 'Move to the new platform' }))
      .toHaveAttribute('href', '/team/t1/initiatives/i1');
    await expect
      .element(page.getByRole('progressbar', { name: 'Move to the new platform' }))
      .toHaveAttribute('aria-valuenow', '50');
    await expect.element(page.getByTestId('initiative-row')).toHaveTextContent('2 of 4 done');
    expect(page.getByTestId('initiative-create').query()).toBeNull();
    expect(page.getByTestId('initiative-edit').query()).toBeNull();
    expect(page.getByTestId('initiative-delete').query()).toBeNull();
  });

  it('says when there are none', async () => {
    setup('MEMBER', {}, { '/api/teams/t1/initiatives': { data: [] } });

    await expect.element(page.getByTestId('initiatives-none')).toHaveTextContent('No initiatives yet.');
  });

  it('filters as they are set', async () => {
    const { xfetch } = setup('MEMBER', {}, { '/api/teams/t1/initiatives': { data: [initiative('i1', 'Move')] } });
    await expect.element(page.getByRole('link', { name: 'Move' })).toBeVisible();

    await userEvent.selectOptions(page.getByTestId('initiatives-filter-period'), '2027-Q2');
    await userEvent.selectOptions(page.getByTestId('initiatives-filter-status'), 'at_risk');

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenLastCalledWith(
        '/api/teams/t1/initiatives?periodFrom=2027-04-01&periodTo=2027-06-30&status=at_risk',
      ),
    );
  });

  it('lets admins create an initiative with its dates', async () => {
    const { xfetch, notifications } = setup(
      'ADMIN',
      {},
      {
        '/api/teams/t1/initiatives': { data: [] },
        'POST /api/teams/t1/initiatives': { data: initiative('i9', 'New') },
      },
    );

    await userEvent.click(page.getByTestId('initiative-create'));
    await userEvent.fill(page.getByLabelText('Initiative', { exact: true }), 'New');
    await userEvent.fill(page.getByTestId('initiative-start'), '2027-01-01');
    await userEvent.fill(page.getByTestId('initiative-end'), '2027-03-31');
    await userEvent.click(page.getByTestId('initiative-save'));

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith(
        '/api/teams/t1/initiatives',
        expect.objectContaining({
          method: 'POST',
          body: expect.objectContaining({ title: 'New', startDate: '2027-01-01', endDate: '2027-03-31' }),
        }),
      ),
    );
    expect(notifications.success).toHaveBeenCalledWith('Initiative saved.');
  });

  it('draws the roadmap by initiative', async () => {
    setup(
      'MEMBER',
      {},
      {
        '/api/teams/t1/initiatives': {
          data: [
            initiative('i1', 'Move'),
            initiative('i2', 'Migrate', { startDate: '2027-02-01', endDate: '2027-05-31' }),
          ],
        },
      },
    );
    await expect.element(page.getByRole('link', { name: 'Move' })).toBeVisible();

    await userEvent.click(page.getByTestId('initiative-view-roadmap'));

    await expect.element(page.getByTestId('initiative-roadmap')).toBeVisible();
    expect(page.getByTestId('initiative-roadmap-row').elements()).toHaveLength(2);
    await expect
      .element(page.getByRole('link', { name: 'Migrate' }))
      .toHaveAttribute('href', '/team/t1/initiatives/i2');
  });

  it('shows the planning board with capacity per team, and flags what is over', async () => {
    setup(
      'ADMIN',
      {},
      {
        '/api/teams/t1/initiatives': { data: [] },
        '/api/teams/t1/initiative-plan': {
          data: {
            periodFrom: '2027-01-01',
            periodTo: '2027-03-31',
            columns: [
              {
                teamId: 't1',
                team: 'Core',
                capacity: 6,
                planned: 8,
                over: true,
                initiatives: [
                  { id: 'i1', title: 'Move', status: 'on_track', points: 8, itemCount: 2, progress: 0.5, teamId: 't1' },
                ],
              },
            ],
            unplaced: [initiative('i2', 'Migrate')],
          },
        },
      },
    );

    await userEvent.click(page.getByTestId('initiative-view-plan'));

    await expect.element(page.getByTestId('initiative-plan-capacity')).toHaveTextContent('8 of 6 points planned');
    await expect
      .element(page.getByTestId('initiative-plan-capacity'))
      .toHaveTextContent('More is planned than the team can give.');
    await expect.element(page.getByTestId('initiative-plan-card')).toHaveTextContent('Move');
    await expect.element(page.getByTestId('initiative-plan-unplaced')).toHaveTextContent('Migrate');
  });

  it('places an unplaced initiative in a column', async () => {
    const { xfetch } = setup(
      'ADMIN',
      {},
      {
        '/api/teams/t1/initiatives': { data: [] },
        '/api/teams/t1/initiative-plan': {
          data: {
            periodFrom: '2027-01-01',
            periodTo: '2027-03-31',
            columns: [{ teamId: 't1', team: 'Core', capacity: 0, planned: 0, over: false, initiatives: [] }],
            unplaced: [initiative('i2', 'Migrate')],
          },
        },
        'PUT /api/teams/t1/initiatives/i2/teams/t1': { data: null },
      },
    );
    await userEvent.click(page.getByTestId('initiative-view-plan'));

    await userEvent.selectOptions(page.getByTestId('initiative-plan-place'), 't1');

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/teams/t1/initiatives/i2/teams/t1', { method: 'PUT' }),
    );
  });

  const twoColumns = {
    periodFrom: '2027-01-01',
    periodTo: '2027-03-31',
    columns: [
      {
        teamId: 't1',
        team: 'Core',
        capacity: 0,
        planned: 0,
        over: false,
        initiatives: [
          { id: 'i1', title: 'Move', status: 'on_track', points: 3, itemCount: 1, progress: 0, teamId: 't1' },
        ],
      },
      { teamId: 't2', team: 'Growth', capacity: 0, planned: 0, over: false, initiatives: [] },
    ],
    unplaced: [initiative('i2', 'Migrate')],
  };

  const planSetup = (role: 'ADMIN' | 'MEMBER' = 'ADMIN') =>
    setup(
      role,
      {},
      {
        '/api/teams/t1/initiatives': { data: [] },
        '/api/teams/t1/initiative-plan': { data: twoColumns },
        'PUT /api/teams/t1/initiatives/i1/teams/t2': { data: null },
        'DELETE /api/teams/t1/initiatives/i1/teams/t1': { data: null },
        'PUT /api/teams/t1/initiatives/i2/teams/t2': { data: null },
      },
    );

  it('moves an initiative to another column with its menu', async () => {
    const { xfetch } = planSetup();
    await userEvent.click(page.getByTestId('initiative-view-plan'));

    await userEvent.selectOptions(page.getByTestId('initiative-plan-move'), 't2');

    await vi.waitFor(() => {
      expect(xfetch).toHaveBeenCalledWith('/api/teams/t1/initiatives/i1/teams/t2', { method: 'PUT' });
      expect(xfetch).toHaveBeenCalledWith('/api/teams/t1/initiatives/i1/teams/t1', { method: 'DELETE' });
    });
  });

  it('moves an initiative to another column by dragging it, and places an unplaced one', async () => {
    // without styles the sidebar stacks above the board, and both ends of a drag have to be on screen
    await page.viewport(1280, 2000);
    const { xfetch } = planSetup();
    await userEvent.click(page.getByTestId('initiative-view-plan'));
    const growth = page.getByRole('region', { name: 'Growth' });

    await userEvent.dragAndDrop(page.getByTestId('initiative-plan-card'), growth);
    await vi.waitFor(() => {
      expect(xfetch).toHaveBeenCalledWith('/api/teams/t1/initiatives/i1/teams/t2', { method: 'PUT' });
      expect(xfetch).toHaveBeenCalledWith('/api/teams/t1/initiatives/i1/teams/t1', { method: 'DELETE' });
    });

    await userEvent.dragAndDrop(page.getByTestId('initiative-plan-unplaced-card'), growth);
    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/teams/t1/initiatives/i2/teams/t2', { method: 'PUT' }),
    );
  });

  it('does not move an initiative dropped on the column it is in', async () => {
    const { xfetch } = planSetup();
    await userEvent.click(page.getByTestId('initiative-view-plan'));
    const calls = () => xfetch.mock.calls.filter(([, config]) => config?.method).length;

    await userEvent.dragAndDrop(page.getByTestId('initiative-plan-card'), page.getByRole('region', { name: 'Core' }));

    expect(calls()).toBe(0);
  });

  it('leaves the moving to those who can change the board', async () => {
    planSetup('MEMBER');
    await userEvent.click(page.getByTestId('initiative-view-plan'));

    await expect.element(page.getByTestId('initiative-plan-card')).toBeVisible();
    expect(page.getByTestId('initiative-plan-card').element().getAttribute('draggable')).toBeNull();
    expect(page.getByTestId('initiative-plan-move').query()).toBeNull();
    expect(page.getByTestId('initiative-plan-unplaced-card').element().getAttribute('draggable')).toBeNull();
  });

  it('plans a custom period from two dates, once there are both', async () => {
    const { xfetch } = planSetup();
    await userEvent.click(page.getByTestId('initiative-view-plan'));
    const requests = () =>
      xfetch.mock.calls.map(([url]) => url as string).filter(url => url.includes('initiative-plan'));
    await vi.waitFor(() => expect(requests()).toHaveLength(1));

    await userEvent.selectOptions(page.getByTestId('initiative-plan-period'), 'custom');
    await userEvent.fill(page.getByTestId('initiative-plan-from'), '2027-02-15');
    expect(requests()).toHaveLength(1);

    await userEvent.fill(page.getByTestId('initiative-plan-to'), '2027-02-01');
    await expect.element(page.getByRole('alert')).toHaveTextContent('The end can’t be before the start.');
    expect(requests()).toHaveLength(1);

    await userEvent.fill(page.getByTestId('initiative-plan-to'), '2027-05-01');
    await vi.waitFor(() =>
      expect(requests()).toContain('/api/teams/t1/initiative-plan?periodFrom=2027-02-15&periodTo=2027-05-01'),
    );
  });

  it('shows an initiative with the work it groups, and the work hidden as a count', async () => {
    setup(
      'MEMBER',
      { initiativeId: 'i1' },
      {
        '/api/teams/t1/initiatives/i1': {
          data: {
            ...initiative('i1', 'Move to the new platform', { description: 'Everything moves' }),
            items: [item('a', 'Login page')],
            hiddenCount: 3,
            objectives: [],
          },
        },
      },
    );

    await expect.element(page.getByTestId('initiative-title')).toHaveTextContent('Move to the new platform');
    await expect
      .element(page.getByRole('link', { name: 'Login page' }))
      .toHaveAttribute('href', '/projects/p1/items/a');
    await expect.element(page.getByTestId('initiative-hidden')).toHaveTextContent('only: 3');
    expect(page.getByTestId('initiative-item-add').query()).toBeNull();
    expect(page.getByTestId('initiative-item-remove').query()).toBeNull();
  });

  it('lists the objectives that count the initiative', async () => {
    setup(
      'MEMBER',
      { initiativeId: 'i1' },
      {
        '/api/teams/t1/initiatives/i1': {
          data: {
            ...initiative('i1', 'Move'),
            items: [],
            hiddenCount: 0,
            objectives: [
              {
                id: 'o1',
                title: 'Grow the squad',
                teamId: 't1',
                scopeName: 'Core',
                periodStart: '2027-01-01',
                periodEnd: '2027-03-31',
              },
            ],
          },
        },
      },
    );

    await expect
      .element(page.getByTestId('initiative-objectives').getByRole('link', { name: 'Grow the squad' }))
      .toHaveAttribute('href', '/team/t1/objectives/o1');
  });

  it('lets admins add work found by text, and place it in a team column', async () => {
    const { xfetch } = setup(
      'ADMIN',
      { initiativeId: 'i1' },
      {
        '/api/teams/t1/initiatives/i1': {
          data: { ...initiative('i1', 'Move'), items: [item('a', 'Login page')], hiddenCount: 0, objectives: [] },
        },
        '/api/teams/t1/initiatives/i1/candidates': { data: [item('b', 'Signup page', { key: 'WEB-2' })] },
        'POST /api/teams/t1/initiatives/i1/items': { data: null },
        'PUT /api/teams/t1/initiatives/i1/items/a': { data: null },
      },
    );

    await userEvent.click(page.getByTestId('initiative-item-add'));
    await userEvent.click(page.getByTestId('initiative-candidate'));
    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/teams/t1/initiatives/i1/items', {
        method: 'POST',
        body: { id: 'b' },
      }),
    );

    await userEvent.selectOptions(page.getByTestId('initiative-item-team'), 't1');
    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/teams/t1/initiatives/i1/items/a', {
        method: 'PUT',
        body: { teamId: 't1' },
      }),
    );
  });
});
