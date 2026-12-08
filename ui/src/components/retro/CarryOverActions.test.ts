import { describe, expect, it, vi } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import CarryOverActions from './CarryOverActions.svelte';

import type { ApiClient } from '../../types/apiclient';
import type { NotificationService } from '../../types/notifications';

const notifications = (): NotificationService => ({
  show: vi.fn(),
  success: vi.fn(),
  danger: vi.fn(),
  warning: vi.fn(),
  info: vi.fn(),
  removeToast: vi.fn(),
});

const json = (data: unknown) =>
  new Response(JSON.stringify(data), { status: 200, headers: { 'Content-Type': 'application/json' } });

const action = (id: string, content: string, overrides: object = {}) => ({
  id,
  retroId: 'earlier-retro',
  content,
  completed: false,
  assignees: [],
  comments: [],
  ...overrides,
});

// serves the open actions, and answers any change with success unless told otherwise
const client = (actions: unknown[], failing = false) =>
  vi.fn((url: string, init?: { method?: string }) => {
    if (init?.method && failing) {
      return Promise.reject([new Error('nope'), new Response(null, { status: 500 })]);
    }

    return Promise.resolve(json(init?.method ? {} : { data: actions, meta: { count: actions.length } }));
  }) as unknown as ApiClient & ReturnType<typeof vi.fn>;

const team = { id: 'team-1' };

// the calls that change something, as opposed to those that read
const changes = (xfetch: ReturnType<typeof vi.fn>) => xfetch.mock.calls.filter(([, init]) => init?.method);

