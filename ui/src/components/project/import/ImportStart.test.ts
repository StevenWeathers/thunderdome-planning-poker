import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import ImportStart from './ImportStart.svelte';
import { AppConfig } from '../../../config';
import { user } from '../../../stores';
import type { SessionUser } from '../../../types/user';

const json = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) });
const failure = (error: string) => Promise.reject([new Error(), { json: () => Promise.resolve({ error }) }]);

const base = '/api/users/user-1/connections';

const connections = [
  { id: 'c1', provider: 'jira_cloud', name: 'Work', status: 'ok' },
  { id: 'c2', provider: 'jira_data_center', name: 'Old', status: 'reconnect' },
  { id: 'c3', provider: 'another_tool', name: 'Elsewhere', status: 'ok' },
  { id: 'c4', provider: 'github', name: 'Code', status: 'ok' },
  { id: 'c5', provider: 'github', name: 'Old code', status: 'reconnect' },
];

function setup(answers: Record<string, () => Promise<unknown>> = {}, list: unknown[] = connections) {
  user.create({ id: 'user-1', rank: 'REGISTERED' } as SessionUser);
  const xfetch = vi.fn((url: string, init?: { method?: string; body?: unknown }) => {
    const key = `${init?.body ? 'POST' : 'GET'} ${url}`;
    if (answers[key]) return answers[key]();
    if (url === base) return json(list);
    if (url.startsWith(`${base}/c1/projects?`)) return json([{ key: 'ABC', name: 'Apples' }]);
    if (url.startsWith(`${base}/c4/projects?`)) return json([{ key: 'acme/widgets', name: 'acme/widgets' }]);
    return json({ id: 'i1', state: 'scanning' });
  });
  const onstarted = vi.fn();
  const notifications = { danger: vi.fn() } as any;
  render(ImportStart, { projectId: 'p1', onstarted, xfetch: xfetch as any, notifications });

  return { xfetch, onstarted, notifications };
}

describe('ImportStart', () => {
  it('offers only Jira connections that work', async () => {
    setup();

    await expect.element(page.getByRole('option', { name: 'Work' })).toBeInTheDocument();
    expect(page.getByRole('option', { name: 'Old' }).query()).toBeNull();
    expect(page.getByRole('option', { name: 'Elsewhere' }).query()).toBeNull();
    // those of GitHub are for the other source
    expect(page.getByRole('option', { name: 'Code' }).query()).toBeNull();
  });

  it('offers only GitHub connections that work, and starts reading the repository chosen', async () => {
    const { xfetch, onstarted } = setup();
    await expect.element(page.getByRole('option', { name: 'Work' })).toBeInTheDocument();

    await userEvent.click(page.getByRole('radio', { name: 'GitHub connection' }));

    await expect.element(page.getByRole('option', { name: 'Code' })).toBeInTheDocument();
    expect(page.getByRole('option', { name: 'Work' }).query()).toBeNull();
    expect(page.getByRole('option', { name: 'Old code' }).query()).toBeNull();
    await userEvent.selectOptions(page.getByLabelText('Connection', { exact: true }), 'c4');
    await expect.element(page.getByRole('option', { name: 'acme/widgets' })).toBeInTheDocument();
    await userEvent.selectOptions(page.getByLabelText('GitHub repository'), 'acme/widgets');
    await userEvent.click(page.getByTestId('import-read'));

    await vi.waitFor(() => expect(onstarted).toHaveBeenCalledWith({ id: 'i1', state: 'scanning' }));
    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/imports', {
      body: { connectionId: 'c4', containerKey: 'acme/widgets' },
    });
  });

  it('forgets the connection chosen when the source is changed', async () => {
    setup();
    await expect.element(page.getByRole('option', { name: 'Work' })).toBeInTheDocument();
    await userEvent.selectOptions(page.getByLabelText('Connection', { exact: true }), 'c1');
    await expect.element(page.getByRole('option', { name: 'Apples (ABC)' })).toBeInTheDocument();

    await userEvent.click(page.getByRole('radio', { name: 'GitHub connection' }));

    await expect.element(page.getByLabelText('Connection', { exact: true })).toHaveValue('');
    await expect.element(page.getByTestId('import-read')).toBeDisabled();
  });

  it('says so when there is no GitHub connection to use', async () => {
    setup({}, [connections[0]]);
    await expect.element(page.getByRole('option', { name: 'Work' })).toBeInTheDocument();

    await userEvent.click(page.getByRole('radio', { name: 'GitHub connection' }));

    await expect.element(page.getByTestId('import-no-connection')).toHaveTextContent('no GitHub connection');
  });

  it('says so when there is no connection to use', async () => {
    setup({}, []);

    await expect.element(page.getByTestId('import-no-connection')).toBeInTheDocument();
    await expect.element(page.getByTestId('import-read')).toBeDisabled();
  });

  it('lists the projects of the connection, and starts reading the one chosen', async () => {
    const { xfetch, onstarted } = setup();
    await expect.element(page.getByRole('option', { name: 'Work' })).toBeInTheDocument();
    await expect.element(page.getByTestId('import-read')).toBeDisabled();

    await userEvent.selectOptions(page.getByLabelText('Connection', { exact: true }), 'c1');
    await expect.element(page.getByRole('option', { name: 'Apples (ABC)' })).toBeInTheDocument();
    await expect.element(page.getByTestId('import-read')).toBeDisabled();
    await userEvent.selectOptions(page.getByLabelText('Jira project'), 'ABC');
    await userEvent.click(page.getByTestId('import-read'));

    await vi.waitFor(() => expect(onstarted).toHaveBeenCalledWith({ id: 'i1', state: 'scanning' }));
    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/imports', {
      body: { connectionId: 'c1', containerKey: 'ABC' },
    });
  });

  it('says why starting was refused', async () => {
    const { notifications, onstarted } = setup({
      'POST /api/projects/p1/imports': () => failure('ORGANIZATION_OR_TEAM_SUBSCRIPTION_REQUIRED'),
    });
    await expect.element(page.getByRole('option', { name: 'Work' })).toBeInTheDocument();
    await userEvent.selectOptions(page.getByLabelText('Connection', { exact: true }), 'c1');
    await expect.element(page.getByRole('option', { name: 'Apples (ABC)' })).toBeInTheDocument();
    await userEvent.selectOptions(page.getByLabelText('Jira project'), 'ABC');

    await userEvent.click(page.getByTestId('import-read'));

    await vi.waitFor(() =>
      expect(notifications.danger).toHaveBeenCalledWith(expect.stringContaining('owns the project to be subscribed')),
    );
    expect(onstarted).not.toHaveBeenCalled();
  });

  it('says when the project already has an import', async () => {
    const { notifications } = setup({ 'POST /api/projects/p1/imports': () => failure('IMPORT_ACTIVE') });
    await expect.element(page.getByRole('option', { name: 'Work' })).toBeInTheDocument();
    await userEvent.selectOptions(page.getByLabelText('Connection', { exact: true }), 'c1');
    await expect.element(page.getByRole('option', { name: 'Apples (ABC)' })).toBeInTheDocument();
    await userEvent.selectOptions(page.getByLabelText('Jira project'), 'ABC');

    await userEvent.click(page.getByTestId('import-read'));

    await vi.waitFor(() =>
      expect(notifications.danger).toHaveBeenCalledWith('This project already has an import going.'),
    );
  });
});

