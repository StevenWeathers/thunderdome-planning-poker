import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';

import CreateProject from './CreateProject.svelte';
import { user } from '../../stores';
import type { SessionUser } from '../../types/user';

const notifications = () => ({
  show: vi.fn(),
  success: vi.fn(),
  danger: vi.fn(),
  warning: vi.fn(),
  info: vi.fn(),
  removeToast: vi.fn(),
});

const answer = (data: unknown) => Promise.resolve(new Response(JSON.stringify({ data })));
const refuse = (error: string) =>
  Promise.reject([new Error(), new Response(JSON.stringify({ error }), { status: 403 })]);

const connections = [{ id: 'c1', provider: 'jira_cloud', name: 'Work', status: 'ok' }];
const base = '/api/users/user-1/connections';

type Call = { url: string; method: string; body?: unknown };

function setup(
  props: Record<string, unknown> = {},
  answers: Record<string, () => Promise<unknown>> = {},
  jiraProjects = [{ key: 'ABC', name: 'Apples' }],
) {
  user.create({ id: 'user-1', rank: 'REGISTERED' } as SessionUser);
  const calls: Call[] = [];
  const xfetch = vi.fn((url: string, init?: { method?: string; body?: unknown }) => {
    const method = init?.method ?? (init?.body ? 'POST' : 'GET');
    calls.push({ url, method, body: init?.body });
    const key = `${method} ${url}`;
    if (answers[key]) return answers[key]();
    if (url === base) return answer(connections);
    if (url.startsWith(`${base}/c1/projects?`)) return answer(jiraProjects);
    if (key === 'POST /api/teams/t1/projects') return answer({ id: 'new1' });
    if (key === 'POST /api/projects/new1/imports') return answer({ id: 'i1', state: 'scanning' });
    return answer(null);
  });
  const handleCreate = vi.fn();
  const router = { route: vi.fn() };
  const toasts = notifications();
  render(CreateProject, {
    xfetch: xfetch as any,
    notifications: toasts as any,
    apiPrefix: '/api/teams/t1',
    teamId: 't1',
    handleCreate,
    router,
    ...props,
  });

  return { calls, handleCreate, router, toasts };
}

/** chooses the connection and the Jira project of the offer */
async function chooseJira() {
  await page.getByLabelText('Import the issues of a Jira project into it').click();
  await expect.element(page.getByRole('option', { name: 'Work' })).toBeInTheDocument();
  await userEvent.selectOptions(page.getByLabelText('Jira connection', { exact: true }), 'c1');
  await expect.element(page.getByRole('option', { name: 'Apples (ABC)' })).toBeInTheDocument();
  await userEvent.selectOptions(page.getByLabelText('Jira project', { exact: true }), 'ABC');
}

