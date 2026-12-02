import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { get } from 'svelte/store';
import { describe, expect, it, vi } from 'vitest';
import ItemWorkflowSettings from './ItemWorkflowSettings.svelte';
import { canMoveStatus, workflowErrorMessage } from './itemLookups';
import LL from '../../i18n/i18n-svelte';
import type { ItemLookup, ItemLookups, ItemWorkflow } from '../../types/workitem';

function entry(overrides: Partial<ItemLookup>): ItemLookup {
  return {
    id: 'id',
    name: 'name',
    key: 'key',
    description: '',
    color: '',
    sortOrder: 10,
    category: '',
    hierarchyLevel: 1,
    isGlobal: false,
    inherited: false,
    hidden: false,
    hiddenByParent: false,
    ...overrides,
  };
}

const lookups: ItemLookups = {
  types: [entry({ id: 'story', name: 'Story', key: 'story' })],
  statuses: [
    entry({ id: 'todo', name: 'Todo', category: 'todo' }),
    entry({ id: 'doing', name: 'Doing', category: 'in_progress' }),
    entry({ id: 'done', name: 'Done', category: 'done' }),
    entry({ id: 'gone', name: 'Retired', category: 'todo', hidden: true }),
  ],
  priorities: [],
};

function setup(workflows: ItemWorkflow[], canManage = true) {
  const xfetch = vi.fn((url: string, config?: any) =>
    Promise.resolve({ json: () => Promise.resolve({ data: config?.method ? {} : workflows }) } as Response),
  );
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  render(ItemWorkflowSettings, { xfetch, notifications, apiPrefix: '/api/teams/1', lookups, canManage });

  return { xfetch, notifications };
}

describe('ItemWorkflowSettings', () => {
  it('shows the saved rules of the chosen type, leaving out hidden statuses', async () => {
    setup([
      {
        typeId: 'story',
        transitions: [{ fromStatusId: 'todo', toStatusId: 'doing' }],
        requirements: [{ statusId: 'done', fields: ['storyPoints'] }],
        inherited: false,
      },
    ]);

    const todo = page.getByRole('group', { name: 'Todo: Can move to' });
    await expect.element(todo.getByRole('checkbox', { name: 'Doing' })).toBeChecked();
    await expect.element(todo.getByRole('checkbox', { name: 'Done' })).not.toBeChecked();
    const done = page.getByRole('group', { name: 'Done: Needs before entering' });
    await expect.element(done.getByRole('checkbox', { name: 'Story points' })).toBeChecked();
    await expect.element(done.getByRole('checkbox', { name: 'Assignees' })).not.toBeChecked();
    expect(page.getByText('Retired').query()).toBeNull();
  });

  it('saves what was chosen', async () => {
    const { xfetch, notifications } = setup([]);

    await page.getByRole('group', { name: 'Doing: Can move to' }).getByRole('checkbox', { name: 'Done' }).click();
    await page
      .getByRole('group', { name: 'Done: Needs before entering' })
      .getByRole('checkbox', { name: 'Assignees' })
      .click();
    await page.getByTestId('workflow-save').click();

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/teams/1/item-workflow/story', {
        method: 'PUT',
        body: {
          transitions: [{ fromStatusId: 'doing', toStatusId: 'done' }],
          requirements: [{ statusId: 'done', fields: ['assignee'] }],
        },
      }),
    );
    await vi.waitFor(() => expect(notifications.success).toHaveBeenCalled());
  });

  it('removes the rules', async () => {
    const { xfetch } = setup([
      {
        typeId: 'story',
        transitions: [{ fromStatusId: 'todo', toStatusId: 'doing' }],
        requirements: [],
        inherited: false,
      },
    ]);

    await page.getByTestId('workflow-clear').click();

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/teams/1/item-workflow/story', {
        method: 'PUT',
        body: { transitions: [], requirements: [] },
      }),
    );
  });

  it("says when the rules are a parent's", async () => {
    setup([
      { typeId: 'story', transitions: [], requirements: [{ statusId: 'done', fields: ['labels'] }], inherited: true },
    ]);

    await expect.element(page.getByTestId('workflow-inherited')).toBeVisible();
    await expect.element(page.getByTestId('workflow-clear')).toBeDisabled();
  });

  it('can be read but not changed by those who do not manage', async () => {
    setup([], false);

    await expect.element(page.getByRole('group', { name: 'Todo: Can move to' })).toBeVisible();
    expect(page.getByTestId('workflow-save').query()).toBeNull();
    await expect
      .element(page.getByRole('group', { name: 'Todo: Can move to' }).getByRole('checkbox', { name: 'Done' }))
      .toBeDisabled();
  });

  it('tells the person when saving fails', async () => {
    const xfetch = vi.fn((_url: string, config?: any) =>
      config?.method
        ? Promise.reject([new Error(), { status: 400 }])
        : Promise.resolve({ json: () => Promise.resolve({ data: [] }) } as Response),
    );
    const notifications = { success: vi.fn(), danger: vi.fn() } as any;
    render(ItemWorkflowSettings, { xfetch, notifications, apiPrefix: '/api/teams/1', lookups, canManage: true });

    await page.getByTestId('workflow-save').click();

    await vi.waitFor(() => expect(notifications.danger).toHaveBeenCalledWith("Couldn't save the workflow."));
  });
});

describe('workflow helpers', () => {
  const workflows: ItemWorkflow[] = [
    {
      typeId: 'story',
      transitions: [
        { fromStatusId: 'todo', toStatusId: 'doing' },
        { fromStatusId: 'doing', toStatusId: 'done' },
      ],
      requirements: [],
      inherited: false,
    },
  ];

  it('offers only the statuses a workflow leads to', () => {
    expect(canMoveStatus(workflows, 'story', 'todo', 'doing')).toBe(true);
    expect(canMoveStatus(workflows, 'story', 'todo', 'done')).toBe(false);
  });

  it('offers every status where there are no rules', () => {
    expect(canMoveStatus(workflows, 'bug', 'todo', 'done')).toBe(true);
    expect(canMoveStatus(workflows, 'story', 'done', 'todo')).toBe(true);
    expect(canMoveStatus([], 'story', 'todo', 'done')).toBe(true);
    expect(canMoveStatus(workflows, 'story', 'todo', 'todo')).toBe(true);
    expect(canMoveStatus(workflows, 'story', null, 'done')).toBe(true);
  });

  it('explains what the server refused', () => {
    const text = get(LL);

    expect(workflowErrorMessage('ITEM_TRANSITION_NOT_ALLOWED', text)).toBe(
      "The workflow doesn't let this work item move to that status.",
    );
    expect(workflowErrorMessage('ITEM_FIELDS_REQUIRED:assignee,storyPoints', text)).toBe(
      'Fill in Assignees, Story points before moving to this status.',
    );
    expect(workflowErrorMessage('ITEM_INVALID', text)).toBe('');
  });
});