describe('CarryOverActions component', () => {
  it('asks for the team’s open actions, leaving out the retro being run', async () => {
    const xfetch = client([action('a1', 'Fix deploys')]);
    render(CarryOverActions, { xfetch, notifications: notifications(), team, retroId: 'this-retro' });

    await expect.element(page.getByText('Fix deploys')).toBeInTheDocument();

    expect(xfetch).toHaveBeenCalledWith(
      '/api/teams/team-1/retro-actions?completed=false&limit=50&offset=0&excludeRetroId=this-retro',
    );
  });

  it('uses the organization and department paths of a team that has them', async () => {
    const xfetch = client([action('a1', 'Fix deploys')]);
    render(CarryOverActions, {
      xfetch,
      notifications: notifications(),
      team: { id: 'team-1', organization_id: 'org-1', department_id: 'dept-1' },
      retroId: 'this-retro',
    });

    await expect.element(page.getByText('Fix deploys')).toBeInTheDocument();

    expect(xfetch.mock.calls[0][0]).toContain('/api/organizations/org-1/departments/dept-1/teams/team-1/retro-actions');
  });

  it('shows nothing when there are no open actions', async () => {
    const xfetch = client([]);
    render(CarryOverActions, { xfetch, notifications: notifications(), team, retroId: 'this-retro' });

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalled());
    await expect.element(page.getByTestId('carry-over-actions')).not.toBeInTheDocument();
  });

  it('tells the user when the actions could not be loaded', async () => {
    const note = notifications();
    const xfetch = vi.fn(() => Promise.reject([new Error('nope')])) as unknown as ApiClient;
    render(CarryOverActions, { xfetch, notifications: note, team, retroId: 'this-retro' });

    await vi.waitFor(() => expect(note.danger).toHaveBeenCalledWith('Failed to load the open action items'));
  });

  it('shows the due date, the overdue warning and the group', async () => {
    const xfetch = client([action('a1', 'Fix deploys', { dueDate: '2020-01-01', groupName: 'Slow CI' })]);
    render(CarryOverActions, { xfetch, notifications: notifications(), team, retroId: 'this-retro' });

    await expect.element(page.getByText('Overdue')).toBeInTheDocument();
    await expect.element(page.getByTestId('action-group')).toHaveTextContent('Slow CI');
  });

  it('marks an action done on its own retro and takes it off the list', async () => {
    const xfetch = client([action('a1', 'Fix deploys'), action('a2', 'Write docs')]);
    render(CarryOverActions, { xfetch, notifications: notifications(), team, retroId: 'this-retro' });

    await page.getByTestId('carry-over-done').first().click();

    await expect.element(page.getByText('Fix deploys')).not.toBeInTheDocument();
    await expect.element(page.getByText('Write docs')).toBeInTheDocument();
    expect(xfetch).toHaveBeenCalledWith('/api/retros/earlier-retro/actions/a1', {
      method: 'PUT',
      body: { content: 'Fix deploys', completed: true },
    });
  });

  it('keeps an action open without changing it', async () => {
    const xfetch = client([action('a1', 'Fix deploys')]);
    render(CarryOverActions, { xfetch, notifications: notifications(), team, retroId: 'this-retro' });

    await page.getByTestId('carry-over-keep').click();

    await expect.element(page.getByText('Kept open')).toBeInTheDocument();
    await expect.element(page.getByText('Fix deploys')).toBeInTheDocument();
    await expect.element(page.getByTestId('carry-over-done')).not.toBeInTheDocument();
    expect(changes(xfetch)).toHaveLength(0);
  });

  it('drops an action only once it is confirmed', async () => {
    const xfetch = client([action('a1', 'Fix deploys')]);
    render(CarryOverActions, { xfetch, notifications: notifications(), team, retroId: 'this-retro' });

    await page.getByTestId('carry-over-drop').click();
    await page.getByTestId('confirm-cancel').click();

    await expect.element(page.getByText('Fix deploys')).toBeInTheDocument();
    expect(changes(xfetch)).toHaveLength(0);

    await page.getByTestId('carry-over-drop').click();
    await page.getByTestId('confirm-confirm').click();

    await expect.element(page.getByText('Fix deploys')).not.toBeInTheDocument();
    expect(xfetch).toHaveBeenCalledWith('/api/retros/earlier-retro/actions/a1', { method: 'DELETE' });
  });

  it('keeps the action and says so when it could not be changed', async () => {
    const note = notifications();
    const xfetch = client([action('a1', 'Fix deploys')], true);
    render(CarryOverActions, { xfetch, notifications: note, team, retroId: 'this-retro' });

    await page.getByTestId('carry-over-done').click();

    await vi.waitFor(() => expect(note.danger).toHaveBeenCalledOnce());
    await expect.element(page.getByText('Fix deploys')).toBeInTheDocument();
  });

  describe('assignees and comments', () => {
    const people = [
      { id: 'u1', name: 'Ada', avatar: '', gravatarHash: '' },
      { id: 'u2', name: 'Grace', avatar: '', gravatarHash: '' },
    ];
    // serves the actions and the team's users, and answers any change with success
    const withUsers = (actions: unknown[]) =>
      vi.fn((url: string, init?: { method?: string }) => {
        if (init?.method) return Promise.resolve(json({}));
        if (url.includes('/users')) return Promise.resolve(json({ data: people }));

        return Promise.resolve(json({ data: actions, meta: { count: actions.length } }));
      }) as unknown as ApiClient & ReturnType<typeof vi.fn>;

    it('assigns a team member and reloads the list', async () => {
      const xfetch = withUsers([action('a1', 'Fix deploys')]);
      render(CarryOverActions, { xfetch, notifications: notifications(), team, retroId: 'this-retro' });

      await page.getByTestId('carry-over-assignees').click();
      await page.getByRole('combobox').selectOptions('u2');
      await page.getByRole('button', { name: 'Add' }).click();

      await vi.waitFor(() =>
        expect(xfetch).toHaveBeenCalledWith('/api/retros/earlier-retro/actions/a1/assignees', {
          method: 'POST',
          body: { user_id: 'u2' },
        }),
      );
    });

    it('opens the comments of an action and shows what was said', async () => {
      const xfetch = withUsers([
        action('a1', 'Fix deploys', {
          comments: [
            {
              id: 'c1',
              user_id: 'u1',
              comment: 'Needs a look',
              retro_id: 'earlier-retro',
              created_date: new Date().toISOString(),
              updated_date: new Date().toISOString(),
            },
          ],
        }),
      ]);
      render(CarryOverActions, { xfetch, notifications: notifications(), team, retroId: 'this-retro' });

      await page.getByTestId('action-comments').click();

      await expect.element(page.getByText('Needs a look')).toBeInTheDocument();
    });
  });

  it('shows more once there are more than a page', async () => {
    const many = Array.from({ length: 3 }, (_, i) => action(`a${i}`, `action ${i}`));
    const xfetch = vi.fn((url: string) =>
      Promise.resolve(json({ data: many.slice(0, url.includes('limit=100') ? 3 : 2), meta: { count: 3 } })),
    ) as unknown as ApiClient & ReturnType<typeof vi.fn>;
    render(CarryOverActions, { xfetch, notifications: notifications(), team, retroId: 'this-retro' });

    await expect.element(page.getByText('action 1')).toBeInTheDocument();
    await expect.element(page.getByText('action 2')).not.toBeInTheDocument();
    await page.getByTestId('carry-over-more').click();

    await expect.element(page.getByText('action 2')).toBeInTheDocument();
    await expect.element(page.getByTestId('carry-over-more')).not.toBeInTheDocument();
  });
});
