import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import Connections from './Connections.svelte';
import { user } from '../../stores';
import { get } from 'svelte/store';
import type { SessionUser } from '../../types/user';

const json = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) });
const failure = (error: string) => Promise.reject([new Error(), { json: () => Promise.resolve({ error }) }]);

const providers = [
  { id: 'jira_cloud', name: 'Jira Cloud', requiresHttps: true, accountRequired: true },
  { id: 'jira_data_center', name: 'Jira Data Center', requiresHttps: false, accountRequired: false },
  { id: 'github', name: 'GitHub', requiresHttps: false, accountRequired: false, readOnly: false },
  { id: 'gitlab', name: 'GitLab', requiresHttps: false, accountRequired: false },
  { id: 'forgejo', name: 'Forgejo / Gitea', requiresHttps: false, accountRequired: false, readOnly: true },
  { id: 'linear', name: 'Linear', requiresHttps: true, accountRequired: false },
  { id: 'trello', name: 'Trello', requiresHttps: true, accountRequired: true, readOnly: true },
  { id: 'asana', name: 'Asana', requiresHttps: true, accountRequired: false, readOnly: true },
  { id: 'azure_devops', name: 'Azure DevOps', requiresHttps: false, accountRequired: false, readOnly: true },
  { id: 'notion', name: 'Notion', requiresHttps: true, accountRequired: false, readOnly: true },
  { id: 'confluence_data_center', name: 'Confluence Data Center', requiresHttps: false, accountRequired: false },
];

const connection = (over: object = {}) => ({
  id: 'c1',
  provider: 'jira_cloud',
  name: 'Work',
  baseUrl: 'https://work.atlassian.net',
  account: 'a@example.com',
  status: 'ok',
  expiresAt: null,
  ...over,
});

const signedIn = { id: 'user-1', name: 'Jane', rank: 'REGISTERED', subscribed: true } as SessionUser;

function show(connections: object[], answer: (url: string) => Promise<unknown> = () => json({})) {
  user.create(signedIn);
  const xfetch = vi.fn((url: string, config?: any) => {
    if (url === '/api/integration-providers') return json(providers);
    if (url === '/api/users/user-1/connections' && !config) return json(connections);
    return answer(url);
  });
  const notifications = { success: vi.fn(), danger: vi.fn() };

  render(Connections, { xfetch: xfetch as any, notifications: notifications as any });

  return { xfetch, notifications };
}

const sent = (xfetch: ReturnType<typeof vi.fn>, url: string) =>
  (xfetch.mock.calls as any[]).find(call => call[0] === url && call[1])?.[1];

