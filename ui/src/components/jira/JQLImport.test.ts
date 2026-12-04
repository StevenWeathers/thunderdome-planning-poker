import { beforeEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import JQLImport from './JQLImport.svelte';
import { user } from '../../stores';
import { AppConfig } from '../../config';
import type { SessionUser } from '../../types/user';

const json = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) });
const failure = (error: string) => Promise.reject([new Error(), { json: () => Promise.resolve({ error }) }]);

const issue = (key: string) => ({ key, title: `Summary ${key}` });

const connections = [
  { id: 'c1', provider: 'jira_cloud', name: 'Work', status: 'ok' },
  { id: 'c2', provider: 'jira_data_center', name: 'Old', status: 'reconnect' },
  { id: 'c3', provider: 'another_tool', name: 'Elsewhere', status: 'ok' },
];

const base = '/api/users/user-1/connections';

/** answers for what the dialog asks Jira, searches in the order given */
function jira(searches: (() => Promise<unknown>)[]) {
  const remaining = [...searches];

  const seen: string[] = [];

  return vi.fn((url: string) => {
    seen.push(url);
    if (url === base) return json(connections);
    if (url.startsWith(`${base}/c1/projects?`)) return json([{ key: 'X', name: 'Example' }]);
    if (url === `${base}/c1/projects/X/issue-types`) return json([{ id: '1', name: 'Bug' }]);
    const next = remaining.shift();
    if (!next) throw new Error(`unexpected request ${url} after ${JSON.stringify(seen)}`);
    return next();
  });
}

async function search(searches: (() => Promise<unknown>)[], handleImport = vi.fn(() => Promise.resolve())) {
  user.create({ id: 'user-1', rank: 'REGISTERED', subscribed: true } as SessionUser);
  const xfetch = jira(searches);

  render(JQLImport, { xfetch: xfetch as any, handleImport, notifications: { danger: vi.fn() } as any });

  await userEvent.selectOptions(page.getByLabelText('Select a Jira connection'), 'c1');
  await expect.element(page.getByRole('option', { name: 'Example (X)' })).toBeInTheDocument();
  await userEvent.selectOptions(page.getByLabelText('Project', { exact: true }), 'X');
  await userEvent.click(page.getByTestId('jira-search-submit'));

  return { xfetch, handleImport };
}

const searches = (xfetch: ReturnType<typeof vi.fn>) =>
  (xfetch.mock.calls as any[]).filter(call => call[0].endsWith('/search')).map(call => call[1].body);

describe('JQLImport component', () => {
  // the project last used is remembered in the browser, which the tests share
  beforeEach(() => localStorage.clear());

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
    // what is chosen after searching must not change the query being paged
    await userEvent.selectOptions(page.getByLabelText('Status'), 'done');
    await userEvent.click(page.getByTestId('jira-load-more'));

    await expect.element(page.getByText('[X-2] Summary X-2')).toBeInTheDocument();
    expect(searches(xfetch)).toEqual([
      { query: 'project = "X" AND statusCategory != Done ORDER BY created DESC', cursor: '' },
      { query: 'project = "X" AND statusCategory != Done ORDER BY created DESC', cursor: 'page-2' },
    ]);
    expect(page.getByTestId('jira-load-more').query()).toBeNull();

    await userEvent.click(page.getByTestId('jira-import-all'));
    expect(handleImport).toHaveBeenCalledWith('c1', [issue('X-1'), issue('X-2')], false);
    await expect.element(page.getByText('All stories have been imported!')).toBeInTheDocument();
  });

  it('shows the kind and priority of each issue', async () => {
    await search([() => json({ issues: [{ ...issue('X-1'), type: 'Bug', priority: 'High' }], nextCursor: '' })]);

    await expect.element(page.getByTestId('jira-issue')).toHaveTextContent('Bug · High');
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

  it('copies the images only when asked to, and only where the server allows it', async () => {
    (AppConfig as any).FeatureStoryImageImport = true;
    try {
      const { handleImport } = await search([() => json({ issues: [issue('X-1')], nextCursor: '' })]);

      const checkbox = page.getByLabelText('Include images');
      await expect.element(checkbox).not.toBeChecked();
      await userEvent.click(checkbox);
      await userEvent.click(page.getByTestId('jira-import'));

      await vi.waitFor(() => expect(handleImport).toHaveBeenCalledWith('c1', [issue('X-1')], true));
    } finally {
      (AppConfig as any).FeatureStoryImageImport = false;
    }
  });

  it('offers no images where the server has turned them off', async () => {
    (AppConfig as any).FeatureStoryImageImport = false;
    await search([() => json({ issues: [], nextCursor: '' })]);

    expect(page.getByLabelText('Include images').query()).toBeNull();
  });

  it("shows the tool's explanation of a rejected search", async () => {
    await search([() => failure('ISSUE_QUERY_REJECTED: The field projct does not exist.')]);

    await expect
      .element(page.getByRole('alert'))
      .toHaveTextContent('The search was rejected: The field projct does not exist.');
  });
});