describe('CreateProject filled from Jira', () => {
  it('offers nothing where nothing was said', async () => {
    setup();

    await expect.element(page.getByLabelText('Project Key')).toBeInTheDocument();
    expect(page.getByTestId('project-import-option').query()).toBeNull();
    expect(page.getByTestId('project-import-subscribe').query()).toBeNull();
  });

  it('says a subscription is needed, instead of offering it, when the owner has none', async () => {
    setup({ jiraImport: 'subscribe' });

    await expect.element(page.getByTestId('project-import-subscribe')).toHaveTextContent('Subscribe now');
    expect(page.getByTestId('project-import-option').query()).toBeNull();
  });

  it('offers it as a choice, and shows the Jira projects only once it is chosen', async () => {
    setup({ jiraImport: 'available' });

    await expect.element(page.getByTestId('project-import-option')).toBeInTheDocument();
    expect(page.getByLabelText('Jira connection', { exact: true }).query()).toBeNull();
    await page.getByLabelText('Import the issues of a Jira project into it').click();
    await expect.element(page.getByLabelText('Jira connection', { exact: true })).toBeInTheDocument();
  });

  it('fills in the key and name from the Jira project, until they are written over', async () => {
    setup({ jiraImport: 'available' });

    await chooseJira();

    await expect.element(page.getByLabelText('Project Key')).toHaveValue('ABC');
    await expect.element(page.getByLabelText('Name')).toHaveValue('Apples');

    // what was typed isn't taken back by choosing another
    await userEvent.fill(page.getByLabelText('Project Key'), 'MINE');
    await userEvent.selectOptions(page.getByLabelText('Jira project', { exact: true }), '');
    await userEvent.selectOptions(page.getByLabelText('Jira project', { exact: true }), 'ABC');
    await expect.element(page.getByLabelText('Project Key')).toHaveValue('MINE');
  });

  it('leaves the key alone when the Jira key is not one a project can have', async () => {
    setup({ jiraImport: 'available' }, {}, [{ key: 'A_VERY_LONG_KEY', name: 'Long' }]);
    await page.getByLabelText('Import the issues of a Jira project into it').click();
    await expect.element(page.getByRole('option', { name: 'Work' })).toBeInTheDocument();
    await userEvent.selectOptions(page.getByLabelText('Jira connection', { exact: true }), 'c1');
    await expect.element(page.getByRole('option', { name: 'Long (A_VERY_LONG_KEY)' })).toBeInTheDocument();

    await userEvent.selectOptions(page.getByLabelText('Jira project', { exact: true }), 'A_VERY_LONG_KEY');

    await expect.element(page.getByLabelText('Name')).toHaveValue('Long');
    await expect.element(page.getByLabelText('Project Key')).toHaveValue('');
  });

  it('can not be created until the Jira project is chosen', async () => {
    setup({ jiraImport: 'available', projectKey: 'ABC', projectName: 'Apples' });
    await page.getByLabelText('Import the issues of a Jira project into it').click();

    await expect.element(page.getByRole('button', { name: 'Create and read the issues' })).toBeDisabled();
  });

  it('makes the project, has the issues read, and goes to the import', async () => {
    const { calls, handleCreate, router } = setup({ jiraImport: 'available' });
    await chooseJira();

    await page.getByRole('button', { name: 'Create and read the issues' }).click();

    await vi.waitFor(() => expect(router.route).toHaveBeenCalledWith('/projects/new1/import'));
    expect(calls.filter(c => c.method !== 'GET').map(c => `${c.method} ${c.url}`)).toEqual([
      'POST /api/teams/t1/projects',
      'POST /api/projects/new1/imports',
    ]);
    expect(calls.find(c => c.url === '/api/projects/new1/imports')?.body).toEqual({
      connectionId: 'c1',
      containerKey: 'ABC',
    });
    expect(handleCreate).toHaveBeenCalledWith({ id: 'new1' });
  });

  it('takes the new project away again, and says why, when the import can not start', async () => {
    const { calls, handleCreate, router, toasts } = setup(
      { jiraImport: 'available' },
      { 'POST /api/projects/new1/imports': () => refuse('ORGANIZATION_OR_TEAM_SUBSCRIPTION_REQUIRED') },
    );
    await chooseJira();

    await page.getByRole('button', { name: 'Create and read the issues' }).click();

    await vi.waitFor(() =>
      expect(toasts.danger).toHaveBeenCalledWith(expect.stringContaining('owns the project to be subscribed')),
    );
    expect(calls.some(c => c.method === 'DELETE' && c.url === '/api/teams/t1/projects/new1')).toBe(true);
    expect(handleCreate).not.toHaveBeenCalled();
    expect(router.route).not.toHaveBeenCalled();
  });

  it('makes a project without the import when it is not asked for', async () => {
    const { calls, router } = setup({ jiraImport: 'available', projectKey: 'ABC', projectName: 'Apples' });

    await page.getByRole('button', { name: 'Create Project' }).click();

    await vi.waitFor(() => expect(calls.some(c => c.url === '/api/teams/t1/projects')).toBe(true));
    expect(calls.some(c => c.url.includes('/imports'))).toBe(false);
    expect(router.route).not.toHaveBeenCalled();
  });
});
