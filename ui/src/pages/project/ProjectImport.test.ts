import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';

import { user } from '../../stores';
import ProjectImport from './ProjectImport.svelte';

const json = (data: unknown, meta: unknown = {}) => Promise.resolve({ json: () => Promise.resolve({ data, meta }) });

const summary = {
  total: 3,
  truncated: false,
  types: [{ name: 'Task', count: 3 }],
  statuses: [{ name: 'Open', count: 3, category: 'todo' }],
  priorities: [],
  people: [],
  findings: [],
};

const options = {
  suggested: { types: { Task: 't1' }, statuses: { Open: 's1' }, priorities: {}, people: {} },
  saved: null,
  types: [{ id: 't1', name: 'Story', key: 't1', isGlobal: false, hierarchyLevel: 1 }],
  statuses: [{ id: 's1', name: 'To do', key: 's1', isGlobal: false, hierarchyLevel: 0 }],
  priorities: [],
  users: [],
};

const base = '/api/projects/p1/imports';

type Answers = Record<string, () => Promise<unknown>>;

function setup(current: unknown, answers: Answers = {}, canManage = true, paid: boolean | undefined = true) {
  user.create({ id: 'u1', name: 'Admin', rank: 'REGISTERED' } as any);
  const xfetch = vi.fn((url: string, init?: { method?: string }) => {
    const key = `${init?.method ?? 'GET'} ${url}`;
    if (answers[key]) return answers[key]();
    if (url === '/api/projects/p1') return json({ id: 'p1', name: 'Mobile', projectKey: 'APP' }, { canManage, paid });
    if (url === `${base}/current`) return json(current);
    if (url === '/api/users/u1/connections') return json([]);
    if (url === `${base}/i1/mapping`) return json(options);
    return json(null);
  });
  const router = { route: vi.fn() };
  render(ProjectImport, {
    xfetch: xfetch as any,
    router,
    notifications: { danger: vi.fn(), success: vi.fn() } as any,
    projectId: 'p1',
  });

  return { xfetch, router };
}

const imported = (change: object) => ({
  id: 'i1',
  projectId: 'p1',
  containerKey: 'ABC',
  state: 'ready',
  reason: '',
  scanned: 3,
  summary,
  mapping: null,
  progress: null,
  ...change,
});

describe('ProjectImport', () => {
  it('starts with choosing where to read from, when there is no import', async () => {
    setup({});

    await expect.element(page.getByTestId('import-start')).toBeInTheDocument();
    expect(page.getByTestId('import-mapping').query()).toBeNull();
  });

  it('goes back to the match for an import whose issues are read', async () => {
    setup(imported({}));

    await expect.element(page.getByTestId('import-mapping')).toBeInTheDocument();
    await expect.element(page.getByTestId('map-type-Task')).toHaveValue('t1');
  });

  it('shows how far an import has got, and looks again until it has ended', async () => {
    let calls = 0;
    const { xfetch } = setup(imported({ state: 'scanning', scanned: 40, summary: null }), {
      [`GET ${base}/i1`]: () => {
        calls++;
        return json(imported({ state: 'done', progress: { pending: 0, created: 3, skipped: 0, failed: 0 } }));
      },
    });

    await expect.element(page.getByTestId('import-progress')).toHaveTextContent('40 issues read so far');
    await vi.waitFor(() => expect(page.getByTestId('import-report').query()).not.toBeNull(), { timeout: 5000 });

    expect(calls).toBeGreaterThan(0);
    expect(page.getByTestId('import-progress').query()).toBeNull();
    // an import that has ended is not looked at again
    const looked = (xfetch.mock.calls as any[]).filter(call => call[0] === `${base}/i1`).length;
    await new Promise(resolve => setTimeout(resolve, 2500));
    expect((xfetch.mock.calls as any[]).filter(call => call[0] === `${base}/i1`).length).toBe(looked);
  });

  it('reports how an import ended, and lets another be started', async () => {
    setup(imported({ state: 'done', progress: { pending: 0, created: 3, skipped: 0, failed: 0 } }));

    await expect.element(page.getByTestId('import-report')).toHaveTextContent('3 made');
    expect(page.getByTestId('import-start').query()).toBeNull();

    await page.getByTestId('import-again').click();

    await expect.element(page.getByTestId('import-start')).toBeInTheDocument();
  });

  it('cancels an import that is going, and says so', async () => {
    const { xfetch } = setup(imported({}), {
      [`DELETE ${base}/i1`]: () => json(null),
      [`GET ${base}/i1`]: () => json(imported({ state: 'cancelled' })),
    });
    await expect.element(page.getByTestId('import-mapping')).toBeInTheDocument();

    await page.getByTestId('import-cancel').click();

    await expect.element(page.getByText('The import was cancelled.', { exact: false })).toBeInTheDocument();
    expect(xfetch).toHaveBeenCalledWith(`${base}/i1`, { method: 'DELETE' });
  });

  it('says a subscription is needed, instead of offering to start, when the owner has none', async () => {
    setup({}, {}, true, false);

    await expect.element(page.getByTestId('import-subscribe')).toBeInTheDocument();
    expect(page.getByTestId('import-start').query()).toBeNull();
  });

  it('offers to start when the owner is subscribed, or when the server does not say', async () => {
    setup({}, {}, true, undefined);

    await expect.element(page.getByTestId('import-start')).toBeInTheDocument();
    expect(page.getByTestId('import-subscribe').query()).toBeNull();
  });

  it('still shows an import that is under way when the subscription has ended, which can not be run', async () => {
    setup(imported({}), {}, true, false);

    await expect.element(page.getByTestId('import-subscribe')).toBeInTheDocument();
    await expect.element(page.getByTestId('import-mapping')).toBeInTheDocument();
    await expect.element(page.getByTestId('import-run')).toBeDisabled();
  });

  it('does not offer another import to an owner that has no subscription', async () => {
    setup(imported({ state: 'done', progress: { pending: 0, created: 3, skipped: 0, failed: 0 } }), {}, true, false);

    await expect.element(page.getByTestId('import-report')).toBeInTheDocument();
    expect(page.getByTestId('import-again').query()).toBeNull();
    expect(page.getByTestId('import-start').query()).toBeNull();
  });

  it('is for those who can manage the project', async () => {
    const { router } = setup({}, {}, false);

    await vi.waitFor(() => expect(router.route).toHaveBeenCalledWith('/projects/p1'));
    expect(page.getByTestId('import-start').query()).toBeNull();
  });
});
