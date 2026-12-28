import { beforeEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';

import ProjectTestPlan from './ProjectTestPlan.svelte';
import ProjectTestRun from './ProjectTestRun.svelte';
import ProjectTestRunCase from './ProjectTestRunCase.svelte';
import { user } from '../../stores';

const answer = (data: unknown, meta: unknown = {}) => Promise.resolve(new Response(JSON.stringify({ data, meta })));

const run = {
  id: 'r1',
  planId: 'pl1',
  planName: 'Smoke',
  build: '1.2',
  environment: '',
  closedAt: null as string | null,
  createdAt: '2026-01-01T00:00:00Z',
  counts: { passed: 0, failed: 0, blocked: 0, skipped: 0, notRun: 1 },
};

const testCase = { id: 'c1', title: 'Sign in', preconditions: '', steps: [], revision: 3, archivedAt: null };

function server(overrides: Record<string, unknown> = {}) {
  return vi.fn((url: string, options?: { method?: string; body?: unknown }) => {
    const path = url.replace('/api/projects/p1', '');
    const answers: Record<string, unknown> = {
      '/test-cases': [testCase],
      '/releases': [{ id: 'rel1', name: '2.0' }],
      '/sprints': [],
      '/assignable-users': [{ id: 'u2', name: 'Grace' }],
      '/test-plans': { id: 'pl2' },
      '/test-runs/r1': {
        ...run,
        cases: [{ caseId: 'c1', title: 'Sign in', priority: 'high', status: '', assigneeId: '', assigneeName: '' }],
      },
      '/test-runs/r1/cases/c1': { run, case: testCase, results: [] },
      ...overrides,
    };
    return answer(answers[path] ?? {}, path === '' ? { role: 'MEMBER' } : {});
  });
}

const props = (xfetch: ReturnType<typeof server>) => ({
  xfetch: xfetch as any,
  router: { route: vi.fn() },
  notifications: { danger: vi.fn(), success: vi.fn() } as any,
  projectId: 'p1',
});

describe('test plans and runs', () => {
  beforeEach(() => {
    user.create({ id: 'u1', name: 'Tess', rank: 'REGISTERED' } as any);
  });

  it('makes a plan of the chosen cases for a release', async () => {
    const xfetch = server();
    const given = props(xfetch);
    render(ProjectTestPlan, { ...given, planId: 'new' });

    await page.getByLabelText('Name').fill('Smoke');
    await page.getByLabelText('Release or sprint').selectOptions('release:rel1');
    await page.getByLabelText('Sign in').click();
    await page.getByTestId('test-plan-save').click();

    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/test-plans', {
      method: 'POST',
      body: { name: 'Smoke', releaseId: 'rel1', sprintId: '', caseIds: ['c1'] },
    });
  });

  it('closes a run', async () => {
    const xfetch = server();
    render(ProjectTestRun, { ...props(xfetch), runId: 'r1' });

    await page.getByTestId('test-run-close').click();

    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/test-runs/r1/closed', { method: 'PUT', body: undefined });
  });

  it('assigns a case', async () => {
    const xfetch = server();
    render(ProjectTestRun, { ...props(xfetch), runId: 'r1' });

    await page.getByLabelText('Who runs Sign in').selectOptions('u2');

    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/test-runs/r1/cases/c1/assignee', {
      method: 'PUT',
      body: { userId: 'u2' },
    });
  });

  it('records a result against the revision read', async () => {
    const xfetch = server();
    render(ProjectTestRunCase, { ...props(xfetch), runId: 'r1', caseId: 'c1' });

    await page.getByTestId('test-record-passed').click();

    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/test-runs/r1/cases/c1/results', {
      method: 'POST',
      body: { status: 'passed', note: '', revision: 3 },
    });
  });

  it('links an existing bug to a failure', async () => {
    const result = {
      id: 'res1',
      status: 'failed',
      note: '',
      title: 'Sign in',
      preconditions: '',
      steps: [],
      caseRevision: 3,
      recordedByName: 'Tess',
      createdAt: '2026-01-01T00:00:00Z',
      caseFiles: [],
      files: [],
      bugs: [],
    };
    const xfetch = server({
      '/test-runs/r1/cases/c1': { run, case: testCase, results: [result], releaseId: '', sprintId: '' },
      '/items?search=blank&limit=20': [{ id: 'i9', itemKey: 'SHOP-9', title: 'Blank page' }],
    });
    render(ProjectTestRunCase, { ...props(xfetch), runId: 'r1', caseId: 'c1' });

    await page.getByLabelText('Link existing bug').fill('blank');
    await page.getByTestId('test-item-option').click();

    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/test-runs/r1/results/res1/bugs', {
      method: 'POST',
      body: { itemId: 'i9' },
    });
  });

  it('can’t record in a closed run', async () => {
    const closed = { ...run, closedAt: '2026-01-02T00:00:00Z' };
    const xfetch = server({ '/test-runs/r1/cases/c1': { run: closed, case: testCase, results: [] } });
    render(ProjectTestRunCase, { ...props(xfetch), runId: 'r1', caseId: 'c1' });

    await expect.element(page.getByRole('heading', { name: 'Sign in' })).toBeInTheDocument();
    expect(page.getByTestId('test-record-passed').query()).toBeNull();
  });
});
