import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import ProjectTraceability from './ProjectTraceability.svelte';
import { user } from '../../stores';

const status = (name: string, category: string) => ({
  name,
  key: name.toLowerCase(),
  isGlobal: false,
  color: '',
  category,
});
const linked = (
  id: string,
  title: string,
  statusName = 'Approved',
  category = 'todo',
  extra: Record<string, any> = {},
) => ({
  id,
  projectId: 'p1',
  projectName: 'App',
  itemKey: id.toUpperCase(),
  title,
  status: status(statusName, category),
  archived: false,
  ...extra,
});
const coverage = (requirements: number, withWork: number, workDone: number, verified: number) => ({
  requirements,
  withWork,
  workDone,
  verified,
  percent: requirements ? Math.floor((workDone * 100) / requirements) : 0,
});
const requirement = (id: string, title: string, extra: Record<string, any> = {}) => ({
  ...linked(id, title),
  releaseId: '',
  releaseName: '',
  work: [],
  workTotal: 0,
  workDone: 0,
  progress: 0,
  verified: false,
  children: 0,
  gap: 'noWork',
  ...extra,
});

const report = {
  coverage: coverage(3, 2, 1, 1),
  releases: [
    { releaseId: 'r1', releaseName: '1.0', ...coverage(1, 1, 1, 1) },
    { releaseId: '', releaseName: '', ...coverage(2, 1, 0, 0) },
  ],
  requirements: [
    requirement('req-1', 'Sign in', {
      releaseId: 'r1',
      releaseName: '1.0',
      work: [{ ...linked('app-4', 'Login form', 'Done', 'done'), kind: 'satisfies' }],
      workTotal: 1,
      workDone: 1,
      progress: 100,
      verified: true,
      gap: '',
    }),
    requirement('req-2', 'Export data', { gap: 'noWork' }),
    requirement('req-3', 'Sign out', {
      work: [
        { ...linked('app-5', 'Logout', 'Done', 'done'), kind: 'satisfies' },
        { ...linked('app-6', 'Clear session', 'To do'), kind: 'satisfies' },
      ],
      workTotal: 2,
      workDone: 1,
      progress: 50,
      children: 1,
      gap: 'workNotDone',
    }),
  ],
  withoutRequirement: [linked('app-9', 'Tidy the footer', 'To do')],
  withoutRequirementTruncated: false,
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
    const body = url.startsWith('/api/projects/p1/traceability') ? { data } : responses[url];

    return Promise.resolve({ json: () => Promise.resolve(body) } as Response);
  });
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  render(ProjectTraceability, { xfetch, notifications, router: { route: vi.fn() }, projectId: 'p1' });

  return { xfetch, notifications };
}

describe('ProjectTraceability', () => {
  beforeEach(() => {
    user.create({ id: 'u1', name: 'Sam', rank: 'REGISTERED' } as any);
  });

  it('summarizes how much of the requirements is built', async () => {
    setup();

    await expect.element(page.getByTestId('traceability-requirements')).toHaveTextContent('3');
    await expect.element(page.getByTestId('traceability-with-work')).toHaveTextContent('2');
    await expect.element(page.getByTestId('traceability-work-done')).toHaveTextContent('1 (33%)');
    await expect.element(page.getByTestId('traceability-verified')).toHaveTextContent('1');
    await expect.element(page.getByTestId('traceability-releases')).toHaveTextContent('1.0');
    await expect.element(page.getByTestId('traceability-releases')).toHaveTextContent('No release');
  });

  it('lists each requirement with its work and progress', async () => {
    setup();

    const rows = page.getByTestId('traceability-row');
    await expect.element(rows.first()).toHaveTextContent('REQ-1 Sign in');
    await expect
      .element(rows.first().getByRole('link', { name: 'APP-4' }))
      .toHaveAttribute('href', '/projects/p1/items/app-4');
    await expect.element(rows.nth(1)).toHaveTextContent('No work yet');
    await expect.element(rows.nth(2)).toHaveTextContent('1/2');
    await expect.element(rows.nth(2)).toHaveTextContent('1 derived');
  });

  it('narrows the list to the gaps', async () => {
    setup();

    await userEvent.click(page.getByTestId('traceability-view-noWork'));
    await expect.element(page.getByTestId('traceability-row')).toHaveLength(1);
    await expect.element(page.getByTestId('traceability-row')).toHaveTextContent('Export data');

    await userEvent.click(page.getByTestId('traceability-view-workNotDone'));
    await expect.element(page.getByTestId('traceability-row')).toHaveTextContent('Sign out');

    await userEvent.click(page.getByTestId('traceability-view-noRequirement'));
    await expect.element(page.getByTestId('traceability-without-requirement')).toHaveTextContent('Tidy the footer');
  });

  it('asks again for one release', async () => {
    const { xfetch } = setup();
    await expect.element(page.getByTestId('traceability-requirements')).toBeVisible();

    await userEvent.selectOptions(page.getByRole('combobox', { name: 'Release' }), 'none');
    expect(xfetch).toHaveBeenLastCalledWith('/api/projects/p1/traceability?releaseId=none');
  });

  it('shows what the test cases of a requirement say', async () => {
    const tested = requirement('req-1', 'Sign in', {
      verdict: 'failed',
      tests: [{ id: 'c1', title: 'Sign in with a passkey', status: 'passed', changedSinceRun: true }],
    });
    setup({ data: { ...report, requirements: [tested] } });

    const cell = page.getByTestId('traceability-tests');
    await expect.element(cell).toHaveTextContent('Failed');
    await expect.element(cell).toHaveTextContent('Changed since run');
    await expect
      .element(cell.getByRole('link', { name: 'Sign in with a passkey' }))
      .toHaveAttribute('href', '/projects/p1/tests/c1');
  });

  it('exports the report as it is filtered', async () => {
    const { xfetch } = setup();
    await expect.element(page.getByTestId('traceability-requirements')).toBeVisible();
    globalThis.URL.createObjectURL = vi.fn(() => 'blob:x');
    globalThis.URL.revokeObjectURL = vi.fn();
    xfetch.mockImplementationOnce(() =>
      Promise.resolve({
        headers: new Headers({ 'Content-Disposition': 'attachment; filename="traceability-2027-01-01.csv"' }),
        blob: () => Promise.resolve(new Blob(['x'])),
      } as Response),
    );

    await userEvent.click(page.getByTestId('traceability-export'));

    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/traceability/export');
  });

  it('says how to start when there are no requirements', async () => {
    setup({
      data: { ...report, coverage: coverage(0, 0, 0, 0), releases: [], requirements: [], withoutRequirement: [] },
    });

    await expect.element(page.getByTestId('traceability-empty')).toBeVisible();
  });
});
