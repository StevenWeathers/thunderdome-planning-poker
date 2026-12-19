import { describe, expect, it, vi } from 'vitest';
import { applyCrossChange, loadCrossProjects, lookupChoices } from './crossBulk';

const entry = (id: string, key: string, name: string, isGlobal = true) => ({ id, key, name, isGlobal });
const options = (project: string) => ({
  types: [entry(`${project}-bug`, 'bug', 'Bug')],
  statuses: [
    entry(`${project}-done`, 'done', 'Done'),
    // only one project has this one
    ...(project === 'p1' ? [entry('p1-qa', 'qa', 'In QA', false)] : []),
  ],
  priorities: [entry(`${project}-high`, 'high', 'High')],
});
const item = (id: string, projectId: string) => ({
  id,
  projectId,
  projectName: projectId.toUpperCase(),
  itemKey: `${projectId}-${id}`,
});

const rejection = (status: number, error: string) =>
  Promise.reject([new Error(error), { status, json: () => Promise.resolve({ error }) }]);
const answer = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) });

/** `fail` gives the rejection of a bulk change, none when it works */
function setup(fail: (projectId: string, itemIds: string[]) => [number, string] | undefined = () => undefined) {
  const xfetch = vi.fn((path: string, opts?: any) => {
    const projectId = path.split('/')[3];
    if (path.endsWith('/item-options')) return answer(options(projectId));
    if (path.endsWith('/assignable-users')) return answer([{ id: 'u1', name: 'Ada' }]);
    const failure = fail(projectId, opts.body.itemIds);
    return failure ? rejection(...failure) : answer(null);
  });
  const sent = () => xfetch.mock.calls.filter(c => c[1]?.method === 'PUT').map(c => ({ path: c[0], body: c[1].body }));

  return { xfetch: xfetch as any, sent };
}

const two = [item('a', 'p1'), item('b', 'p2'), item('c', 'p1')];

describe('cross-project bulk change', () => {
  it('offers each name once across the projects', async () => {
    const { xfetch } = setup();
    const projects = await loadCrossProjects(xfetch, two as any);

    expect(lookupChoices(projects, 'statuses').map(s => s.name)).toEqual(['Done', 'In QA']);
  });

  it('matches names as the query does, whatever the spaces, hyphens and case', async () => {
    const xfetch: any = vi.fn((path: string) => {
      if (path.endsWith('/assignable-users')) return answer([]);
      if (!path.endsWith('/item-options')) return answer(null);
      const own = path.includes('p1');
      return answer({
        types: [],
        priorities: [],
        statuses: [entry(path, own ? 'in-progress' : 'custom', own ? 'in_progress' : 'In Progress', own)],
      });
    });
    const projects = await loadCrossProjects(xfetch, two as any);

    expect(lookupChoices(projects, 'statuses')).toHaveLength(1);
    const result = await applyCrossChange(xfetch, two as any, projects, { status: 'in_progress' });
    expect(result).toEqual({ changed: 3, failures: [] });
  });

  it('does not try each item when an assignee has no access to the project', async () => {
    const { xfetch, sent } = setup(projectId => (projectId === 'p1' ? [400, 'ITEM_ASSIGNEE_INVALID'] : undefined));
    const projects = await loadCrossProjects(xfetch, two as any);

    await applyCrossChange(xfetch, two as any, projects, { assigneeIds: ['u1'] });

    expect(sent()).toHaveLength(2);
  });

  it('changes each project on its own, resolving names there', async () => {
    const { xfetch, sent } = setup();
    const projects = await loadCrossProjects(xfetch, two as any);

    const result = await applyCrossChange(xfetch, two as any, projects, {
      status: 'done',
      priority: '',
      addLabels: ['x'],
    });

    expect(result).toEqual({ changed: 3, failures: [] });
    expect(sent()).toEqual([
      {
        path: '/api/projects/p1/item-bulk',
        body: { itemIds: ['a', 'c'], statusId: 'p1-done', priorityId: '', addLabels: ['x'] },
      },
      {
        path: '/api/projects/p2/item-bulk',
        body: { itemIds: ['b'], statusId: 'p2-done', priorityId: '', addLabels: ['x'] },
      },
    ]);
  });

  it('leaves out and reports a project without the status, changing the others', async () => {
    const { xfetch, sent } = setup();
    const projects = await loadCrossProjects(xfetch, two as any);

    const result = await applyCrossChange(xfetch, two as any, projects, { status: 'In QA' });

    expect(sent().map(s => s.path)).toEqual(['/api/projects/p1/item-bulk']);
    expect(result.changed).toBe(2);
    expect(result.failures).toEqual([
      { projectId: 'p2', projectName: 'P2', itemKeys: ['p2-b'], missing: 'status', code: '' },
    ]);
  });

  it('reports a project the person can only read once, without trying each item', async () => {
    const { xfetch, sent } = setup(projectId => (projectId === 'p1' ? [403, 'VIEWER_READ_ONLY'] : undefined));
    const projects = await loadCrossProjects(xfetch, two as any);

    const result = await applyCrossChange(xfetch, two as any, projects, { startDate: '' });

    expect(sent()).toHaveLength(2);
    expect(result.changed).toBe(1);
    expect(result.failures).toEqual([
      { projectId: 'p1', projectName: 'P1', itemKeys: ['p1-a', 'p1-c'], code: 'VIEWER_READ_ONLY' },
    ]);
  });

  it('tries items one by one when some cannot take the change, so the rest still do', async () => {
    const { xfetch, sent } = setup((_, ids) => (ids.includes('c') ? [409, 'ITEM_TRANSITION_NOT_ALLOWED'] : undefined));
    const projects = await loadCrossProjects(xfetch, two as any);

    const result = await applyCrossChange(xfetch, two as any, projects, { status: 'Done' });

    expect(sent().map(s => s.body.itemIds)).toEqual([['a', 'c'], ['a'], ['c'], ['b']]);
    expect(result.changed).toBe(2);
    expect(result.failures).toEqual([
      { projectId: 'p1', projectName: 'P1', itemKeys: ['p1-c'], code: 'ITEM_TRANSITION_NOT_ALLOWED' },
    ]);
  });

  it('sends no more than the server takes at once', async () => {
    const { xfetch, sent } = setup();
    const many = Array.from({ length: 501 }, (_, i) => item(String(i), 'p1'));
    const projects = await loadCrossProjects(xfetch, many as any);

    await applyCrossChange(xfetch, many as any, projects, { endDate: '2026-01-02' });

    expect(sent().map(s => s.body.itemIds.length)).toEqual([500, 1]);
  });
});
