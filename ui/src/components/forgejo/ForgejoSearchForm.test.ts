import { beforeEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import ForgejoSearchForm from './ForgejoSearchForm.svelte';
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

  render(ForgejoSearchForm, {
    connectionId,
    onsearch,
    xfetch: xfetch as any,
    notifications: { danger: vi.fn() } as any,
  });

  return { xfetch, onsearch };
}

const submit = () => page.getByTestId('forgejo-search-submit');

describe('ForgejoSearchForm component', () => {
  beforeEach(() => localStorage.clear());

  it('has nothing to search for until a repository is chosen', async () => {
    const { onsearch } = show();

    await expect.element(page.getByTestId('forgejo-query')).toHaveTextContent('Choose a repository to search');
    await expect.element(submit()).toBeDisabled();
    expect(onsearch).not.toHaveBeenCalled();
  });

  it('searches a repository with the choices made', async () => {
    const { onsearch } = show();
    await expect.element(page.getByRole('option', { name: 'acme/widgets' })).toBeInTheDocument();

    await userEvent.selectOptions(page.getByLabelText('Repository', { exact: true }), 'acme/widgets');
    await userEvent.selectOptions(page.getByLabelText('Status'), 'closed');
    await userEvent.selectOptions(page.getByLabelText('Assignee'), 'me');
    await userEvent.fill(page.getByLabelText('Labels'), 'bug, ui');
    await userEvent.fill(page.getByLabelText('Milestone'), 'v1');
    await userEvent.fill(page.getByLabelText('Words to find'), 'login');
    await userEvent.click(submit());

    expect(onsearch).toHaveBeenCalledOnce();
    expect(Object.fromEntries(new URLSearchParams(onsearch.mock.calls[0][0]))).toEqual({
      repo: 'acme/widgets',
      state: 'closed',
      assignee: 'me',
      labels: 'bug,ui',
      milestone: 'v1',
      text: 'login',
    });
  });

  it('searches the repositories as the person types', async () => {
    const { xfetch } = show();
    await expect.element(page.getByRole('option', { name: 'acme/website' })).toBeInTheDocument();

    await userEvent.fill(page.getByLabelText('Search repositories'), 'widg');

    await expect.element(page.getByRole('option', { name: 'acme/website' })).not.toBeInTheDocument();
    expect((xfetch.mock.calls as any[]).some(call => call[0].endsWith('query=widg'))).toBe(true);
  });

  it('starts with the repository last used with the connection, and remembers the one chosen', async () => {
    localStorage.setItem('thunderdome.forgejoRepository.c1', 'acme/website');
    show();

    await expect.element(page.getByLabelText('Repository', { exact: true })).toHaveValue('acme/website');

    await userEvent.selectOptions(page.getByLabelText('Repository', { exact: true }), 'acme/widgets');
    expect(localStorage.getItem('thunderdome.forgejoRepository.c1')).toBe('acme/widgets');
  });
});