describe('ImportStart sources', () => {
  it('offers only the connections when files may not be imported', async () => {
    AppConfig.AllowCsvImport = false;
    AppConfig.AllowJiraImport = false;
    setup();

    await expect.element(page.getByTestId('import-start')).toBeInTheDocument();
    await expect.element(page.getByRole('radio', { name: 'Jira connection' })).toBeChecked();
    await expect.element(page.getByRole('radio', { name: 'GitHub connection' })).toBeInTheDocument();
    expect(page.getByRole('radio', { name: 'CSV file' }).query()).toBeNull();
    expect(page.getByRole('radio', { name: 'Jira XML file' }).query()).toBeNull();
  });

  it('offers a CSV file when the instance allows it, in place of the Jira connection', async () => {
    AppConfig.AllowCsvImport = true;
    AppConfig.AllowJiraImport = false;
    setup();

    await userEvent.click(page.getByRole('radio', { name: 'CSV file' }));

    await expect.element(page.getByTestId('import-file-start')).toBeInTheDocument();
    expect(page.getByTestId('import-start').query()).toBeNull();
    await userEvent.click(page.getByRole('radio', { name: 'Jira connection' }));
    await expect.element(page.getByTestId('import-start')).toBeInTheDocument();
  });
});

describe('ImportStart Jira XML source', () => {
  it('offers a Jira XML file when the instance allows it, and sends it as one', async () => {
    AppConfig.AllowCsvImport = true;
    AppConfig.AllowJiraImport = true;
    const { xfetch, onstarted } = setup();

    await userEvent.click(page.getByRole('radio', { name: 'Jira XML file' }));
    await expect.element(page.getByText(/XML export from Jira/)).toBeInTheDocument();
    await userEvent.upload(
      page.getByTestId('import-file-input'),
      new File(['<rss/>'], 'jira.xml', { type: 'text/xml' }),
    );
    await userEvent.click(page.getByTestId('import-file-read'));

    await vi.waitFor(() => expect(onstarted).toHaveBeenCalled());
    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/imports/file?format=jira_xml', expect.anything());
  });

  it('offers a Trello board file, and sends it as one', async () => {
    const { xfetch, onstarted } = setup();

    await userEvent.click(page.getByRole('radio', { name: 'Trello board file' }));
    await expect.element(page.getByText(/JSON export of a Trello board/)).toBeInTheDocument();
    await userEvent.upload(
      page.getByTestId('import-file-input'),
      new File(['{}'], 'board.json', { type: 'application/json' }),
    );
    await userEvent.click(page.getByTestId('import-file-read'));

    await vi.waitFor(() => expect(onstarted).toHaveBeenCalled());
    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/imports/file?format=trello_json', expect.anything());
  });

  it('forgets the file chosen when the source is changed', async () => {
    AppConfig.AllowCsvImport = true;
    AppConfig.AllowJiraImport = true;
    setup();

    await userEvent.click(page.getByRole('radio', { name: 'CSV file' }));
    await userEvent.upload(
      page.getByTestId('import-file-input'),
      new File(['title\nOne\n'], 'a.csv', { type: 'text/csv' }),
    );
    await expect.element(page.getByTestId('import-file-name')).toHaveTextContent('a.csv');
    await userEvent.click(page.getByRole('radio', { name: 'Jira XML file' }));

    await expect.element(page.getByTestId('import-file-name')).toHaveTextContent('');
    await expect.element(page.getByTestId('import-file-read')).toBeDisabled();
  });
});

