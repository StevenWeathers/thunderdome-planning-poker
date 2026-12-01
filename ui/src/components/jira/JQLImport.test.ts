import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import JQLImport from './JQLImport.svelte';
import { user } from '../../stores';
import type { SessionUser } from '../../types/user';

const json = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) });
const failure = (error: string) => Promise.reject([new Error(), { json: () => Promise.resolve({ error }) }]);

const issue = (key: string) => ({ key, title: `Summary ${key}` });

const connections = [
  { id: 'c1', provider: 'jira_cloud', name: 'Work', status: 'ok' },
  { id: 'c2', provider: 'jira_data_center', name: 'Old', status: 'reconnect' },
  { id: 'c3', provider: 'another_tool', name: 'Elsewhere', status: 'ok' },
];

async function search(pages: (() => Promise<unknown>)[], handleImport = vi.fn(() => Promise.resolve())) {
  user.create({ id: 'user-1', rank: 'REGISTERED', subscribed: true } as SessionUser);
  const remaining = [...pages];
  const xfetch = vi.fn((url: string) =>
    url === '/api/users/user-1/connections' ? json(connections) : remaining.shift()!(),
  );

  render(JQLImport, { xfetch: xfetch as any, handleImport, notifications: { danger: vi.fn() } as any });

  await userEvent.selectOptions(page.getByRole('combobox'), 'c1');
  await userEvent.fill(page.getByLabelText('Search', { exact: true }), 'project = X');
  await userEvent.click(page.getByRole('button', { name: 'Search', exact: true }));

  return { xfetch, handleImport };
}

const sent = (xfetch: ReturnType<typeof vi.fn>, call: number) => xfetch.mock.calls[call] as any[];

describe('JQLImport component', () => {
  it('offers only Jira connections, and not those that need reconnecting', async () => {
    await search([() => json({ issues: [], nextCursor: '' })]);

    await expect.element(page.getByText('No stories found for this search.')).toBeInTheDocument();
    await expect.element(page.getByRole('option', { name: 'Old (Reconnect needed)' })).toBeDisabled();
    expect(page.getByRole('option', { name: 'Elsewhere' }).query()).toBeNull();
  });

  it('loads further pages with the cursor and query of the page before', async () => {
    const { xfetch, handleImport } = await search([
      () => json({ issues: [issue('X-1')], nextCursor: 'page-2' }),
      () => json({ issues: [issue('X-2')], nextCursor: '' }),
    ]);

    await expect.element(page.getByText('[X-1] Summary X-1')).toBeInTheDocument();
    // what is typed after searching must not change the query being paged
    await userEvent.fill(page.getByLabelText('Search', { exact: true }), 'project = Y');
    await userEvent.click(page.getByTestId('jira-load-more'));

    await expect.element(page.getByText('[X-2] Summary X-2')).toBeInTheDocument();
    expect(sent(xfetch, 2)).toEqual([
      '/api/users/user-1/connections/c1/search',
      { body: { query: 'project = X', cursor: 'page-2' } },
    ]);
    expect(page.getByTestId('jira-load-more').query()).toBeNull();

    await userEvent.click(page.getByTestId('jira-import-all'));
    expect(handleImport).toHaveBeenCalledWith('c1', [issue('X-1'), issue('X-2')]);
    await expect.element(page.getByText('All stories have been imported!')).toBeInTheDocument();
  });

  it('keeps an issue listed when importing it fails', async () => {
    await search(
      [() => json({ issues: [issue('X-1')], nextCursor: '' })],
      vi.fn(() => failure('CONNECTION_FAILED') as Promise<void>),
    );

    await userEvent.click(page.getByTestId('jira-import'));

    await expect.element(page.getByRole('alert')).toHaveTextContent('Could not connect');
    await expect.element(page.getByText('[X-1] Summary X-1')).toBeInTheDocument();
  });

  it("shows Jira's explanation of a rejected search", async () => {
    await search([() => failure('ISSUE_QUERY_REJECTED: The field projct does not exist.')]);

    await expect.element(page.getByRole('alert')).toHaveTextContent('Jira: The field projct does not exist.');
  });
});
