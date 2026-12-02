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
];

function setup(answers: Record<string, () => Promise<unknown>> = {}, list: unknown[] = connections) {
  user.create({ id: 'user-1', rank: 'REGISTERED' } as SessionUser);
  const xfetch = vi.fn((url: string, init?: { method?: string; body?: unknown }) => {
    const key = `${init?.body ? 'POST' : 'GET'} ${url}`;
    if (answers[key]) return answers[key]();
    if (url === base) return json(list);
    if (url.startsWith(`${base}/c1/projects?`)) return json([{ key: 'ABC', name: 'Apples' }]);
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

    await userEvent.selectOptions(page.getByLabelText('Jira connection'), 'c1');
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
    await userEvent.selectOptions(page.getByLabelText('Jira connection'), 'c1');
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
    await userEvent.selectOptions(page.getByLabelText('Jira connection'), 'c1');
    await expect.element(page.getByRole('option', { name: 'Apples (ABC)' })).toBeInTheDocument();
    await userEvent.selectOptions(page.getByLabelText('Jira project'), 'ABC');

    await userEvent.click(page.getByTestId('import-read'));

    await vi.waitFor(() =>
      expect(notifications.danger).toHaveBeenCalledWith('This project already has an import going.'),
    );
  });
});

describe('ImportStart sources', () => {
  it('offers only the Jira connection when files may not be imported', async () => {
    AppConfig.AllowCsvImport = false;
    AppConfig.AllowJiraImport = false;
    setup();

    await expect.element(page.getByTestId('import-start')).toBeInTheDocument();
    expect(page.getByTestId('import-sources').query()).toBeNull();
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
