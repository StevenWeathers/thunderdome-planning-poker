import { beforeEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import GitHubSearchForm from './GitHubSearchForm.svelte';
import { user } from '../../stores';
import type { SessionUser } from '../../types/user';

const json = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) });

const repositories = [
  { key: 'acme/widgets', name: 'acme/widgets' },
  { key: 'acme/website', name: 'acme/website' },
];

function show(connectionId = 'c1') {
  user.create({ id: 'user-1', rank: 'REGISTERED', subscribed: true } as SessionUser);
  const xfetch = vi.fn((url: string) => {
    if (url.startsWith(`/api/users/user-1/connections/${connectionId}/projects?`)) {
      const query = decodeURIComponent(url.split('query=')[1]);
      return json(repositories.filter(r => r.name.includes(query.toLowerCase())));
    }
    return json([]);
  });
  const onsearch = vi.fn();

  render(GitHubSearchForm, {
    connectionId,
    onsearch,
    xfetch: xfetch as any,
    notifications: { danger: vi.fn() } as any,
  });

  return { xfetch, onsearch };
}

const query = () => page.getByTestId('github-query');

describe('GitHubSearchForm component', () => {
  beforeEach(() => localStorage.clear());

  it('has nothing to search for until a repository or words are chosen', async () => {
    const { onsearch } = show();

    await expect.element(query()).toHaveTextContent('Choose a repository, or enter words, to search');
    await expect.element(page.getByTestId('github-search-submit')).toBeDisabled();
    expect(onsearch).not.toHaveBeenCalled();
  });

  it('builds the search from the choices, and shows it', async () => {
    const { onsearch } = show();
    await expect.element(page.getByRole('option', { name: 'acme/widgets' })).toBeInTheDocument();

    await userEvent.selectOptions(page.getByLabelText('Repository', { exact: true }), 'acme/widgets');
    await userEvent.selectOptions(page.getByLabelText('Status'), 'closed');
    await userEvent.selectOptions(page.getByLabelText('Assignee'), 'me');
    await userEvent.fill(page.getByLabelText('Labels'), 'bug, help wanted');
    await userEvent.fill(page.getByLabelText('Words to find'), 'login');

    const expected =
      'repo:acme/widgets is:issue is:closed assignee:@me label:"bug" label:"help wanted" login sort:created-desc';
    await expect.element(query()).toHaveTextContent(expected);

    await userEvent.click(page.getByTestId('github-search-submit'));
    expect(onsearch).toHaveBeenCalledWith(expected);
  });

  it('searches the repositories as the person types', async () => {
    const { xfetch } = show();
    await expect.element(page.getByRole('option', { name: 'acme/website' })).toBeInTheDocument();

    await userEvent.fill(page.getByLabelText('Search repositories'), 'widg');

    await expect.element(page.getByRole('option', { name: 'acme/website' })).not.toBeInTheDocument();
    await expect.element(page.getByRole('option', { name: 'acme/widgets' })).toBeInTheDocument();
    expect((xfetch.mock.calls as any[]).some(call => call[0].endsWith('query=widg'))).toBe(true);
  });

  it('lets the search be written, and the choices be used again', async () => {
    const { onsearch } = show();
    await userEvent.fill(page.getByLabelText('Words to find'), 'login');

    await userEvent.click(page.getByTestId('github-edit-query'));
    const field = page.getByLabelText('GitHub search');
    await expect.element(field).toHaveValue('is:issue is:open login sort:created-desc');
    await userEvent.fill(field, 'repo:acme/widgets author:octocat');
    await userEvent.click(page.getByTestId('github-search-submit'));
    expect(onsearch).toHaveBeenCalledWith('repo:acme/widgets author:octocat');

    await userEvent.click(page.getByTestId('github-use-filters'));
    await expect.element(query()).toHaveTextContent('is:issue is:open login');
  });

  it('starts with the repository last used with the connection, and remembers the one chosen', async () => {
    localStorage.setItem('thunderdome.githubRepository.c1', 'acme/website');
    show();

    await expect.element(page.getByLabelText('Repository', { exact: true })).toHaveValue('acme/website');
    await expect.element(query()).toHaveTextContent('repo:acme/website');

    await userEvent.selectOptions(page.getByLabelText('Repository', { exact: true }), 'acme/widgets');
    expect(localStorage.getItem('thunderdome.githubRepository.c1')).toBe('acme/widgets');
  });
});
