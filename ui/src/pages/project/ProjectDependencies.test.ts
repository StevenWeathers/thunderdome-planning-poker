import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import ProjectDependencies from './ProjectDependencies.svelte';
import { user } from '../../stores';

const lookups = { types: [], statuses: [], priorities: [] };

const node = (key: string, extra: Record<string, any> = {}) => ({
  id: key,
  projectId: 'p1',
  projectName: 'App',
  itemKey: key,
  title: `Title ${key}`,
  status: { name: 'Open', key: 'open', isGlobal: true, color: '', category: 'todo' },
  archived: false,
  restricted: false,
  type: 'Story',
  assignees: [],
  labels: [],
  storyPoints: '',
  estimateHours: 0,
  done: false,
  blockedBy: [],
  blocksCount: 0,
  inCycle: false,
  onCriticalPath: false,
  ...extra,
});

// APP-1 blocks APP-2, which blocks APP-3, and SEC-9 is out of reach
const graph = {
  nodes: [
    node('APP-1', { blocksCount: 2, onCriticalPath: true, estimateHours: 4, assignees: [{ id: 'u1', name: 'Sam' }] }),
    node('APP-2', {
      blocksCount: 1,
      onCriticalPath: true,
      blockedBy: ['APP-1', 'SEC-9'],
      labels: ['api'],
      type: 'Bug',
    }),
    node('APP-3', { onCriticalPath: true, blockedBy: ['APP-2'] }),
    node('SEC-9', {
      restricted: true,
      title: '',
      type: '',
      projectId: '',
      projectName: '',
      blocksCount: 1,
    }),
  ],
  edges: [
    { from: 'APP-1', to: 'APP-2' },
    { from: 'APP-2', to: 'APP-3' },
    { from: 'SEC-9', to: 'APP-2' },
  ],
  cycles: [] as string[][],
  criticalPath: ['APP-1', 'APP-2', 'APP-3'],
  criticalPathHours: 4,
  criticalPathUnestimated: 2,
  truncated: false,
};

function setup({ data = graph as any, fail = false } = {}) {
  const xfetch = vi.fn((url: string) => {
    if (url.startsWith('/api/projects/p1/dependency-graph') && fail) {
      return Promise.reject([new Error('no'), { status: 500 }]);
    }
    const responses: Record<string, any> = {
      '/api/projects/p1': { data: { name: 'App' }, meta: { canManage: false } },
      '/api/projects/p1/item-options': { data: lookups },
      '/api/projects/p1/assignable-users': { data: [] },
      '/api/projects/p1/item-labels': { data: [] },
      '/api/projects/p1/releases': { data: [{ id: 'r1', name: 'v1.0' }] },
      '/api/projects/p1/sprints': { data: [] },
    };
    const body = url.startsWith('/api/projects/p1/dependency-graph')
      ? { data }
      : (responses[url] ?? { data: [], meta: { count: 0 } });

    return Promise.resolve({ json: () => Promise.resolve(body) } as Response);
  });
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  render(ProjectDependencies, { xfetch, notifications, router: { route: vi.fn() }, projectId: 'p1' });

  return { xfetch, notifications };
}

const graphCalls = (xfetch: ReturnType<typeof vi.fn>) =>
  xfetch.mock.calls.map(call => call[0] as string).filter(url => url.includes('dependency-graph'));

