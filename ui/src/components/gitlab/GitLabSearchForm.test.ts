import { beforeEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import GitLabSearchForm from './GitLabSearchForm.svelte';
import { user } from '../../stores';
import type { SessionUser } from '../../types/user';

const json = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) });

const projects = [
  { key: 'acme/team/widgets', name: 'acme/team/widgets' },
  { key: 'acme/website', name: 'acme/website' },
];

function show(connectionId = 'c1') {
  user.create({ id: 'user-1', rank: 'REGISTERED', subscribed: true } as SessionUser);
  const xfetch = vi.fn((url: string) => {
    if (url.startsWith(`/api/users/user-1/connections/${connectionId}/projects?`)) {
      const query = decodeURIComponent(url.split('query=')[1]);
      return json(projects.filter(p => p.name.includes(query.toLowerCase())));
    }
    return json([]);
  });
  const onsearch = vi.fn();

  render(GitLabSearchForm, {
    connectionId,
    onsearch,
    xfetch: xfetch as any,
    notifications: { danger: vi.fn() } as any,
  });

  return { xfetch, onsearch };
}

const submit = () => page.getByTestId('gitlab-search-submit');

describe('GitLabSearchForm component', () => {
  beforeEach(() => localStorage.clear());

  it('has nothing to search for until a project is chosen', async () => {
    const { onsearch } = show();

    await expect.element(page.getByTestId('gitlab-query')).toHaveTextContent('Choose a project or enter a group');
    await expect.element(submit()).toBeDisabled();
    expect(onsearch).not.toHaveBeenCalled();
  });

  it('searches a project with the choices made', async () => {
    const { onsearch } = show();
    await expect.element(page.getByRole('option', { name: 'acme/team/widgets' })).toBeInTheDocument();

    await userEvent.selectOptions(page.getByLabelText('Project', { exact: true }), 'acme/team/widgets');
    await userEvent.selectOptions(page.getByLabelText('Status'), 'closed');
    await userEvent.selectOptions(page.getByLabelText('Assignee'), 'none');
    await userEvent.fill(page.getByLabelText('Labels'), 'bug, ui');
    await userEvent.fill(page.getByLabelText('Milestone'), 'v1');
    await userEvent.fill(page.getByLabelText('Words to find'), 'login');
    await userEvent.click(submit());

    expect(onsearch).toHaveBeenCalledOnce();
    const parts = new URLSearchParams(onsearch.mock.calls[0][0]);
    expect(Object.fromEntries(parts)).toEqual({
      project: 'acme/team/widgets',
      state: 'closed',
      assignee: 'none',
      labels: 'bug,ui',
      milestone: 'v1',
      text: 'login',
      sort: 'created_at',
    });
  });

  it('searches a group by its path', async () => {
    const { onsearch } = show();

    await userEvent.selectOptions(page.getByLabelText('Search in'), 'group');
    await userEvent.fill(page.getByLabelText('Group path'), 'acme/team');
    await userEvent.click(submit());

    const parts = new URLSearchParams(onsearch.mock.calls[0][0]);
    expect(parts.get('group')).toBe('acme/team');
    expect(parts.has('project')).toBe(false);
  });

  it('searches the projects as the person types', async () => {
    const { xfetch } = show();
    await expect.element(page.getByRole('option', { name: 'acme/website' })).toBeInTheDocument();

    await userEvent.fill(page.getByLabelText('Search projects'), 'widg');

    await expect.element(page.getByRole('option', { name: 'acme/website' })).not.toBeInTheDocument();
    await expect.element(page.getByRole('option', { name: 'acme/team/widgets' })).toBeInTheDocument();
    expect((xfetch.mock.calls as any[]).some(call => call[0].endsWith('query=widg'))).toBe(true);
  });

  it('starts with the project last used with the connection, and remembers the one chosen', async () => {
    localStorage.setItem('thunderdome.gitlabProject.c1', 'acme/website');
    show();

    await expect.element(page.getByLabelText('Project', { exact: true })).toHaveValue('acme/website');

    await userEvent.selectOptions(page.getByLabelText('Project', { exact: true }), 'acme/team/widgets');
    expect(localStorage.getItem('thunderdome.gitlabProject.c1')).toBe('acme/team/widgets');
  });
});