describe('Connections component', () => {
  it('shows which connections need attention', async () => {
    const soon = new Date(Date.now() + 3 * 86_400_000).toISOString();
    show([
      connection(),
      connection({ id: 'c2', name: 'Old', status: 'reconnect' }),
      connection({ id: 'c3', name: 'Ending', expiresAt: soon }),
      connection({ id: 'c4', name: 'Ended', expiresAt: '2020-01-01T00:00:00Z' }),
    ]);

    await expect.element(page.getByText('Connected', { exact: true })).toBeInTheDocument();
    await expect.element(page.getByText('Reconnect needed')).toBeInTheDocument();
    await expect.element(page.getByText('Expires soon')).toBeInTheDocument();
    await expect.element(page.getByText('Expired', { exact: true })).toBeInTheDocument();
  });

  it('adds a connection, asking for an email only where the tool needs one', async () => {
    const { xfetch, notifications } = show([]);

    await userEvent.click(page.getByTestId('connection-add'));
    await expect.element(page.getByLabelText('Account email')).toBeInTheDocument();
    await userEvent.selectOptions(page.getByLabelText('Tool'), 'jira_data_center');
    expect(page.getByLabelText('Account email').query()).toBeNull();

    await userEvent.fill(page.getByLabelText('Address'), 'https://jira.example.com');
    await userEvent.fill(page.getByLabelText('Access token'), 'secret');
    await userEvent.click(page.getByTestId('connection-save'));

    await vi.waitFor(() => expect(notifications.success).toHaveBeenCalled());
    expect(sent(xfetch, '/api/users/user-1/connections')?.body).toEqual({
      provider: 'jira_data_center',
      name: '',
      address: 'https://jira.example.com',
      account: '',
      token: 'secret',
      expiresAt: '',
      allowWrite: false,
    });
  });

  it('starts GitHub at github.com, with no email asked for', async () => {
    const { xfetch, notifications } = show([]);

    await userEvent.click(page.getByTestId('connection-add'));
    await userEvent.selectOptions(page.getByLabelText('Tool'), 'github');

    await expect.element(page.getByLabelText('Address')).toHaveValue('https://github.com');
    await expect.element(page.getByText(/GitHub Enterprise Server/)).toBeInTheDocument();
    expect(page.getByLabelText('Account email').query()).toBeNull();
    await userEvent.fill(page.getByLabelText('Access token'), 'ghp_secret');
    await userEvent.click(page.getByTestId('connection-save'));

    await vi.waitFor(() => expect(notifications.success).toHaveBeenCalled());
    expect(sent(xfetch, '/api/users/user-1/connections')?.body).toMatchObject({
      provider: 'github',
      address: 'https://github.com',
      account: '',
      token: 'ghp_secret',
    });
  });

  it('starts GitLab at gitlab.com, with no email asked for', async () => {
    const { xfetch, notifications } = show([]);

    await userEvent.click(page.getByTestId('connection-add'));
    await userEvent.selectOptions(page.getByLabelText('Tool'), 'gitlab');

    await expect.element(page.getByLabelText('Address')).toHaveValue('https://gitlab.com');
    await expect.element(page.getByText(/self-managed GitLab/)).toBeInTheDocument();
    expect(page.getByLabelText('Account email').query()).toBeNull();
    expect(page.getByLabelText('Allow Thunderdome to update issues').query()).toBeNull();
    await expect.element(page.getByText(/token needs the api scope instead of read_api/)).toBeInTheDocument();
    await userEvent.fill(page.getByLabelText('Access token'), 'glpat_secret');
    await userEvent.click(page.getByLabelText('Allow Thunderdome to create or update pages'));
    await userEvent.click(page.getByTestId('connection-save'));

    await vi.waitFor(() => expect(notifications.success).toHaveBeenCalled());
    expect(sent(xfetch, '/api/users/user-1/connections')?.body).toMatchObject({
      provider: 'gitlab',
      address: 'https://gitlab.com',
      account: '',
      token: 'glpat_secret',
      allowWrite: true,
    });
  });

  it('asks for the address of a Forgejo or Gitea, with no email', async () => {
    const { xfetch, notifications } = show([]);

    await userEvent.click(page.getByTestId('connection-add'));
    await userEvent.selectOptions(page.getByLabelText('Tool'), 'forgejo');

    await expect.element(page.getByLabelText('Address')).toHaveValue('');
    await expect.element(page.getByText(/Forgejo or Gitea, such as/)).toBeInTheDocument();
    expect(page.getByLabelText('Account email').query()).toBeNull();
    await userEvent.fill(page.getByLabelText('Address'), 'https://codeberg.org');
    await userEvent.fill(page.getByLabelText('Access token'), 'fj_secret');
    await userEvent.click(page.getByTestId('connection-save'));

    await vi.waitFor(() => expect(notifications.success).toHaveBeenCalled());
    expect(sent(xfetch, '/api/users/user-1/connections')?.body).toMatchObject({
      provider: 'forgejo',
      address: 'https://codeberg.org',
      token: 'fj_secret',
    });
  });

  it('connects Linear with only a key, which may be allowed to send estimates', async () => {
    const { xfetch, notifications } = show([]);

    await userEvent.click(page.getByTestId('connection-add'));
    await userEvent.selectOptions(page.getByLabelText('Tool'), 'linear');

    expect(page.getByLabelText('Address').query()).toBeNull();
    expect(page.getByLabelText('Account email').query()).toBeNull();
    await expect.element(page.getByLabelText('Allow Thunderdome to update issues')).toBeInTheDocument();
    await userEvent.click(page.getByLabelText('Allow Thunderdome to update issues'));
    await userEvent.fill(page.getByLabelText('Access token'), 'lin_api_secret');
    await userEvent.click(page.getByTestId('connection-save'));

    await vi.waitFor(() => expect(notifications.success).toHaveBeenCalled());
    expect(sent(xfetch, '/api/users/user-1/connections')?.body).toMatchObject({
      provider: 'linear',
      address: 'https://linear.app',
      token: 'lin_api_secret',
      allowWrite: true,
    });
  });

  it('connects Trello with an API key and a token made for it', async () => {
    const { xfetch, notifications } = show([]);

    await userEvent.click(page.getByTestId('connection-add'));
    await userEvent.selectOptions(page.getByLabelText('Tool'), 'trello');

    expect(page.getByLabelText('Address').query()).toBeNull();
    expect(page.getByLabelText('Account email').query()).toBeNull();
    expect(page.getByLabelText('Allow Thunderdome to update issues').query()).toBeNull();
    await userEvent.fill(page.getByLabelText('API key'), 'trellokey');
    await expect
      .element(page.getByRole('link', { name: 'Get a read only token from Trello' }))
      .toHaveAttribute(
        'href',
        expect.stringContaining('scope=read&response_type=token&name=Thunderdome&key=trellokey'),
      );
    await userEvent.fill(page.getByLabelText('Access token'), 'trellotoken');
    await userEvent.click(page.getByTestId('connection-save'));

    await vi.waitFor(() => expect(notifications.success).toHaveBeenCalled());
    expect(sent(xfetch, '/api/users/user-1/connections')?.body).toMatchObject({
      provider: 'trello',
      address: 'https://trello.com',
      account: 'trellokey',
      token: 'trellotoken',
    });
  });

  it('connects Asana with only a personal access token', async () => {
    const { xfetch, notifications } = show([]);

    await userEvent.click(page.getByTestId('connection-add'));
    await userEvent.selectOptions(page.getByLabelText('Tool'), 'asana');

    expect(page.getByLabelText('Address').query()).toBeNull();
    expect(page.getByLabelText('Account email').query()).toBeNull();
    expect(page.getByLabelText('Allow Thunderdome to update issues').query()).toBeNull();
    await expect.element(page.getByText('personal access token', { exact: false })).toBeInTheDocument();
    await userEvent.fill(page.getByLabelText('Access token'), 'asanatoken');
    await userEvent.click(page.getByTestId('connection-save'));

    await vi.waitFor(() => expect(notifications.success).toHaveBeenCalled());
    expect(sent(xfetch, '/api/users/user-1/connections')?.body).toMatchObject({
      provider: 'asana',
      address: 'https://app.asana.com',
      token: 'asanatoken',
    });
  });

  it('connects Notion with only the token of an integration', async () => {
    const { xfetch, notifications } = show([]);

    await userEvent.click(page.getByTestId('connection-add'));
    await userEvent.selectOptions(page.getByLabelText('Tool'), 'notion');

    expect(page.getByLabelText('Address').query()).toBeNull();
    expect(page.getByLabelText('Account email').query()).toBeNull();
    await expect.element(page.getByText('internal integration', { exact: false })).toBeInTheDocument();
    await userEvent.fill(page.getByLabelText('Access token'), 'ntn_token');
    await userEvent.click(page.getByTestId('connection-save'));

    await vi.waitFor(() => expect(notifications.success).toHaveBeenCalled());
    expect(sent(xfetch, '/api/users/user-1/connections')?.body).toMatchObject({
      provider: 'notion',
      address: 'https://api.notion.com',
      token: 'ntn_token',
    });
  });

  it('connects Azure DevOps with the address of an organization and a personal access token', async () => {
    const { xfetch, notifications } = show([]);

    await userEvent.click(page.getByTestId('connection-add'));
    await userEvent.selectOptions(page.getByLabelText('Tool'), 'azure_devops');

    expect(page.getByLabelText('Account email').query()).toBeNull();
    expect(page.getByLabelText('Allow Thunderdome to update issues').query()).toBeNull();
    await expect
      .element(page.getByText('https://dev.azure.com/yourorganization', { exact: false }))
      .toBeInTheDocument();
    await userEvent.fill(page.getByLabelText('Address'), 'https://dev.azure.com/acme');
    await userEvent.fill(page.getByLabelText('Access token'), 'adotoken');
    await userEvent.click(page.getByTestId('connection-save'));

    await vi.waitFor(() => expect(notifications.success).toHaveBeenCalled());
    expect(sent(xfetch, '/api/users/user-1/connections')?.body).toMatchObject({
      provider: 'azure_devops',
      address: 'https://dev.azure.com/acme',
      token: 'adotoken',
    });
  });

  it('connects to a Confluence that retros can be published to', async () => {
    const { xfetch, notifications } = show([]);

    await userEvent.click(page.getByTestId('connection-add'));
    await userEvent.selectOptions(page.getByLabelText('Tool'), 'confluence_data_center');

    await expect.element(page.getByText(/or the address of your Confluence Data Center/)).toBeInTheDocument();
    await expect.element(page.getByText(/that can create pages/)).toBeInTheDocument();
    await userEvent.fill(page.getByLabelText('Address'), 'https://wiki.example.com');
    await userEvent.fill(page.getByLabelText('Access token'), 'cf_secret');
    await userEvent.click(page.getByLabelText('Allow Thunderdome to create or update pages'));
    await userEvent.click(page.getByTestId('connection-save'));

    await vi.waitFor(() => expect(notifications.success).toHaveBeenCalled());
    expect(sent(xfetch, '/api/users/user-1/connections')?.body).toMatchObject({
      provider: 'confluence_data_center',
      address: 'https://wiki.example.com',
      token: 'cf_secret',
      allowWrite: true,
    });
  });

  it('offers no updates to a tool that is only read from, but does to one that is not', async () => {
    const { xfetch } = show([]);
    await userEvent.click(page.getByTestId('connection-add'));

    await expect.element(page.getByLabelText('Allow Thunderdome to update issues')).toBeInTheDocument();
    await userEvent.click(page.getByLabelText('Allow Thunderdome to update issues'));
    await userEvent.selectOptions(page.getByLabelText('Tool'), 'forgejo');
    expect(page.getByLabelText('Allow Thunderdome to update issues').query()).toBeNull();

    // what was ticked for another tool isn't sent along
    await userEvent.fill(page.getByLabelText('Address'), 'https://git.example.com');
    await userEvent.fill(page.getByLabelText('Access token'), 'fj_secret');
    await userEvent.click(page.getByTestId('connection-save'));
    await vi.waitFor(() =>
      expect(sent(xfetch, '/api/users/user-1/connections')?.body).toMatchObject({ allowWrite: false }),
    );
  });

  it('shows no way to allow updates on a connection to a tool that is only read from', async () => {
    show([connection({ id: 'g1', provider: 'forgejo', name: 'Hub' }), connection({ id: 'j1', name: 'Tracker' })]);

    await expect
      .element(page.getByTestId('connection').filter({ hasText: 'Tracker' }).getByTestId('connection-write'))
      .toBeInTheDocument();
    expect(
      page.getByTestId('connection').filter({ hasText: 'Hub' }).getByTestId('connection-write').query(),
    ).toBeNull();
  });

  it('keeps an address that was written when the tool changes, and drops one that was only offered', async () => {
    show([]);
    await userEvent.click(page.getByTestId('connection-add'));

    await userEvent.selectOptions(page.getByLabelText('Tool'), 'github');
    await userEvent.selectOptions(page.getByLabelText('Tool'), 'jira_data_center');
    await expect.element(page.getByLabelText('Address')).toHaveValue('');

    await userEvent.selectOptions(page.getByLabelText('Tool'), 'github');
    await userEvent.fill(page.getByLabelText('Address'), 'https://git.example.com');
    await userEvent.selectOptions(page.getByLabelText('Tool'), 'jira_data_center');
    await expect.element(page.getByLabelText('Address')).toHaveValue('https://git.example.com');
  });

  it('replaces a token without asking for the address again', async () => {
    const { xfetch, notifications } = show([connection({ status: 'reconnect' })], () =>
      failure('CONNECTION_UNAUTHORIZED'),
    );

    await userEvent.click(page.getByTestId('connection-replace'));
    expect(page.getByLabelText('Address').query()).toBeNull();
    await userEvent.fill(page.getByLabelText('Access token'), 'new-token');
    await userEvent.click(page.getByTestId('connection-save'));

    await vi.waitFor(() => expect(notifications.danger).toHaveBeenCalledWith('The tool rejected the access token'));
    expect(sent(xfetch, '/api/users/user-1/connections/c1/token')).toEqual({
      method: 'PUT',
      body: { token: 'new-token', expiresAt: '' },
    });
  });

  it('tests a connection and says who it signs in as', async () => {
    const { notifications } = show([connection()], () => json({ name: 'J Doe' }));

    await userEvent.click(page.getByTestId('connection-test'));

    await vi.waitFor(() => expect(notifications.success).toHaveBeenCalledWith('Connected as J Doe'));
  });

  it('notes that the subscription ended, keeping the connections removable', async () => {
    const { notifications } = show([connection()], () => failure('REQUIRES_SUBSCRIBED_USER'));

    await userEvent.click(page.getByTestId('connection-test'));

    await vi.waitFor(() =>
      expect(notifications.danger).toHaveBeenCalledWith('A subscription is needed to use connections'),
    );
    expect(get(user)).toEqual({ ...signedIn, subscribed: false });
    await expect.element(page.getByTestId('connection-delete')).toBeInTheDocument();
  });

  it('is read only until updates are allowed', async () => {
    const { xfetch } = show([connection({ access: 'read' })]);

    await expect.element(page.getByTestId('connection-access')).toHaveTextContent('Read only');
    await userEvent.click(page.getByTestId('connection-write'));

    await vi.waitFor(() =>
      expect(sent(xfetch, '/api/users/user-1/connections/c1/access')).toEqual({
        method: 'PUT',
        body: { allowWrite: true },
      }),
    );
  });

  it('deletes a connection once confirmed', async () => {
    const { xfetch } = show([connection()]);

    await userEvent.click(page.getByTestId('connection-delete'));
    expect(sent(xfetch, '/api/users/user-1/connections/c1')).toBeUndefined();
    await userEvent.click(page.getByRole('button', { name: 'Confirm Delete' }));

    await vi.waitFor(() => expect(sent(xfetch, '/api/users/user-1/connections/c1')).toEqual({ method: 'DELETE' }));
  });
});