describe('ProjectDependencies', () => {
  beforeEach(() => {
    user.create({ id: 'u1', name: 'Sam', rank: 'REGISTERED' } as any);
    window.history.replaceState(null, '', '/');
  });

  it('draws the items and the links between them', async () => {
    const { xfetch } = setup();

    await expect.element(page.getByTestId('dependency-chart')).toBeVisible();
    expect(page.getByTestId('dependency-node').elements()).toHaveLength(4);
    expect(page.getByTestId('dependency-edge').elements()).toHaveLength(3);
    expect(graphCalls(xfetch)).toEqual(['/api/projects/p1/dependency-graph?scope=project']);
  });

  it('shows the critical path with its estimate', async () => {
    setup();

    const panel = page.getByTestId('dependency-critical-path');
    await expect.element(panel).toHaveTextContent('APP-1');
    await expect.element(panel).toHaveTextContent('APP-3');
    await expect.element(panel).toHaveTextContent('3 items in a row, 4 h estimated');
    await expect.element(panel).toHaveTextContent('2 without an estimate');
  });

  it('names what blocks the most work', async () => {
    setup();

    const panel = page.getByTestId('dependency-top-blockers');
    await expect.element(panel).toHaveTextContent('APP-1');
    await expect.element(panel).toHaveTextContent('Blocks 2');
  });

  it('lists the cycles', async () => {
    setup({
      data: {
        ...graph,
        cycles: [['APP-1', 'APP-2']],
        criticalPath: [],
        nodes: graph.nodes.map(n => ({ ...n, inCycle: true })),
      },
    });

    await expect.element(page.getByTestId('dependency-cycles')).toHaveTextContent('These items block each other');
  });

  it('gives a restricted item as a placeholder that can not be opened', async () => {
    setup();

    const restricted = page.getByTestId('dependency-node').filter({ hasText: 'SEC-9' });
    await expect.element(restricted).toHaveTextContent('Restricted item');
    expect(restricted.element().tagName).toBe('DIV');
    expect(page.getByTestId('dependency-node').filter({ hasText: 'APP-1' }).element().getAttribute('href')).toBe(
      '/projects/p1/items/APP-1',
    );
  });

  it('filters by assignee, label and type', async () => {
    setup();
    await expect.element(page.getByTestId('dependency-chart')).toBeVisible();

    await userEvent.selectOptions(page.getByTestId('dependency-assignee'), 'u1');
    expect(page.getByTestId('dependency-node').elements()).toHaveLength(1);

    await userEvent.selectOptions(page.getByTestId('dependency-assignee'), '');
    await userEvent.selectOptions(page.getByTestId('dependency-label'), 'api');
    expect(page.getByTestId('dependency-node').elements()).toHaveLength(1);

    await userEvent.selectOptions(page.getByTestId('dependency-label'), '');
    await userEvent.selectOptions(page.getByTestId('dependency-type'), 'Bug');
    expect(page.getByTestId('dependency-node').elements()).toHaveLength(1);
  });

  it('hides finished work', async () => {
    setup({ data: { ...graph, nodes: graph.nodes.map(n => (n.itemKey === 'APP-1' ? { ...n, done: true } : n)) } });
    await expect.element(page.getByTestId('dependency-chart')).toBeVisible();

    await userEvent.click(page.getByTestId('dependency-hide-done'));

    expect(page.getByTestId('dependency-node').elements()).toHaveLength(3);
  });

  it('asks for a release and keeps the scope in the address', async () => {
    const { xfetch } = setup();
    await expect.element(page.getByTestId('dependency-chart')).toBeVisible();

    await userEvent.selectOptions(page.getByTestId('dependency-scope'), 'release');

    await expect
      .poll(() => graphCalls(xfetch))
      .toContain('/api/projects/p1/dependency-graph?scope=release&releaseId=r1');
    expect(window.location.search).toBe('?scope=release&releaseId=r1');
  });

  it('draws the chains of one item from the address', async () => {
    window.history.replaceState(null, '', '/projects/p1/dependencies?scope=item&itemId=APP-2');
    const { xfetch } = setup();

    await expect.element(page.getByTestId('dependency-item-scope')).toHaveTextContent('Chains of APP-2');
    expect(graphCalls(xfetch)).toEqual(['/api/projects/p1/dependency-graph?scope=item&itemId=APP-2']);

    await userEvent.click(page.getByRole('button', { name: 'Show the whole project' }));

    await expect.poll(() => graphCalls(xfetch).at(-1)).toBe('/api/projects/p1/dependency-graph?scope=project');
  });

  it('says when nothing is chained', async () => {
    setup({ data: { ...graph, nodes: [], edges: [], criticalPath: [] } });

    await expect.element(page.getByTestId('dependency-none')).toBeVisible();
  });

  it('says so when the graph can not be had', async () => {
    const { notifications } = setup({ fail: true });

    await expect.poll(() => notifications.danger).toHaveBeenCalledWith('Failed to load the dependency graph.');
  });
});
