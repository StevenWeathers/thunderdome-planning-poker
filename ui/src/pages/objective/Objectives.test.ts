import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import Objectives from './Objectives.svelte';
import { user } from '../../stores';

const objective = (id: string, title: string, extra: Record<string, any> = {}) => ({
  id,
  title,
  description: '',
  ownerId: 'u2',
  ownerName: 'Ann',
  periodKind: 'quarter',
  periodStart: '2027-01-01',
  periodEnd: '2027-03-31',
  status: 'on_track',
  statusNote: '',
  progress: 0.5,
  teamId: 't1',
  scopeName: 'Core',
  keyResultCount: 1,
  childCount: 0,
  context: false,
  ...extra,
});

const keyResult = (id: string, extra: Record<string, any> = {}) => ({
  id,
  objectiveId: 'o1',
  title: 'Signups',
  unit: 'users',
  source: 'manual',
  startValue: 0,
  targetValue: 10,
  currentValue: 5,
  progress: 0.5,
  workTotal: 0,
  workDone: 0,
  position: 0,
  linked: [],
  hiddenCount: 0,
  ...extra,
});

const detail = (extra: Record<string, any> = {}) => ({
  ...objective('o1', 'Grow the squad', {
    description: 'More people',
    parentId: 'p1',
    parentTitle: 'Grow the division',
  }),
  keyResults: [keyResult('k1')],
  children: [],
  updates: [],
  canCheckIn: false,
  ...extra,
});

const ok = (body: any) => Promise.resolve({ json: () => Promise.resolve(body) } as Response);

function setup(teamRole: string, props: Record<string, any>, responses: Record<string, any>) {
  const xfetch = vi.fn((url: string, config?: any) => {
    const base: Record<string, any> = {
      '/api/teams/t1': { data: { team: { name: 'Core' }, teamRole } },
      '/api/teams/t1/users?limit=1000&offset=0': { data: [{ id: 'u2', name: 'Ann' }] },
      '/api/teams/t1/objective-parents': { data: [objective('p1', 'Grow the division', { teamId: undefined })] },
      ...responses,
    };

    return ok(config?.method ? (base[`${config.method} ${url}`] ?? { data: objective('o9', 'Created') }) : base[url]);
  });
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  render(Objectives, { xfetch, notifications, router: { route: vi.fn() }, teamId: 't1', ...props });

  return { xfetch, notifications };
}

