import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import ItemDetail from './ItemDetail.svelte';
import { user } from '../../stores';

const item = {
  id: 'item-1',
  projectId: 'p1',
  parentId: null,
  parentKey: '',
  itemKey: 'APP-2',
  title: 'Sign in page',
  description: '',
  typeId: 'story',
  statusId: 'todo',
  priorityId: null,
  storyPoints: '3',
  startDate: '',
  endDate: '',
  createdBy: 'author',
  externalReferenceId: '',
  externalReferenceLink: '',
  assignees: [],
  labels: [],
};

const lookups = {
  types: [{ id: 'story', name: 'story', key: 'story', isGlobal: true, hierarchyLevel: 1 }],
  statuses: [{ id: 'todo', name: 'to_do', key: 'to-do', isGlobal: true, category: 'todo' }],
  priorities: [],
};

function setup({ role = 'MEMBER', failure = false, flagged = false } = {}) {
  const responses: Record<string, any> = {
    '/api/projects/p1': { data: { name: 'App' }, meta: { role } },
    '/api/projects/p1/item-options': { data: lookups },
    '/api/projects/p1/assignable-users': { data: [] },
    '/api/projects/p1/item-labels': { data: [] },
    '/api/projects/p1/releases': { data: [] },
    '/api/projects/p1/sprints': { data: [] },
    '/api/projects/p1/items/item-1': {
      data: flagged
        ? {
            ...item,
            flag: {
              reason: 'Waiting on legal',
              flaggedAt: new Date().toISOString(),
              flaggedBy: 'u1',
              flaggedByName: 'Sam',
            },
          }
        : item,
    },
    '/api/projects/p1/items?parentId=item-1&limit=1000': { data: [], meta: { count: 0 } },
    '/api/projects/p1/items?limit=1000': { data: [] },
    '/api/projects/p1/items/item-1/comments': { data: [] },
    '/api/projects/p1/items/item-1/links': { data: [] },
    '/api/projects/p1/items/item-1/web-links': { data: [] },
    '/api/projects/p1/items/item-1/worklog': { data: { entries: [], totalMinutes: 0, remainingMinutes: null } },
    '/api/projects/p1/items/item-1/attachments': { data: { attachments: [] } },
    '/api/projects/p1/items/item-1/watch': { data: { watching: false } },
    '/api/projects/p1/items/item-1/clone': { data: { ...item, id: 'item-2', itemKey: 'APP-3' } },
  };
  const xfetch = vi.fn((url: string) => {
    if (failure && url.endsWith('/clone')) {
      return Promise.reject([new Error(), { status: 400 }]);
    }
    return Promise.resolve({ json: () => Promise.resolve(responses[url]) } as Response);
  });
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  const onCloned = vi.fn();
  const onChanged = vi.fn();
  render(ItemDetail, {
    projectId: 'p1',
    itemId: 'item-1',
    onDeleted: vi.fn(),
    onCloned,
    onChanged,
    xfetch: xfetch as any,
    notifications,
  });

  return { xfetch, notifications, onCloned, onChanged };
}

beforeEach(() => {
  user.create({ id: 'u1', name: 'Sam', rank: 'REGISTERED' } as any);
});

afterEach(() => {
  user.delete();
});

describe('cloning a work item', () => {
  it('asks the server for a copy named in the language of the person cloning, and hands it over', async () => {
    const { xfetch, notifications, onCloned, onChanged } = setup();

    await userEvent.click(page.getByTestId('item-actions'));
    await userEvent.click(page.getByTestId('item-clone'));

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/items/item-1/clone', {
        method: 'POST',
        body: { title: 'Clone of Sign in page' },
      }),
    );
    await vi.waitFor(() => expect(onCloned).toHaveBeenCalledWith(expect.objectContaining({ id: 'item-2' })));
    expect(onChanged).toHaveBeenCalled();
    expect(notifications.success).toHaveBeenCalledWith('Cloned as APP-3.');
  });

  it('says when it could not be cloned, and stays where it is', async () => {
    const { notifications, onCloned } = setup({ failure: true });

    await userEvent.click(page.getByTestId('item-actions'));
    await userEvent.click(page.getByTestId('item-clone'));

    await vi.waitFor(() => expect(notifications.danger).toHaveBeenCalledWith("Couldn't clone the item."));
    expect(onCloned).not.toHaveBeenCalled();
  });

  it('is not offered to viewers', async () => {
    setup({ role: 'VIEWER' });

    await expect.element(page.getByText('Sign in page').first()).toBeVisible();
    await userEvent.click(page.getByTestId('item-actions'));
    expect(page.getByTestId('item-clone').query()).toBeNull();
  });
});

