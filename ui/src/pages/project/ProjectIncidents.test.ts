import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import ProjectIncidents from './ProjectIncidents.svelte';
import { user } from '../../stores';

const status = (name: string, category: string) => ({
  name,
  key: name.toLowerCase(),
  isGlobal: true,
  color: '',
  category,
});
const summary = (id: string, title: string, extra: Record<string, unknown> = {}) => ({
  id,
  projectId: 'p1',
  projectName: 'App',
  itemKey: id.toUpperCase(),
  title,
  status: status('Resolved', 'done'),
  archived: false,
  severity: 'sev2',
  detectedAt: '2026-12-10T10:00:00Z',
  resolvedAt: '2026-12-10T12:00:00Z',
  timeToResolveSeconds: 7200,
  hasPostmortem: true,
  ...extra,
});

const report = {
  days: 90,
  total: 3,
  open: 1,
  resolved: 2,
  meanTimeToDetectSeconds: 600,
  meanTimeToResolveSeconds: 5400,
  bySeverity: [
    { severity: 'sev1', count: 1, meanTimeToResolveSeconds: 3600 },
    { severity: 'sev2', count: 1, meanTimeToResolveSeconds: 7200 },
    { severity: 'sev3', count: 1, meanTimeToResolveSeconds: null },
    { severity: 'sev4', count: 0, meanTimeToResolveSeconds: null },
  ],
  byMonth: [
    { month: '2026-11', count: 1, meanTimeToResolveSeconds: 3600 },
    { month: '2026-12', count: 2, meanTimeToResolveSeconds: 7200 },
  ],
  repeatServices: [{ id: 's1', name: 'Checkout', count: 2 }],
  incidents: [
    summary('inc-3', 'Checkout errors again', {
      status: status('Investigating', 'in_progress'),
      resolvedAt: null,
      timeToResolveSeconds: null,
      hasPostmortem: false,
      severity: 'sev3',
    }),
    summary('inc-2', 'Search is slow'),
    summary('inc-1', 'Checkout is down', { severity: 'sev1' }),
  ],
  incidentsTruncated: false,
};

function setup({ data = report as any } = {}) {
  const xfetch = vi.fn((url: string) => {
    const responses: Record<string, any> = {
      '/api/projects/p1': { data: { name: 'App' }, meta: {} },
      '/api/projects/p1/item-options': { data: { types: [], statuses: [], priorities: [] } },
      '/api/projects/p1/assignable-users': { data: [] },
      '/api/projects/p1/item-labels': { data: [] },
      '/api/projects/p1/releases': { data: [] },
      '/api/projects/p1/sprints': { data: [] },
    };
    const body = url.startsWith('/api/projects/p1/incidents/report') ? { data } : responses[url];

    return Promise.resolve({ json: () => Promise.resolve(body) } as Response);
  });
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  render(ProjectIncidents, { xfetch, notifications, router: { route: vi.fn() }, projectId: 'p1' });

  return { xfetch, notifications };
}

describe('ProjectIncidents', () => {
  beforeEach(() => {
    user.create({ id: 'u1', name: 'Sam', rank: 'REGISTERED' } as any);
  });

  it('summarizes the incidents and how long they took', async () => {
    setup();

    await expect.element(page.getByTestId('incidents-total')).toHaveTextContent('3');
    await expect.element(page.getByTestId('incidents-open')).toHaveTextContent('1');
    await expect.element(page.getByTestId('incidents-mttd')).toHaveTextContent('10m');
    await expect.element(page.getByTestId('incidents-mttr')).toHaveTextContent('1h 30m');
  });

  it('counts them by severity, with the severities that had none', async () => {
    setup();

    await expect.element(page.getByTestId('incidents-severity-sev1')).toHaveTextContent('SEV1 · Critical');
    await expect.element(page.getByTestId('incidents-severity-sev1')).toHaveTextContent('1 · mean 1h');
    await expect.element(page.getByTestId('incidents-severity-sev4')).toHaveTextContent('0');
  });

  it('names the services that had incidents again and again', async () => {
    setup();

    await expect.element(page.getByTestId('incidents-repeat-service')).toHaveTextContent('Checkout');
    await expect.element(page.getByTestId('incidents-repeat-service')).toHaveTextContent('2 incidents');
  });

  it('lists the incidents with a link to each', async () => {
    setup();

    const rows = page.getByTestId('incidents-row');
    await expect.element(rows.first()).toHaveTextContent('INC-3 Checkout errors again');
    await expect.element(rows.first()).toHaveTextContent('Open');
    await expect
      .element(rows.nth(2).getByRole('link', { name: /INC-1/ }))
      .toHaveAttribute('href', '/projects/p1/items/inc-1');
  });

  it('reads the period that is chosen', async () => {
    const { xfetch } = setup();

    await userEvent.selectOptions(page.getByTestId('incidents-period'), '30');

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/incidents/report?days=30'));
  });

  it('says when there were none', async () => {
    setup({ data: { ...report, total: 0, open: 0, resolved: 0, incidents: [], byMonth: [], repeatServices: [] } });

    await expect.element(page.getByTestId('incidents-empty')).toBeVisible();
  });
});
