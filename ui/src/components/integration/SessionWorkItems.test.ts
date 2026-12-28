import { beforeEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import Harness from './SessionWorkItemsHarness.test.svelte';
import { AppConfig } from '../../config';
import { user } from '../../stores';
import type { SessionUser } from '../../types/user';

const json = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) });
const failure = (error: string) => Promise.reject([new Error(), { json: () => Promise.resolve({ error }) }]);

const linked = (over: object = {}) => ({
  recordId: 'a1',
  item: {
    id: 'i1',
    projectId: 'p1',
    projectName: 'App',
    itemKey: 'APP-7',
    title: 'Write the runbook',
    status: { name: 'in_progress', key: 'in-progress', isGlobal: true, color: 'blue', category: 'in_progress' },
    archived: false,
    ...over,
  },
});

const restricted = (recordId = 'a1') => ({
  recordId,
  item: {
    id: '',
    projectId: '',
    projectName: '',
    itemKey: 'APP-7',
    title: '',
    status: { name: '', key: '', isGlobal: false, color: '', category: '' },
    archived: false,
    restricted: true,
  },
});

function show(items: object[], answer: () => Promise<unknown> = () => json(linked()), rank = 'REGISTERED') {
  user.create({ id: 'user-1', rank } as SessionUser);
  const xfetch = vi.fn((url: string, config?: any) => {
    if (url === '/api/retros/r1/work-items') return json(items);
    if (url.startsWith('/api/users/user-1/projects'))
      return json([
        { id: 'p1', name: 'App' },
        { id: 'p2', name: 'Web' },
      ]);
    if (config) return answer();
    return json({});
  });
  const notifications = { success: vi.fn(), danger: vi.fn() };

  render(Harness, { xfetch, notifications });

  return { xfetch, notifications };
}

const called = (xfetch: ReturnType<typeof vi.fn>, url: string, method: string) =>
  (xfetch.mock.calls as any[]).find(call => call[0] === url && call[1]?.method === method)?.[1];

beforeEach(() => {
  (AppConfig as any).FeatureProject = true;
  try {
    localStorage.clear();
  } catch {
    // not needed
  }
});