describe('logging work from the actions menu', () => {
  it('is kept out of the main view, and offered with its shortcut', async () => {
    setup();

    await expect.element(page.getByText('Sign in page').first()).toBeVisible();
    expect(page.getByTestId('item-worklog').query()).toBeNull();

    await userEvent.click(page.getByTestId('item-actions'));
    const action = page.getByTestId('item-log-work-action');
    await expect.element(action).toHaveAttribute('aria-keyshortcuts', 'Q');
    await expect.element(action).toHaveTextContent('Log work');
    await userEvent.click(action);

    await expect.element(page.getByRole('dialog', { name: 'Time tracking' })).toBeVisible();
    await expect.element(page.getByLabelText('Time spent')).toBeVisible();
  });

  it('opens the dialog on the Q key, with the form ready to type in', async () => {
    setup();

    await expect.element(page.getByText('Sign in page').first()).toBeVisible();
    await userEvent.keyboard('q');
    await expect.element(page.getByRole('dialog', { name: 'Time tracking' })).toBeVisible();
    await vi.waitFor(() => expect(document.activeElement?.id).toBe('item-worklog-spent'));

    await userEvent.keyboard('q');
    await expect.element(page.getByLabelText('Time spent')).toHaveValue('q');
  });

  it('closes the dialog with Escape', async () => {
    setup();

    await expect.element(page.getByText('Sign in page').first()).toBeVisible();
    await userEvent.keyboard('q');
    await expect.element(page.getByRole('dialog', { name: 'Time tracking' })).toBeVisible();
    await userEvent.keyboard('{Escape}');

    expect(page.getByRole('dialog', { name: 'Time tracking' }).query()).toBeNull();
  });

  it('only lets viewers read the work logged, without the key', async () => {
    setup({ role: 'VIEWER' });

    await expect.element(page.getByText('Sign in page').first()).toBeVisible();
    await userEvent.keyboard('q');
    expect(page.getByRole('dialog', { name: 'Time tracking' }).query()).toBeNull();

    await userEvent.click(page.getByTestId('item-actions'));
    const action = page.getByTestId('item-log-work-action');
    await expect.element(action).toHaveTextContent('Time tracking');
    expect(action.element().getAttribute('aria-keyshortcuts')).toBeNull();
    await userEvent.click(action);
    await expect.element(page.getByTestId('item-worklog-total')).toBeVisible();
    expect(page.getByLabelText('Time spent').query()).toBeNull();
  });
});

describe('the work log tab', () => {
  it('sits under an Activity heading, next to Comments and History', async () => {
    setup();

    await expect.element(page.getByRole('heading', { name: 'Activity' })).toBeVisible();
    const tabs = page.getByRole('tablist', { name: 'Activity' }).getByRole('tab');
    await expect.element(tabs.nth(0)).toHaveTextContent('Comments');
    await expect.element(tabs.nth(1)).toHaveTextContent('History');
    await expect.element(tabs.nth(2)).toHaveTextContent('Work log');
  });

  it('lists the work logged, and opens the dialog to log more', async () => {
    setup();

    await userEvent.click(page.getByTestId('item-worklog-toggle'));
    await expect.element(page.getByTestId('item-worklog-activity-empty')).toBeVisible();
    await userEvent.click(page.getByTestId('item-worklog-activity-log'));

    await expect.element(page.getByRole('dialog', { name: 'Time tracking' })).toBeVisible();
  });

  it('can be read by viewers, who can not log work', async () => {
    setup({ role: 'VIEWER' });

    await expect.element(page.getByText('Sign in page').first()).toBeVisible();
    await userEvent.click(page.getByTestId('item-worklog-toggle'));
    await expect.element(page.getByTestId('item-worklog-activity-empty')).toBeVisible();
    expect(page.getByTestId('item-worklog-activity-log').query()).toBeNull();
  });
});

