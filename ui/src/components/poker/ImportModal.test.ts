import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';

import ImportModal from './ImportModal.svelte';
import { AppConfig } from '../../config';
import { user } from '../../stores';

const json = (data: unknown) => Promise.resolve(new Response(JSON.stringify({ data })));

const connection = (id: string, provider: string, name = id) => ({ id, provider, name, status: 'active' });

function setup({
  connections = [] as object[],
  rank = 'REGISTERED',
  subscribed = true,
  workItems = true,
}: { connections?: object[]; rank?: string; subscribed?: boolean; workItems?: boolean } = {}) {
  user.create({ id: 'user-1', name: 'Sam', rank, subscribed } as any);
  const notifications = {
    show: vi.fn(),
    success: vi.fn(),
    danger: vi.fn(),
    warning: vi.fn(),
    info: vi.fn(),
    removeToast: vi.fn(),
  };
  const xfetch = vi.fn((url: string) => {
    if (url === '/api/users/user-1/connections') return json(connections);
    return json([]);
  });
  const toggleImport = vi.fn();
  const handlePlanAdd = vi.fn();
  render(ImportModal, {
    xfetch,
    notifications,
    toggleImport,
    handlePlanAdd,
    gameId: 'game-1',
    handleWorkItems: workItems ? vi.fn() : undefined,
  } as any);

  return { xfetch, toggleImport, handlePlanAdd };
}

const connectionCalls = (xfetch: ReturnType<typeof vi.fn>) =>
  xfetch.mock.calls.filter(([url]) => url === '/api/users/user-1/connections').length;

describe('ImportModal', () => {
  beforeEach(() => {
    Object.assign(AppConfig as any, {
      FeatureProject: true,
      FeatureStoryboard: true,
      SubscriptionsEnabled: true,
      AllowCsvImport: true,
      AllowJiraImport: true,
    });
  });

  afterEach(() => {
    user.delete();
  });

  it('offers only other tools and files to what is not a game', async () => {
    user.create({ id: 'user-1', name: 'Sam', rank: 'REGISTERED', subscribed: true } as any);
    render(ImportModal, {
      xfetch: vi.fn(() => json([])),
      notifications: { danger: vi.fn() },
      externalOnly: true,
      heading: 'Import items',
    } as any);

    await expect.element(page.getByRole('heading', { name: 'Import items' })).toBeVisible();
    await expect.element(page.getByTestId('import-from-csv')).toBeVisible();
    await expect.element(page.getByTestId('import-from-game')).not.toBeInTheDocument();
  });

  it('lists where stories can come from without opening an importer', async () => {
    setup();

    await expect.element(page.getByRole('heading', { name: 'Import Stories' })).toBeVisible();
    await expect.element(page.getByTestId('import-from-work-items')).toBeVisible();
    await expect.element(page.getByRole('button', { name: 'Another Planning Poker game' })).toBeVisible();
    await expect.element(page.getByRole('button', { name: 'Storyboard' })).toBeVisible();
    await expect.element(page.getByRole('button', { name: 'CSV file' })).toBeVisible();
    await expect.element(page.getByRole('button', { name: 'Jira XML' })).toBeVisible();
    expect(page.getByRole('combobox').query()).toBeNull();
  });

  it('offers only the tools there are connections to, loading them once', async () => {
    const { xfetch } = setup({
      connections: [connection('c1', 'jira_cloud'), connection('c2', 'jira_datacenter'), connection('c3', 'github')],
    });

    await expect.element(page.getByTestId('import-from-jira')).toBeVisible();
    await expect.element(page.getByTestId('import-from-github')).toBeVisible();
    expect(page.getByTestId('import-from-gitlab').query()).toBeNull();
    expect(page.getByTestId('import-from-linear').query()).toBeNull();
    expect(page.getByTestId('import-from-forgejo').query()).toBeNull();
    expect(connectionCalls(xfetch)).toBe(1);
  });

  it('points to the profile once when no tool is connected', async () => {
    setup();

    await expect.element(page.getByTestId('import-tools-none')).toBeVisible();
    await expect
      .element(page.getByRole('link', { name: 'Open your profile' }))
      .toHaveAttribute('href', expect.stringContaining('?tab=connections'));
    expect(page.getByRole('link', { name: 'Open your profile' }).elements()).toHaveLength(1);
  });

  it('asks a guest to log in, without loading connections', async () => {
    const { xfetch } = setup({ rank: 'GUEST', workItems: false });

    await expect.element(page.getByText('Log in to connect other tools')).toBeVisible();
    await expect.element(page.getByRole('button', { name: 'Another Planning Poker game' })).toBeVisible();
    expect(connectionCalls(xfetch)).toBe(0);
  });

  it('offers every import from Thunderdome without a subscription', async () => {
    const { xfetch } = setup({ subscribed: false });

    await expect.element(page.getByTestId('import-from-work-items')).toBeVisible();
    await expect.element(page.getByRole('button', { name: 'Another Planning Poker game' })).toBeVisible();
    await expect.element(page.getByRole('button', { name: 'Storyboard' })).toBeVisible();
    await expect.element(page.getByRole('link', { name: 'Subscribe' })).toBeVisible();
    expect(connectionCalls(xfetch)).toBe(0);
  });

  it('opens one importer, and goes back to the list', async () => {
    setup({ connections: [connection('c1', 'github', 'My GitHub')] });

    await userEvent.click(page.getByTestId('import-from-github'));

    await expect.element(page.getByRole('heading', { name: 'Import from GitHub' })).toBeVisible();
    await expect.element(page.getByLabelText('Select a GitHub connection')).toBeVisible();
    await expect.element(page.getByTestId('import-back')).toHaveFocus();
    expect(page.getByRole('button', { name: 'Another Planning Poker game' }).query()).toBeNull();

    await userEvent.click(page.getByTestId('import-back'));

    await expect.element(page.getByTestId('import-from-github')).toHaveFocus();
    expect(page.getByLabelText('Select a GitHub connection').query()).toBeNull();
  });

  it('leaves out work items where there is no game to add them to', async () => {
    setup({ workItems: false });

    await expect.element(page.getByRole('button', { name: 'Another Planning Poker game' })).toBeVisible();
    expect(page.getByTestId('import-from-work-items').query()).toBeNull();
  });

  it('leaves out file imports the instance turned off', async () => {
    Object.assign(AppConfig as any, { AllowCsvImport: false, AllowJiraImport: false });
    setup();

    await expect.element(page.getByRole('button', { name: 'Another Planning Poker game' })).toBeVisible();
    expect(page.getByRole('heading', { name: 'From a file' }).query()).toBeNull();
  });

  it('adds every row of a CSV file and closes once', async () => {
    const { toggleImport, handlePlanAdd } = setup();

    await userEvent.click(page.getByRole('button', { name: 'CSV file' }));
    await expect.element(page.getByText('Type,Title,ReferenceId,Link,Description,AcceptanceCriteria')).toBeVisible();

    const file = new File(['Story,Checkout,ABC-1,,Pay,\nStory,Search,ABC-2,,Find,\n'], 'stories.csv', {
      type: 'text/csv',
    });
    await userEvent.upload(page.getByLabelText('Select file...'), file);

    await expect.poll(() => handlePlanAdd.mock.calls.length).toBe(2);
    expect(handlePlanAdd).toHaveBeenCalledWith(expect.objectContaining({ planName: 'Search' }));
    await expect.poll(() => toggleImport.mock.calls.length).toBe(1);
  });
});
