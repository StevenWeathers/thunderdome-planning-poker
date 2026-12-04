import { beforeEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import LinearSearchForm from './LinearSearchForm.svelte';
import { user } from '../../stores';
import type { SessionUser } from '../../types/user';

const json = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) });

const teams = [
  { key: 'ENG', name: 'Engineering' },
  { key: 'DES', name: 'Design' },
];

function show(connectionId = 'c1') {
  user.create({ id: 'user-1', rank: 'REGISTERED', subscribed: true } as SessionUser);
  const xfetch = vi.fn((url: string) => {
    if (url.startsWith(`/api/users/user-1/connections/${connectionId}/projects?`)) {
      const query = decodeURIComponent(url.split('query=')[1]).toLowerCase();
      return json(teams.filter(t => t.name.toLowerCase().includes(query)));
    }
    return json([]);
  });
  const onsearch = vi.fn();

  render(LinearSearchForm, {
    connectionId,
    onsearch,
    xfetch: xfetch as any,
    notifications: { danger: vi.fn() } as any,
  });

  return { xfetch, onsearch };
}

const submit = () => page.getByTestId('linear-search-submit');

describe('LinearSearchForm component', () => {
  beforeEach(() => localStorage.clear());

  it('has nothing to search for until a team is chosen', async () => {
    const { onsearch } = show();

    await expect.element(page.getByTestId('linear-query')).toHaveTextContent('Choose a team to search');
    await expect.element(submit()).toBeDisabled();
    expect(onsearch).not.toHaveBeenCalled();
  });

  it('searches a team with the choices made', async () => {
    const { onsearch } = show();
    await expect.element(page.getByRole('option', { name: 'Engineering (ENG)' })).toBeInTheDocument();

    await userEvent.selectOptions(page.getByLabelText('Team', { exact: true }), 'ENG');
    await userEvent.selectOptions(page.getByLabelText('Status'), 'closed');
    await userEvent.selectOptions(page.getByLabelText('Assignee'), 'none');
    await userEvent.selectOptions(page.getByLabelText('Order'), 'updatedAt');
    await userEvent.fill(page.getByLabelText('Labels'), 'bug, ui');
    await userEvent.fill(page.getByLabelText('Project', { exact: true }), 'Web');
    await userEvent.fill(page.getByLabelText('Words to find'), 'login');
    await userEvent.click(submit());

    expect(onsearch).toHaveBeenCalledOnce();
    expect(Object.fromEntries(new URLSearchParams(onsearch.mock.calls[0][0]))).toEqual({
      team: 'ENG',
      state: 'closed',
      assignee: 'none',
      labels: 'bug,ui',
      project: 'Web',
      text: 'login',
      sort: 'updatedAt',
    });
  });

  it('searches the teams as the person types', async () => {
    const { xfetch } = show();
    await expect.element(page.getByRole('option', { name: 'Design (DES)' })).toBeInTheDocument();

    await userEvent.fill(page.getByLabelText('Search teams'), 'eng');

    await expect.element(page.getByRole('option', { name: 'Design (DES)' })).not.toBeInTheDocument();
    expect((xfetch.mock.calls as any[]).some(call => call[0].endsWith('query=eng'))).toBe(true);
  });

  it('starts with the team last used with the connection, and remembers the one chosen', async () => {
    localStorage.setItem('thunderdome.linearTeam.c1', 'DES');
    show();

    await expect.element(page.getByLabelText('Team', { exact: true })).toHaveValue('DES');

    await userEvent.selectOptions(page.getByLabelText('Team', { exact: true }), 'ENG');
    expect(localStorage.getItem('thunderdome.linearTeam.c1')).toBe('ENG');
  });
});