describe('work items made from a retro action item', () => {
  it('show the key as a link to the item, with its status', async () => {
    show([linked()]);

    const link = page.getByTestId('session-work-item-link').first();
    await expect.element(link).toHaveTextContent('APP-7');
    await expect.element(link).toHaveAttribute('href', '/projects/p1/items/i1');
    await expect.element(link).toHaveAttribute('target', '_blank');
    await expect.element(page.getByTestId('session-work-item-status').first()).toHaveTextContent('In progress');
  });

  it('can be shown as the key with a dot for the status, for where there is little room', async () => {
    user.create({ id: 'user-1', rank: 'REGISTERED' } as SessionUser);
    const xfetch = vi.fn(() => json([linked()]));
    render(Harness, { xfetch, notifications: { success: vi.fn(), danger: vi.fn() }, compact: true });

    await expect.element(page.getByTestId('session-work-item-link').first()).toHaveTextContent('APP-7');
    await expect.element(page.getByTestId('session-work-item-status').last()).toHaveAttribute('title', 'In progress');
  });

  it('show only the key where the person cannot open the item', async () => {
    show([restricted()]);

    await expect.element(page.getByTestId('session-work-item').first()).toHaveTextContent('APP-7');
    expect(page.getByTestId('session-work-item-link').query()).toBeNull();
    await expect.element(page.getByText("You can't open this work item.").first()).toBeInTheDocument();
  });

  it('are not read, or shown, where Projects are off', async () => {
    (AppConfig as any).FeatureProject = false;
    const { xfetch } = show([linked()]);

    expect(xfetch).not.toHaveBeenCalledWith('/api/retros/r1/work-items');
    expect(page.getByTestId('session-work-item').query()).toBeNull();
    expect(page.getByTestId('session-work-item-form').query()).toBeNull();
  });

  it('are made in a project the person picks, which is remembered', async () => {
    const { xfetch, notifications } = show([]);

    await userEvent.click(page.getByTestId('session-work-item-new'));
    await userEvent.selectOptions(page.getByLabelText('Project', { exact: true }), 'p2');
    await userEvent.click(page.getByTestId('session-work-item-create'));

    await vi.waitFor(() =>
      expect(called(xfetch, '/api/retros/r1/actions/a1/work-item', 'POST')).toEqual({
        method: 'POST',
        body: { projectId: 'p2' },
      }),
    );
    await vi.waitFor(() => expect(notifications.success).toHaveBeenCalledWith('Work item APP-7 created.'));
    expect(localStorage.getItem('thunderdome.sessionWorkItemProject')).toBe('p2');
  });

  it('report to notifications that arrive after the page does', async () => {
    user.create({ id: 'user-1', rank: 'REGISTERED' } as SessionUser);
    const xfetch = vi.fn((url: string, config?: any) => {
      if (url.startsWith('/api/users/user-1/projects')) return json([{ id: 'p1', name: 'App' }]);
      return json(config ? linked() : []);
    });
    const notifications = { success: vi.fn(), danger: vi.fn() };
    const view = render(Harness, { xfetch, notifications: undefined as never });
    await view.rerender({ notifications });

    await userEvent.click(page.getByTestId('session-work-item-new'));
    await userEvent.click(page.getByTestId('session-work-item-create'));

    await vi.waitFor(() => expect(notifications.success).toHaveBeenCalledWith('Work item APP-7 created.'));
  });

  it('can be flagged as tech debt when made from an action item', async () => {
    const { xfetch } = show([]);

    await userEvent.click(page.getByTestId('session-work-item-new'));
    await userEvent.selectOptions(page.getByLabelText('Project', { exact: true }), 'p2');
    await userEvent.click(page.getByTestId('session-work-item-tech-debt'));
    await userEvent.click(page.getByTestId('session-work-item-create'));

    await vi.waitFor(() =>
      expect(called(xfetch, '/api/retros/r1/actions/a1/work-item', 'POST')).toEqual({
        method: 'POST',
        body: { projectId: 'p2', techDebt: true },
      }),
    );
  });

  it('start with the project that was picked last', async () => {
    localStorage.setItem('thunderdome.sessionWorkItemProject', 'p2');
    show([]);

    await userEvent.click(page.getByTestId('session-work-item-new'));

    await expect.element(page.getByLabelText('Project', { exact: true })).toHaveValue('p2');
  });

  it('say when one was made already', async () => {
    const { notifications } = show([], () => failure('SESSION_WORK_ITEM_EXISTS'));

    await userEvent.click(page.getByTestId('session-work-item-new'));
    await userEvent.selectOptions(page.getByLabelText('Project', { exact: true }), 'p1');
    await userEvent.click(page.getByTestId('session-work-item-create'));

    await vi.waitFor(() =>
      expect(notifications.danger).toHaveBeenCalledWith('A work item was already made from this.'),
    );
  });

  it('can be unlinked, which leaves the item alone', async () => {
    const { xfetch, notifications } = show([linked()], () => json(null));

    await userEvent.click(page.getByTestId('session-work-item-unlink'));

    await vi.waitFor(() => expect(called(xfetch, '/api/retros/r1/actions/a1/work-item', 'DELETE')).toBeDefined());
    await vi.waitFor(() =>
      expect(notifications.success).toHaveBeenCalledWith('Link removed. The work item stays in its project.'),
    );
    expect(page.getByTestId('session-work-item-new').query()).toBeNull();
  });

  it('are not offered to guests', async () => {
    show([], undefined, 'GUEST');

    await vi.waitFor(() => expect(page.getByTestId('session-work-item-form').query()).toBeNull());
  });
});
