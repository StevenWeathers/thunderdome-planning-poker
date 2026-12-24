import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import ItemMove from './ItemMove.svelte';
import { user } from '../../stores';

const item = { id: 'item-1', projectId: 'p1', itemKey: 'APP-2', title: 'Sign in page' } as any;

const entry = (id: string, key: string, extra = {}) => ({
  id,
  name: key,
  key,
  isGlobal: false,
  hierarchyLevel: 1,
  hidden: false,
  ...extra,
});

const preview = {
  count: 2,
  canCreate: true,
  types: [
    { ...entry('t-spike', 'research'), count: 2, suggestedId: '' },
    { ...entry('t-task', 'task'), count: 1, suggestedId: 'x-task' },
  ],
  statuses: [{ ...entry('s-todo', 'to-do'), count: 2, suggestedId: 'x-todo' }],
  priorities: [{ ...entry('p-high', 'high'), count: 1, suggestedId: '' }],
  target: {
    types: [entry('x-task', 'Task'), entry('x-bug', 'Bug')],
    statuses: [entry('x-todo', 'To do')],
    priorities: [entry('x-low', 'Low')],
  },
};

function setup({ previewFailure = '', moveFailure = '' } = {}) {
  const rejection = (code: string) =>
    Promise.reject([new Error(), { status: 403, json: () => Promise.resolve({ error: code }) }]);
  const xfetch = vi.fn((url: string, options?: any) => {
    if (url.startsWith('/api/users/u1/projects')) {
      return Promise.resolve({
        json: () =>
          Promise.resolve({
            data: [
              { id: 'p1', name: 'App', projectKey: 'APP' },
              { id: 'p2', name: 'Web', projectKey: 'WEB' },
            ],
          }),
      } as Response);
    }
    if (url.includes('/move-preview')) {
      return previewFailure
        ? rejection(previewFailure)
        : Promise.resolve({ json: () => Promise.resolve({ data: preview }) } as Response);
    }
    if (options?.method === 'PUT') {
      return moveFailure
        ? rejection(moveFailure)
        : Promise.resolve({
            json: () => Promise.resolve({ data: { ...item, id: 'item-1', itemKey: 'WEB-7' } }),
          } as Response);
    }
    return Promise.reject(new Error(url));
  });
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  const onMoved = vi.fn();
  render(ItemMove, {
    projectId: 'p1',
    item,
    xfetch: xfetch as any,
    notifications,
    onMoved,
    toggleClose: vi.fn(),
  });

  return { xfetch, notifications, onMoved };
}

beforeEach(() => {
  user.create({ id: 'u1', name: 'Sam', rank: 'REGISTERED' } as any);
});

afterEach(() => {
  user.delete();
});