describe('flagging an item from the actions menu', () => {
  it('is offered there, not in the item, and opens the form in a dialog', async () => {
    setup();

    await expect.element(page.getByText('Sign in page').first()).toBeVisible();
    expect(page.getByTestId('item-flag-add').query()).toBeNull();
    expect(page.getByTestId('item-flag').query()).toBeNull();

    await userEvent.click(page.getByTestId('item-actions'));
    const action = page.getByTestId('item-flag-action');
    await expect.element(action).toHaveTextContent('Flag item');
    await userEvent.click(action);

    await expect.element(page.getByRole('dialog', { name: 'Flag item' })).toBeVisible();
    await expect.element(page.getByLabelText('Why does this item need attention? (optional)')).toBeVisible();
  });

  it('shows a flagged item as a small icon by the title, not a banner', async () => {
    setup({ flagged: true });

    const icon = page.getByTestId('item-flag');
    await expect.element(icon).toHaveAttribute('aria-label', 'Flagged: Waiting on legal');
    expect(icon.element().textContent?.trim()).toBe('');
    expect(page.getByTestId('item-flag-reason').query()).toBeNull();
  });

  it('offers to change the reason of an item that is flagged from the menu', async () => {
    setup({ flagged: true });

    await expect.element(page.getByTestId('item-flag')).toBeVisible();
    await userEvent.click(page.getByTestId('item-actions'));
    await expect.element(page.getByTestId('item-flag-action')).toHaveTextContent('Edit reason');
    await userEvent.click(page.getByTestId('item-flag-action'));
    await expect
      .element(page.getByLabelText('Why does this item need attention? (optional)'))
      .toHaveValue('Waiting on legal');
    await userEvent.click(page.getByTestId('item-flag-cancel'));
    expect(page.getByTestId('item-flag-form').query()).toBeNull();
  });

  it('clears the flag from the icon, with a reason for it', async () => {
    const { xfetch, notifications, onChanged } = setup({ flagged: true });

    await userEvent.click(page.getByTestId('item-flag'));
    await expect.element(page.getByRole('dialog', { name: 'Flagged' })).toBeVisible();
    await expect.element(page.getByTestId('item-flag-reason')).toHaveTextContent('Waiting on legal');
    await userEvent.fill(page.getByLabelText('Why is the flag being cleared? (optional)'), 'Legal agreed');
    await userEvent.click(page.getByTestId('item-flag-clear'));

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/items/item-1/flag', {
        method: 'DELETE',
        body: { reason: 'Legal agreed' },
      }),
    );
    await vi.waitFor(() => expect(notifications.success).toHaveBeenCalledWith('Flag cleared.'));
    expect(onChanged).toHaveBeenCalled();
    await vi.waitFor(() => expect(page.getByTestId('item-flag-clear-form').query()).toBeNull());
  });

  it('is not offered to viewers, who still see that the item is flagged', async () => {
    setup({ role: 'VIEWER', flagged: true });

    await expect.element(page.getByTestId('item-flag')).toHaveAttribute('aria-label', 'Flagged: Waiting on legal');
    await userEvent.click(page.getByTestId('item-flag'));
    expect(page.getByTestId('item-flag-clear-form').query()).toBeNull();
    await userEvent.click(page.getByTestId('item-actions'));
    expect(page.getByTestId('item-flag-action').query()).toBeNull();
  });

  it('keeps the Q shortcut from logging work while the dialog is open', async () => {
    setup();

    await userEvent.click(page.getByTestId('item-actions'));
    await userEvent.click(page.getByTestId('item-flag-action'));
    await expect.element(page.getByLabelText('Why does this item need attention? (optional)')).toHaveFocus();
    await userEvent.keyboard('q');

    await expect.element(page.getByLabelText('Why does this item need attention? (optional)')).toHaveValue('q');
    expect(page.getByRole('dialog', { name: 'Time tracking' }).query()).toBeNull();
  });
});
