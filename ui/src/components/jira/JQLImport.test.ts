import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import JQLImport from './JQLImport.svelte';
import { user } from '../../stores';

const json = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) });

const story = (key: string) => ({
  key,
  fields: { summary: `Summary ${key}`, issuetype: { name: 'Story' }, priority: { name: 'High' } },
});

async function search(pages: unknown[]) {
  user.update(u => ({ ...u, id: 'user-1', subscribed: true }));
  const remaining = [...pages];
  const xfetch = vi.fn((url: string) =>
    url.endsWith('/jira-instances')
      ? json([{ id: 'instance-1', host: 'https://jira.test/' }])
      : json(remaining.shift()),
  );
  const handleImport = vi.fn();

  render(JQLImport, { xfetch, handleImport, notifications: { danger: vi.fn() } as any });

  await userEvent.selectOptions(page.getByRole('combobox'), '0');
  await userEvent.fill(page.getByLabelText('Search', { exact: true }), 'project = X');
  await userEvent.click(page.getByRole('button', { name: 'Search', exact: true }));

  return { xfetch, handleImport };
}

const searchBody = (xfetch: ReturnType<typeof vi.fn>, call: number) => (xfetch.mock.calls[call] as any[])[1].body;

describe('JQLImport component', () => {
  it('loads further Jira Cloud pages with the token of the page before', async () => {
    const { xfetch, handleImport } = await search([
      { issues: [story('X-1')], total: 0, nextPageToken: 'page-2' },
      { issues: [story('X-2')], total: 0 },
    ]);

    await expect.element(page.getByText('[X-1] Summary X-1')).toBeInTheDocument();
    // what is typed after searching must not change the query being paged
    await userEvent.fill(page.getByLabelText('Search', { exact: true }), 'project = Y');
    await userEvent.click(page.getByTestId('jira-load-more'));

    await expect.element(page.getByText('[X-2] Summary X-2')).toBeInTheDocument();
    await expect.element(page.getByText('[X-1] Summary X-1')).toBeInTheDocument();
    expect(searchBody(xfetch, 2)).toEqual({
      jql: 'project = X',
      startAt: 1,
      maxResults: 100,
      nextPageToken: 'page-2',
    });
    expect(page.getByTestId('jira-load-more').query()).toBeNull();

    await userEvent.click(page.getByRole('button', { name: 'Import All' }));
    expect(handleImport).toHaveBeenCalledTimes(2);
  });

  it('loads further Jira Data Center pages until the total is reached', async () => {
    const { xfetch } = await search([
      { issues: [story('X-1')], total: 2 },
      { issues: [story('X-2')], total: 2 },
    ]);

    await userEvent.click(page.getByTestId('jira-load-more'));

    await expect.element(page.getByText('[X-2] Summary X-2')).toBeInTheDocument();
    expect(searchBody(xfetch, 2).startAt).toBe(1);
    expect(page.getByTestId('jira-load-more').query()).toBeNull();
  });

  it('does not report everything imported while there are more pages', async () => {
    await search([{ issues: [story('X-1')], total: 0, nextPageToken: 'page-2' }]);

    await userEvent.click(page.getByRole('button', { name: 'Import All' }));

    await expect.element(page.getByTestId('jira-load-more')).toBeInTheDocument();
    expect(page.getByText('All stories have been imported!').query()).toBeNull();
  });
});