describe('moving a work item to another project', () => {
  it('offers the other projects, and what the target has in place of what the items use', async () => {
    const { xfetch } = setup();

    const select = page.getByTestId('item-move-target');
    await expect.element(select).toBeVisible();
    await userEvent.selectOptions(select, 'p2');

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/items/item-1/move-preview?targetProjectId=p2'),
    );
    await expect.element(page.getByTestId('item-move-summary')).toBeVisible();
    // the project the item is in isn't offered
    expect(page.getByRole('option', { name: 'App (APP)' }).query()).toBeNull();
    // a type with no match waits for a choice
    await expect.element(page.getByTestId('item-move-submit')).toBeDisabled();
  });

  it('moves with the choices made, and hands over the moved item', async () => {
    const { xfetch, notifications, onMoved } = setup();

    await userEvent.selectOptions(page.getByTestId('item-move-target'), 'p2');
    await expect.element(page.getByTestId('item-move-types-t-spike')).toBeVisible();
    await userEvent.selectOptions(page.getByTestId('item-move-types-t-spike'), 'x-bug');
    await expect.element(page.getByTestId('item-move-submit')).toBeEnabled();
    await userEvent.click(page.getByTestId('item-move-submit'));

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/items/item-1/project', {
        method: 'PUT',
        body: {
          targetProjectId: 'p2',
          types: { 't-spike': { id: 'x-bug', create: false }, 't-task': { id: 'x-task', create: false } },
          statuses: { 's-todo': { id: 'x-todo', create: false } },
          priorities: { 'p-high': { id: '', create: false } },
        },
      }),
    );
    await vi.waitFor(() => expect(onMoved).toHaveBeenCalledWith(expect.objectContaining({ itemKey: 'WEB-7' })));
    expect(notifications.success).toHaveBeenCalledWith('Moved as WEB-7.');
  });

  it('can ask for a copy of an entry the target lacks', async () => {
    const { xfetch } = setup();

    await userEvent.selectOptions(page.getByTestId('item-move-target'), 'p2');
    await expect.element(page.getByTestId('item-move-types-t-spike')).toBeVisible();
    await userEvent.selectOptions(page.getByTestId('item-move-types-t-spike'), '__create__');
    await userEvent.click(page.getByTestId('item-move-submit'));

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith(
        '/api/projects/p1/items/item-1/project',
        expect.objectContaining({
          body: expect.objectContaining({ types: expect.objectContaining({ 't-spike': { id: '', create: true } }) }),
        }),
      ),
    );
  });

  it('says a subscription is needed', async () => {
    setup({ previewFailure: 'ORGANIZATION_OR_TEAM_SUBSCRIPTION_REQUIRED' });

    await userEvent.selectOptions(page.getByTestId('item-move-target'), 'p2');

    await expect.element(page.getByTestId('item-move-subscription')).toBeVisible();
    expect(page.getByTestId('item-move-summary').query()).toBeNull();
  });

  it('says when the move failed, and stays open', async () => {
    const { notifications, onMoved } = setup({ moveFailure: 'ITEM_MOVE_INVALID' });

    await userEvent.selectOptions(page.getByTestId('item-move-target'), 'p2');
    await expect.element(page.getByTestId('item-move-types-t-spike')).toBeVisible();
    await userEvent.selectOptions(page.getByTestId('item-move-types-t-spike'), 'x-bug');
    await userEvent.click(page.getByTestId('item-move-submit'));

    await vi.waitFor(() =>
      expect(notifications.danger).toHaveBeenCalledWith("The item can't be moved with these choices."),
    );
    expect(onMoved).not.toHaveBeenCalled();
  });
});

describe('cloning a work item to another project', () => {
  it('offers only projects that can be written to, says who is left off and posts the clone', async () => {
    const answer = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) } as Response);
    const xfetch = vi.fn((url: string, options?: any) => {
      if (url === '/api/projects/p1/transfer-targets') return answer([{ id: 'p2', name: 'Web', projectKey: 'WEB' }]);
      if (url.includes('/clone-preview')) {
        return answer({
          ...preview,
          count: 1,
          statuses: [],
          types: [preview.types[1]],
          droppedAssignees: ['Ana'],
        });
      }
      if (options?.method === 'POST') return answer({ id: 'copy', projectId: 'p2', itemKey: 'WEB-8' });
      return Promise.reject(new Error(url));
    });
    const onMoved = vi.fn();
    render(ItemMove, {
      projectId: 'p1',
      item,
      mode: 'clone',
      xfetch: xfetch as any,
      notifications: { success: vi.fn(), danger: vi.fn() } as any,
      onMoved,
      toggleClose: vi.fn(),
    });

    await userEvent.selectOptions(page.getByTestId('item-move-target'), 'p2');
    await expect.element(page.getByTestId('item-clone-dropped-assignees')).toHaveTextContent('Ana');
    await page.getByTestId('item-move-submit').click();

    await vi.waitFor(() => expect(onMoved).toHaveBeenCalled());
    expect(xfetch).toHaveBeenLastCalledWith('/api/projects/p1/items/item-1/clone', {
      method: 'POST',
      body: {
        targetProjectId: 'p2',
        title: 'Clone of Sign in page',
        types: { 't-task': { id: 'x-task', create: false } },
        statuses: {},
        priorities: { 'p-high': { id: '', create: false } },
      },
    });
  });
});