describe('Objectives', () => {
  beforeEach(() => {
    user.create({ id: 'u1', name: 'Sam', rank: 'REGISTERED' } as any);
  });

  it('lists the objectives as a tree with their progress, without the controls for members', async () => {
    setup(
      'MEMBER',
      {},
      {
        '/api/teams/t1/objectives': {
          data: [
            objective('o1', 'Grow the squad', { parentId: 'p1', progress: 0.5 }),
            objective('p1', 'Grow the division', {
              context: true,
              teamId: undefined,
              departmentId: 'd1',
              organizationId: 'org1',
              scopeName: 'Platform',
              progress: 0.25,
              childCount: 1,
            }),
          ],
        },
      },
    );

    await expect
      .element(page.getByRole('link', { name: 'Grow the squad' }))
      .toHaveAttribute('href', '/team/t1/objectives/o1');
    await expect
      .element(page.getByRole('link', { name: 'Grow the division' }))
      .toHaveAttribute('href', '/organization/org1/department/d1/objectives/p1');
    const rows = page.getByTestId('objective-row').elements();
    // the parent is first and what rolls up to it follows
    expect(rows[0].textContent).toContain('Grow the division');
    expect(rows[0].textContent).toContain('Shown for context');
    expect(rows[1].textContent).toContain('Grow the squad');
    await expect
      .element(page.getByRole('progressbar', { name: 'Grow the squad' }))
      .toHaveAttribute('aria-valuenow', '50');
    expect(page.getByTestId('objective-create').query()).toBeNull();
    expect(page.getByTestId('objective-edit').query()).toBeNull();
    expect(page.getByTestId('objective-delete').query()).toBeNull();
  });

  it('says when nothing matches', async () => {
    setup('MEMBER', {}, { '/api/teams/t1/objectives': { data: [] } });

    await expect.element(page.getByTestId('objectives-none')).toHaveTextContent('No objectives yet.');
  });

  it('filters by period, owner and status as they are set', async () => {
    const { xfetch } = setup(
      'MEMBER',
      {},
      { '/api/teams/t1/objectives': { data: [objective('o1', 'Grow the squad')] } },
    );
    await expect.element(page.getByRole('link', { name: 'Grow the squad' })).toBeVisible();

    await userEvent.selectOptions(page.getByTestId('objectives-filter-period'), '2027-Q2');
    await userEvent.selectOptions(page.getByTestId('objectives-filter-owner'), 'u2');
    await userEvent.selectOptions(page.getByTestId('objectives-filter-status'), 'at_risk');

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith(
        '/api/teams/t1/objectives?periodFrom=2027-04-01&periodTo=2027-06-30&ownerId=u2&status=at_risk',
      ),
    );
  });

  it('lets an admin create one', async () => {
    const { xfetch } = setup('ADMIN', {}, { '/api/teams/t1/objectives': { data: [] } });

    await expect.element(page.getByTestId('objectives-none')).toBeVisible();
    await userEvent.click(page.getByTestId('objective-create'));
    await userEvent.fill(page.getByRole('dialog').getByLabelText('Objective', { exact: true }), 'Grow the squad');
    await userEvent.selectOptions(page.getByRole('dialog').getByLabelText('Quarter', { exact: true }), '2027-Q2');
    await expect.element(page.getByRole('dialog').getByLabelText('Rolls up to')).toBeVisible();
    await userEvent.selectOptions(page.getByRole('dialog').getByLabelText('Rolls up to'), 'p1');
    await userEvent.click(page.getByTestId('objective-save'));

    expect(xfetch).toHaveBeenCalledWith('/api/teams/t1/objectives', {
      method: 'POST',
      body: {
        title: 'Grow the squad',
        description: '',
        ownerId: '',
        parentId: 'p1',
        periodKind: 'quarter',
        periodStart: '2027-04-01',
        periodEnd: '2027-06-30',
      },
    });
  });

  it('sends the dates of a custom period', async () => {
    const { xfetch } = setup('ADMIN', {}, { '/api/teams/t1/objectives': { data: [] } });

    await userEvent.click(page.getByTestId('objective-create'));
    await userEvent.fill(page.getByRole('dialog').getByLabelText('Objective', { exact: true }), 'Launch');
    await userEvent.selectOptions(page.getByRole('dialog').getByLabelText('Period', { exact: true }), 'custom');
    await userEvent.fill(page.getByTestId('objective-start'), '2027-02-10');
    await userEvent.fill(page.getByTestId('objective-end'), '2027-05-03');
    await userEvent.click(page.getByTestId('objective-save'));

    expect(xfetch).toHaveBeenCalledWith(
      '/api/teams/t1/objectives',
      expect.objectContaining({
        body: expect.objectContaining({ periodKind: 'custom', periodStart: '2027-02-10', periodEnd: '2027-05-03' }),
      }),
    );
  });

  it('tells when a subscription is needed', async () => {
    const xfetch = vi.fn((url: string, config?: any) =>
      config?.method
        ? Promise.reject([
            new Error(),
            { status: 403, json: () => Promise.resolve({ error: 'TEAM_SUBSCRIPTION_REQUIRED' }) },
          ])
        : ok(url === '/api/teams/t1' ? { data: { team: { name: 'Core' }, teamRole: 'ADMIN' } } : { data: [] }),
    );
    const notifications = { success: vi.fn(), danger: vi.fn() } as any;
    render(Objectives, { xfetch, notifications, router: { route: vi.fn() }, teamId: 't1' });

    await userEvent.click(page.getByTestId('objective-create'));
    await userEvent.fill(page.getByRole('dialog').getByLabelText('Objective', { exact: true }), 'Grow');
    await userEvent.click(page.getByTestId('objective-save'));

    await vi.waitFor(() =>
      expect(notifications.danger).toHaveBeenCalledWith('A subscription is needed to change objectives.'),
    );
  });

  it('shows an objective with its key results, check-ins and what rolls up to it', async () => {
    setup(
      'MEMBER',
      { objectiveId: 'o1' },
      {
        '/api/teams/t1/objectives/o1': {
          data: detail({
            statusNote: 'Hiring slipped',
            status: 'at_risk',
            childCount: 2,
            children: [objective('c1', 'Hire two', { progress: 1 })],
            updates: [
              {
                id: 'up1',
                userName: 'Ann',
                status: 'at_risk',
                note: 'Behind on hiring',
                progress: 0.4,
                keyResults: [{ keyResultId: 'k1', title: 'Signups', value: 4 }],
                createdAt: '2027-01-20T10:00:00Z',
              },
            ],
          }),
        },
      },
    );

    await expect.element(page.getByTestId('objective-title')).toHaveTextContent('Grow the squad');
    await expect.element(page.getByTestId('objective-status').first()).toHaveTextContent('At risk');
    await expect.element(page.getByTestId('objective-status-note')).toHaveTextContent('Hiring slipped');
    await expect.element(page.getByTestId('objective-parent')).toHaveTextContent('Grow the division');
    await expect.element(page.getByTestId('key-result-title')).toHaveTextContent('Signups');
    await expect.element(page.getByTestId('key-result-value')).toHaveTextContent('5 / 10 users');
    await expect.element(page.getByTestId('key-result-percent')).toHaveTextContent('50%');
    await expect
      .element(page.getByRole('link', { name: 'Hire two' }))
      .toHaveAttribute('href', '/team/t1/objectives/c1');
    await expect
      .element(page.getByTestId('objective-children-hidden'))
      .toHaveTextContent("1 more that you can't open.");
    await expect.element(page.getByTestId('objective-update')).toHaveTextContent('Behind on hiring');
    await expect.element(page.getByTestId('objective-update')).toHaveTextContent('Signups: 4');
    expect(page.getByTestId('objective-check-in').query()).toBeNull();
    expect(page.getByTestId('key-result-add').query()).toBeNull();
    expect(page.getByTestId('objective-edit').query()).toBeNull();
  });

  it('shows what a computed key result counts, and only counts what the person cannot open', async () => {
    setup(
      'MEMBER',
      { objectiveId: 'o1' },
      {
        '/api/teams/t1/objectives/o1': {
          data: detail({
            keyResults: [
              keyResult('k2', {
                title: 'Ship the tickets',
                source: 'items',
                unit: '%',
                targetValue: 100,
                currentValue: 50,
                progress: 0.5,
                workTotal: 4,
                workDone: 2,
                hiddenCount: 2,
                linked: [
                  {
                    id: 'i1',
                    key: 'APP-1',
                    title: 'Fix the invoice',
                    projectId: 'p1',
                    detail: 'Storefront',
                    done: 1,
                    total: 1,
                  },
                  { id: 'i2', key: 'APP-2', title: 'Fix the cart', projectId: 'p1', done: 0, total: 1 },
                ],
              }),
            ],
          }),
        },
      },
    );

    await expect.element(page.getByTestId('key-result-value')).toHaveTextContent('2 of 4 done');
    await expect
      .element(page.getByRole('link', { name: 'Fix the invoice' }))
      .toHaveAttribute('href', '/projects/p1/items/i1');
    expect(page.getByTestId('key-result-work-row').elements()).toHaveLength(2);
    await expect.element(page.getByTestId('key-result-hidden')).toHaveTextContent("2 linked that you can't open");
    expect(page.getByTestId('key-result-link').query()).toBeNull();
  });

  it('shows the initiatives a key result counts, linking to each one', async () => {
    setup(
      'MEMBER',
      { objectiveId: 'o1' },
      {
        '/api/teams/t1/objectives/o1': {
          data: detail({
            keyResults: [
              keyResult('k3', {
                title: 'Land the initiatives',
                source: 'initiatives',
                unit: '%',
                targetValue: 100,
                currentValue: 25,
                progress: 0.25,
                workTotal: 4,
                workDone: 1,
                hiddenCount: 1,
                linked: [
                  { id: 'n1', title: 'Launch payments', detail: 'Core', teamId: 't1', done: 1, total: 3 },
                  { id: 'n2', title: 'Move platform', detail: 'Acme', organizationId: 'org1', done: 0, total: 1 },
                ],
              }),
            ],
          }),
        },
      },
    );

    await expect
      .element(page.getByRole('link', { name: 'Launch payments' }))
      .toHaveAttribute('href', '/team/t1/initiatives/n1');
    await expect
      .element(page.getByRole('link', { name: 'Move platform' }))
      .toHaveAttribute('href', '/organization/org1/initiatives/n2');
    await expect.element(page.getByTestId('key-result-hidden')).toBeVisible();
  });

  it('lets an admin add a key result, link work and unlink it', async () => {
    const { xfetch } = setup(
      'ADMIN',
      { objectiveId: 'o1' },
      {
        '/api/teams/t1/objectives/o1': {
          data: detail({
            keyResults: [
              keyResult('k2', {
                title: 'Ship',
                source: 'releases',
                workTotal: 3,
                workDone: 1,
                linked: [{ id: 'r1', title: '1.0', projectId: 'p1', done: 1, total: 3 }],
              }),
            ],
          }),
        },
        '/api/teams/t1/objectives/o1/key-results/k2/candidates?q=': {
          data: [{ id: 'r2', title: '2.0', projectId: 'p1' }],
        },
      },
    );

    await userEvent.click(page.getByTestId('key-result-add'));
    await userEvent.fill(page.getByRole('dialog').getByLabelText('Key result', { exact: true }), 'Signups');
    await userEvent.fill(page.getByRole('dialog').getByLabelText('Target'), '50');
    await userEvent.click(page.getByTestId('key-result-save'));
    expect(xfetch).toHaveBeenCalledWith('/api/teams/t1/objectives/o1/key-results', {
      method: 'POST',
      body: { title: 'Signups', source: 'manual', unit: '', startValue: 0, targetValue: 50, currentValue: 0 },
    });

    await userEvent.click(page.getByTestId('key-result-link'));
    await userEvent.click(page.getByTestId('key-result-candidate'));
    expect(xfetch).toHaveBeenCalledWith('/api/teams/t1/objectives/o1/key-results/k2/related', {
      method: 'POST',
      body: { id: 'r2' },
    });

    await userEvent.click(page.getByRole('button', { name: 'Unlink 1.0' }));
    expect(xfetch).toHaveBeenCalledWith('/api/teams/t1/objectives/o1/key-results/k2/related/r1', { method: 'DELETE' });
  });

  it('lets the owner check in with new values for manual key results', async () => {
    const { xfetch } = setup(
      'MEMBER',
      { objectiveId: 'o1' },
      { '/api/teams/t1/objectives/o1': { data: detail({ canCheckIn: true }) } },
    );

    await userEvent.click(page.getByTestId('objective-check-in'));
    await userEvent.selectOptions(page.getByRole('dialog').getByLabelText('Status'), 'off_track');
    await userEvent.fill(page.getByRole('dialog').getByLabelText(/Signups/), '8');
    await userEvent.fill(page.getByRole('dialog').getByLabelText('What changed since the last check-in?'), 'Big week');
    await userEvent.click(page.getByTestId('objective-check-in-save'));

    expect(xfetch).toHaveBeenCalledWith('/api/teams/t1/objectives/o1/updates', {
      method: 'POST',
      body: { status: 'off_track', note: 'Big week', keyResults: [{ keyResultId: 'k1', value: 8 }] },
    });
  });

  it('records only the key results that moved', async () => {
    const { xfetch } = setup(
      'MEMBER',
      { objectiveId: 'o1' },
      { '/api/teams/t1/objectives/o1': { data: detail({ canCheckIn: true }) } },
    );

    await userEvent.click(page.getByTestId('objective-check-in'));
    await userEvent.click(page.getByTestId('objective-check-in-save'));

    expect(xfetch).toHaveBeenCalledWith('/api/teams/t1/objectives/o1/updates', {
      method: 'POST',
      body: { status: 'on_track', note: '', keyResults: [] },
    });
  });

  it('lists the objectives of an organization, with those of its teams', async () => {
    const { xfetch } = setup(
      'MEMBER',
      { teamId: undefined, organizationId: 'org1' },
      {
        '/api/organizations/org1': { data: { organization: { name: 'Acme' }, role: 'ADMIN' } },
        '/api/organizations/org1/teams?limit=100': {
          data: [
            { id: 't1', name: 'Core' },
            { id: 't2', name: 'Edge' },
          ],
        },
        '/api/organizations/org1/objectives': {
          data: [
            objective('o1', 'Grow the squad'),
            objective('o2', 'Grow the company', { teamId: undefined, organizationId: 'org1', scopeName: 'Acme' }),
          ],
        },
      },
    );

    await expect
      .element(page.getByRole('link', { name: 'Grow the company' }))
      .toHaveAttribute('href', '/organization/org1/objectives/o2');
    await expect
      .element(page.getByRole('link', { name: 'Grow the squad' }))
      .toHaveAttribute('href', '/team/t1/objectives/o1');

    await userEvent.selectOptions(page.getByTestId('objectives-filter-team'), 't2');
    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledWith('/api/organizations/org1/objectives?teamIdFilter=t2'));
  });
});