describe('JQLImport component for GitHub', () => {
  beforeEach(() => localStorage.clear());

  const github = [
    { id: 'c1', provider: 'jira_cloud', name: 'Work', status: 'ok' },
    { id: 'c4', provider: 'github', name: 'Code', status: 'ok' },
    { id: 'c5', provider: 'github', name: 'Old code', status: 'reconnect' },
  ];

  function show(list: unknown[] = github, found: unknown = { issues: [], nextCursor: '' }) {
    user.create({ id: 'user-1', rank: 'REGISTERED', subscribed: true } as SessionUser);
    const handleImport = vi.fn(() => Promise.resolve());
    const xfetch = vi.fn((url: string) => {
      if (url === base) return json(list);
      if (url.startsWith(`${base}/c4/projects?`)) return json([{ key: 'acme/widgets', name: 'acme/widgets' }]);
      if (url === `${base}/c4/search`) return json(found);
      throw new Error(`unexpected request ${url}`);
    });
    render(JQLImport, {
      provider: 'github',
      xfetch: xfetch as any,
      handleImport,
      notifications: { danger: vi.fn() } as any,
    });

    return { xfetch, handleImport };
  }

  it('offers only GitHub connections, and not those that need reconnecting', async () => {
    show();

    await expect.element(page.getByRole('option', { name: 'Code', exact: true })).toBeInTheDocument();
    await expect.element(page.getByRole('option', { name: 'Old code (Reconnect needed)' })).toBeDisabled();
    expect(page.getByRole('option', { name: 'Work' }).query()).toBeNull();
  });

  it('says so when there is no GitHub connection', async () => {
    show([github[0]]);

    await expect.element(page.getByText('Add a GitHub connection to import stories.')).toBeInTheDocument();
  });

  it('searches the repository chosen, and imports what is found', async () => {
    const issueFound = { key: 'acme/widgets#7', title: 'Crash on save', type: 'Bug', priority: 'High' };
    const { xfetch, handleImport } = show(github, { issues: [issueFound], nextCursor: '' });
    await userEvent.selectOptions(page.getByLabelText('Select a GitHub connection'), 'c4');
    await expect.element(page.getByRole('option', { name: 'acme/widgets' })).toBeInTheDocument();
    await userEvent.selectOptions(page.getByLabelText('Repository', { exact: true }), 'acme/widgets');

    await userEvent.click(page.getByTestId('github-search-submit'));

    await expect.element(page.getByTestId('github-issue')).toHaveTextContent('[acme/widgets#7] Crash on save');
    await expect.element(page.getByTestId('github-issue')).toHaveTextContent('Bug · High');
    expect(xfetch).toHaveBeenCalledWith(`${base}/c4/search`, {
      body: { query: 'repo:acme/widgets is:issue is:open sort:created-desc', cursor: '' },
    });

    await userEvent.click(page.getByTestId('github-import'));
    expect(handleImport).toHaveBeenCalledWith('c4', [issueFound], false);
  });
});

describe('JQLImport component for GitLab', () => {
  beforeEach(() => localStorage.clear());

  const connections = [
    { id: 'c1', provider: 'jira_cloud', name: 'Work', status: 'ok' },
    { id: 'c4', provider: 'github', name: 'Code', status: 'ok' },
    { id: 'c6', provider: 'gitlab', name: 'Lab', status: 'ok' },
    { id: 'c7', provider: 'gitlab', name: 'Old lab', status: 'reconnect' },
  ];

  function show() {
    user.create({ id: 'user-1', rank: 'REGISTERED', subscribed: true } as SessionUser);
    const xfetch = vi.fn((url: string) => {
      if (url === base) return json(connections);
      if (url.startsWith(`${base}/c6/projects?`))
        return json([{ key: 'acme/team/widgets', name: 'acme/team/widgets' }]);
      if (url === `${base}/c6/search`) {
        return json({
          issues: [{ key: 'acme/team/widgets#7', title: 'Crash', type: 'Issue', priority: 'High' }],
          nextCursor: '',
        });
      }
      throw new Error(`unexpected request ${url}`);
    });
    render(JQLImport, {
      provider: 'gitlab',
      xfetch: xfetch as any,
      handleImport: vi.fn(() => Promise.resolve()),
      notifications: { danger: vi.fn() } as any,
    });

    return { xfetch };
  }

  it('offers only GitLab connections, and not those that need reconnecting', async () => {
    show();

    await expect.element(page.getByRole('option', { name: 'Lab', exact: true })).toBeInTheDocument();
    await expect.element(page.getByRole('option', { name: 'Old lab (Reconnect needed)' })).toBeDisabled();
    expect(page.getByRole('option', { name: 'Work' }).query()).toBeNull();
    expect(page.getByRole('option', { name: 'Code' }).query()).toBeNull();
  });

  it('searches with the query the guided form writes', async () => {
    const { xfetch } = show();
    await expect.element(page.getByRole('option', { name: 'Lab', exact: true })).toBeInTheDocument();

    await userEvent.selectOptions(page.getByLabelText('Select a GitLab connection'), 'c6');
    await expect.element(page.getByRole('option', { name: 'acme/team/widgets' })).toBeInTheDocument();
    await userEvent.selectOptions(page.getByLabelText('Project', { exact: true }), 'acme/team/widgets');
    await userEvent.click(page.getByTestId('gitlab-search-submit'));

    await expect.element(page.getByTestId('gitlab-issue')).toHaveTextContent('[acme/team/widgets#7] Crash');
    const search = (xfetch.mock.calls as any[]).find(call => call[0] === `${base}/c6/search`);
    expect(new URLSearchParams(search[1].body.query).get('project')).toBe('acme/team/widgets');
  });
});
