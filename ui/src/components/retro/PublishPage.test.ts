import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';

import { user } from '../../stores';
import PublishPage from './PublishPage.svelte';

const respond = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) });

const connection = (overrides = {}) => ({
  id: 'c1',
  userId: 'u1',
  provider: 'confluence_cloud',
  name: 'Acme wiki',
  access: 'write',
  status: 'ok',
  ...overrides,
});

const answers = (connections: unknown[], publish?: () => Promise<unknown>) =>
  vi.fn((url: string, options?: { body?: unknown }) => {
    if (url === '/api/users/u1/connections') return respond(connections);
    if (url.includes('/spaces/ENG/pages')) return respond([{ id: '11', title: 'Retros' }]);
    if (url.includes('/spaces')) return respond([{ key: 'ENG', name: 'Engineering' }]);
    if (url === '/api/retros/r1/pages' && publish) return publish();
    return Promise.reject(new Error(`unexpected ${url} ${JSON.stringify(options)}`));
  });

const setup = (xfetch: ReturnType<typeof answers>) => {
  const notifications = { success: vi.fn(), danger: vi.fn() };
  render(PublishPage, {
    path: '/api/retros/r1',
    name: 'Sprint 4',
    labels: () => ({ actionItemsLabel: 'Action Items' }),
    notice: 'Sent as a new page',
    xfetch,
    notifications,
    closeModal: vi.fn(),
  } as any);

  return notifications;
};

describe('PublishPage', () => {
  beforeEach(() => {
    user.create({ id: 'u1', name: 'Ana', rank: 'REGISTERED', locale: 'en', subscribed: true } as any);
  });

  afterEach(() => {
    user.delete();
  });

  it('only offers wiki connections that can make pages', async () => {
    const xfetch = answers([
      connection({ id: 'c1', name: 'Acme wiki' }),
      connection({ id: 'c2', name: 'Read only wiki', access: 'read' }),
      connection({ id: 'c3', name: 'Jira', provider: 'jira_cloud' }),
      connection({ id: 'c4', name: 'Broken wiki', status: 'reconnect' }),
      connection({ id: 'c5', name: 'Other wiki', provider: 'confluence_data_center' }),
      connection({ id: 'c6', name: 'Project wiki', provider: 'gitlab' }),
    ]);
    setup(xfetch);

    const select = page.getByLabelText('Select a Confluence/GitLab Wiki connection');
    await expect.element(select).toBeInTheDocument();
    const options = Array.from(select.element().querySelectorAll('option')).map(o => o.textContent?.trim());
    expect(options).toEqual(['Select a Confluence/GitLab Wiki connection', 'Acme wiki', 'Other wiki', 'Project wiki']);
  });

  it('says when there is nothing to publish with', async () => {
    setup(answers([connection({ access: 'read' })]));

    await expect
      .element(page.getByText('You have no Confluence/GitLab Wiki connection that can make pages.'))
      .toBeVisible();
    await expect.element(page.getByRole('button', { name: 'Publish' })).toBeDisabled();
  });

  it.each([
    ['gitlab', 'No projects found. The token needs the api scope'],
    ['confluence_cloud', 'No spaces found.'],
  ])('says why no spaces are listed for %s', async (provider, message) => {
    const xfetch = vi.fn((url: string) =>
      url === '/api/users/u1/connections' ? respond([connection({ provider })]) : respond([]),
    );
    setup(xfetch as ReturnType<typeof answers>);

    await expect.element(page.getByTestId('retro-publish-no-spaces')).toHaveTextContent(message);
  });

  it('publishes under the chosen space and parent page', async () => {
    const xfetch = answers([connection()], () => respond({ id: '99', title: 'Sprint 4', url: 'https://wiki/99' }));
    const notifications = setup(xfetch);

    // the only connection is chosen, and its spaces listed
    await expect.element(page.getByLabelText('Space', { exact: true })).toBeInTheDocument();
    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledWith('/api/users/u1/connections/c1/spaces?query='));
    await userEvent.selectOptions(page.getByLabelText('Space', { exact: true }), 'ENG');
    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledWith('/api/users/u1/connections/c1/spaces/ENG/pages?query='));
    await userEvent.selectOptions(page.getByLabelText('Parent page', { exact: true }), '11');

    await expect.element(page.getByLabelText('Page title')).toHaveValue('Sprint 4');
    await page.getByRole('button', { name: 'Publish' }).click();

    await expect.element(page.getByTestId('retro-published-link')).toHaveAttribute('href', 'https://wiki/99');
    expect(xfetch).toHaveBeenLastCalledWith('/api/retros/r1/pages', {
      body: {
        connectionId: 'c1',
        spaceKey: 'ENG',
        parentId: '11',
        title: 'Sprint 4',
        actionItemsLabel: 'Action Items',
      },
    });
    expect(notifications.success).toHaveBeenCalledWith('Published to Confluence/GitLab Wiki');
  });

  it('shows why Confluence turned a page down', async () => {
    const refusal = () =>
      Promise.reject([
        new Error('refused'),
        { json: () => Promise.resolve({ error: 'ISSUE_REFUSED: A page with this title already exists' }) },
      ]);
    setup(answers([connection()], refusal));

    await expect.element(page.getByLabelText('Space', { exact: true })).toBeInTheDocument();
    await userEvent.selectOptions(page.getByLabelText('Space', { exact: true }), 'ENG');
    await page.getByRole('button', { name: 'Publish' }).click();

    await expect.element(page.getByRole('alert')).toHaveTextContent('A page with this title already exists');
  });
});
