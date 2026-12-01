import { beforeEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import JiraSearchForm from './JiraSearchForm.svelte';
import { user } from '../../stores';
import type { SessionUser } from '../../types/user';

const json = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) });
const base = '/api/users/user-1/connections/c1';

const projects = [
  { key: 'ABC', name: 'Apples' },
  { key: 'ZED', name: 'Zebras' },
];

function show(connectionId = 'c1') {
  user.create({ id: 'user-1', rank: 'REGISTERED', subscribed: true } as SessionUser);
  const xfetch = vi.fn((url: string) => {
    if (url.startsWith(`${base.replace('c1', connectionId)}/projects?`)) {
      const query = decodeURIComponent(url.split('query=')[1]);
      return json(projects.filter(p => `${p.key} ${p.name}`.toLowerCase().includes(query.toLowerCase())));
    }
    if (url.endsWith('/projects/ABC/issue-types')) {
      return json([
        { id: '1', name: 'Bug' },
        { id: '2', name: 'Sub-task' },
      ]);
    }
    return json([]);
  });
  const onsearch = vi.fn();

  render(JiraSearchForm, {
    connectionId,
    onsearch,
    xfetch: xfetch as any,
    notifications: { danger: vi.fn() } as any,
  });

  return { xfetch, onsearch };
}

const jql = () => page.getByTestId('jira-jql');

describe('JiraSearchForm component', () => {
  beforeEach(() => localStorage.clear());

  it('has nothing to search for until something is chosen', async () => {
    const { onsearch } = show();

    await expect.element(jql()).toHaveTextContent('Choose a project, or enter words or issue keys, to search');
    await expect.element(page.getByTestId('jira-search-submit')).toBeDisabled();
    expect(onsearch).not.toHaveBeenCalled();
  });

  it('builds the query from the choices, and shows it', async () => {
    const { onsearch } = show();
    await expect.element(page.getByRole('option', { name: 'Apples (ABC)' })).toBeInTheDocument();

    await userEvent.selectOptions(page.getByLabelText('Project', { exact: true }), 'ABC');
    await userEvent.click(page.getByLabelText('Bug'));
    await userEvent.selectOptions(page.getByLabelText('Assignee'), 'me');
    await userEvent.selectOptions(page.getByLabelText('Order'), 'priority');
    await userEvent.fill(page.getByLabelText('Words to find, or issue keys and links'), 'login');

    const expected =
      'project = "ABC" AND issuetype in ("Bug") AND statusCategory != Done AND assignee = currentUser() ' +
      'AND text ~ "login" ORDER BY priority DESC, created DESC';
    await expect.element(jql()).toHaveTextContent(expected);
    // sub-tasks are among the types to choose from
    await expect.element(page.getByLabelText('Sub-task')).toBeInTheDocument();

    await userEvent.click(page.getByTestId('jira-search-submit'));
    expect(onsearch).toHaveBeenCalledWith(expected);
  });

  it('takes pasted issues as exactly those', async () => {
    const { onsearch } = show();

    await userEvent.fill(
      page.getByLabelText('Words to find, or issue keys and links'),
      'https://work.atlassian.net/browse/ABC-2, abc-1',
    );
    await userEvent.click(page.getByTestId('jira-search-submit'));

    expect(onsearch).toHaveBeenCalledWith('key in (ABC-2, ABC-1) ORDER BY key ASC');
  });

  it('searches the projects as the person types', async () => {
    const { xfetch } = show();
    await expect.element(page.getByRole('option', { name: 'Zebras (ZED)' })).toBeInTheDocument();

    await userEvent.fill(page.getByLabelText('Search projects'), 'zeb');

    await expect.element(page.getByRole('option', { name: 'Apples (ABC)' })).not.toBeInTheDocument();
    await expect.element(page.getByRole('option', { name: 'Zebras (ZED)' })).toBeInTheDocument();
    expect((xfetch.mock.calls as any[]).some(call => call[0].endsWith('query=zeb'))).toBe(true);
  });

  it('lets the query be written, and the choices be used again', async () => {
    const { onsearch } = show();
    await userEvent.fill(page.getByLabelText('Words to find, or issue keys and links'), 'login');

    await userEvent.click(page.getByTestId('jira-edit-jql'));
    const field = page.getByLabelText('Jira query (JQL)');
    await expect.element(field).toHaveValue('statusCategory != Done AND text ~ "login" ORDER BY created DESC');
    await userEvent.fill(field, 'assignee = currentUser() ORDER BY rank');
    await userEvent.click(page.getByTestId('jira-search-submit'));
    expect(onsearch).toHaveBeenCalledWith('assignee = currentUser() ORDER BY rank');

    await userEvent.click(page.getByTestId('jira-use-filters'));
    await expect.element(jql()).toHaveTextContent('statusCategory != Done AND text ~ "login"');
  });

  it('starts with the project last used with the connection', async () => {
    localStorage.setItem('thunderdome.jiraProject.c1', 'ZED');
    show();

    await expect.element(page.getByLabelText('Project', { exact: true })).toHaveValue('ZED');
    await expect.element(jql()).toHaveTextContent('project = "ZED"');
  });

  it('remembers the project chosen', async () => {
    show();
    await expect.element(page.getByRole('option', { name: 'Apples (ABC)' })).toBeInTheDocument();

    await userEvent.selectOptions(page.getByLabelText('Project', { exact: true }), 'ABC');

    expect(localStorage.getItem('thunderdome.jiraProject.c1')).toBe('ABC');
  });
});