describe('ImportStart from Trello', () => {
  it('offers Trello connections, and starts reading the board chosen', async () => {
    const list = [...connections, { id: 't1', provider: 'trello', name: 'Boards', status: 'ok' }];
    const { xfetch, onstarted } = setup(
      { [`GET ${base}/t1/projects?query=`]: () => json([{ key: '65b000000000000000000001', name: 'Product' }]) },
      list,
    );

    await userEvent.click(page.getByRole('radio', { name: 'Trello connection' }));

    await expect.element(page.getByText('Copy the cards of a Trello board', { exact: false })).toBeInTheDocument();
    expect(page.getByRole('option', { name: 'Work' }).query()).toBeNull();
    await userEvent.selectOptions(page.getByLabelText('Connection', { exact: true }), 't1');
    await expect.element(page.getByRole('option', { name: 'Product', exact: true })).toBeInTheDocument();
    await userEvent.selectOptions(page.getByLabelText('Trello board', { exact: true }), '65b000000000000000000001');
    await userEvent.click(page.getByTestId('import-read'));

    await vi.waitFor(() => expect(onstarted).toHaveBeenCalled());
    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/imports', {
      body: { connectionId: 't1', containerKey: '65b000000000000000000001' },
    });
  });
});

describe('ImportStart from Asana', () => {
  it('offers Asana connections, and starts reading the project chosen', async () => {
    const list = [...connections, { id: 'a1', provider: 'asana', name: 'Tasks', status: 'ok' }];
    const { xfetch, onstarted } = setup(
      { [`GET ${base}/a1/projects?query=`]: () => json([{ key: '1200000000000001', name: 'Website (Acme)' }]) },
      list,
    );

    await userEvent.click(page.getByRole('radio', { name: 'Asana connection' }));

    await expect.element(page.getByText('Copy the tasks of an Asana project', { exact: false })).toBeInTheDocument();
    expect(page.getByRole('option', { name: 'Work' }).query()).toBeNull();
    await userEvent.selectOptions(page.getByLabelText('Connection', { exact: true }), 'a1');
    await expect.element(page.getByRole('option', { name: 'Website (Acme)', exact: true })).toBeInTheDocument();
    await userEvent.selectOptions(page.getByLabelText('Asana project', { exact: true }), '1200000000000001');
    await userEvent.click(page.getByTestId('import-read'));

    await vi.waitFor(() => expect(onstarted).toHaveBeenCalled());
    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/imports', {
      body: { connectionId: 'a1', containerKey: '1200000000000001' },
    });
  });
});

describe('ImportStart from Azure DevOps', () => {
  it('offers Azure DevOps connections, with the areas of a project, and starts reading the one chosen', async () => {
    const list = [...connections, { id: 'd1', provider: 'azure_devops', name: 'Boards', status: 'ok' }];
    const { xfetch, onstarted } = setup(
      {
        [`GET ${base}/d1/projects?query=`]: () =>
          json([
            { key: 'Web', name: 'Web' },
            { key: 'Web\\Checkout', name: 'Web / Checkout' },
          ]),
      },
      list,
    );

    await userEvent.click(page.getByRole('radio', { name: 'Azure DevOps connection' }));

    await expect
      .element(page.getByText('Copy the work items of an Azure DevOps project', { exact: false }))
      .toBeInTheDocument();
    expect(page.getByRole('option', { name: 'Work' }).query()).toBeNull();
    await userEvent.selectOptions(page.getByLabelText('Connection', { exact: true }), 'd1');
    await expect.element(page.getByRole('option', { name: 'Web / Checkout', exact: true })).toBeInTheDocument();
    await userEvent.selectOptions(
      page.getByLabelText('Azure DevOps project or area', { exact: true }),
      'Web\\Checkout',
    );
    await userEvent.click(page.getByTestId('import-read'));

    await vi.waitFor(() => expect(onstarted).toHaveBeenCalled());
    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/imports', {
      body: { connectionId: 'd1', containerKey: 'Web\\Checkout' },
    });
  });
});
