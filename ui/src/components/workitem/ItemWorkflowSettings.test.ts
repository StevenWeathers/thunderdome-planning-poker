import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { get } from 'svelte/store';
import { describe, expect, it, vi } from 'vitest';
import ItemWorkflowSettings from './ItemWorkflowSettings.svelte';
import { definitionOverrideRequest } from './definitionOverride';
import { canMoveStatus, parseDefinitionUnmet, sendWithDefinitionOverride, workflowErrorMessage } from './itemLookups';
import LL from '../../i18n/i18n-svelte';
import { rememberCustomFields } from './customFields';
import type { CustomField, ItemLookup, ItemLookups, ItemWorkflow } from '../../types/workitem';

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

const severity = {
  id: 'sev',
  name: 'Severity',
  type: 'select',
  options: ['Low'],
  sortOrder: 0,
  createdAt: '',
} as const;

function setup(workflows: ItemWorkflow[], canManage = true, customFields: CustomField[] = []) {
  const xfetch = vi.fn((url: string, config?: any) =>
    Promise.resolve({ json: () => Promise.resolve({ data: config?.method ? {} : workflows }) } as Response),
  );
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  render(ItemWorkflowSettings, {
    xfetch,
    notifications,
    apiPrefix: '/api/teams/1',
    lookups,
    canManage,
    customFields,
  });

  return { xfetch, notifications };
}

describe('ItemWorkflowSettings', () => {
  it('summarizes the saved rules until editing starts', async () => {
    setup([
      {
        typeId: 'story',
        transitions: [{ fromStatusId: 'todo', toStatusId: 'doing' }],
        requirements: [{ statusId: 'done', fields: ['storyPoints'] }],
        inherited: false,
      },
    ]);

    const summary = page.getByTestId('workflow-summary');
    await expect.element(summary.getByText('Todo')).toBeVisible();
    await expect.element(summary).toHaveTextContent('Doing');
    await expect.element(summary).toHaveTextContent('Needs Story points');
    expect(page.getByRole('checkbox').query()).toBeNull();
    expect(page.getByTestId('workflow-save').query()).toBeNull();
  });

  it('lets a status need a custom field, and names it in the summary', async () => {
    const { xfetch } = setup(
      [
        {
          typeId: 'story',
          transitions: [],
          requirements: [{ statusId: 'done', fields: ['cf.sev'] }],
          inherited: false,
        },
      ],
      true,
      [severity],
    );
    await expect.element(page.getByTestId('workflow-summary')).toHaveTextContent('Needs Severity');

    await page.getByTestId('workflow-edit').click();
    const needs = page.getByRole('group', { name: 'Doing: Needs before entering' });
    await needs.getByRole('checkbox', { name: 'Severity' }).click();
    await page.getByTestId('workflow-save').click();

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith(
        '/api/teams/1/item-workflow/story',
        expect.objectContaining({
          method: 'PUT',
          body: expect.objectContaining({
            requirements: [
              { statusId: 'doing', fields: ['cf.sev'] },
              { statusId: 'done', fields: ['cf.sev'] },
            ],
          }),
        }),
      ),
    );
  });

  it('says when a type has no rules', async () => {
    setup([]);

    await expect.element(page.getByTestId('workflow-none')).toBeVisible();
  });

  it('goes back to the summary on cancel, dropping unsaved choices', async () => {
    const { xfetch } = setup([]);
    await page.getByTestId('workflow-edit').click();
    await page.getByRole('group', { name: 'Doing: Can move to' }).getByRole('checkbox', { name: 'Done' }).click();

    await page.getByTestId('workflow-cancel').click();

    await expect.element(page.getByTestId('workflow-none')).toBeVisible();
    expect(xfetch).not.toHaveBeenCalledWith(expect.any(String), expect.objectContaining({ method: 'PUT' }));
    await page.getByTestId('workflow-edit').click();
    await expect
      .element(page.getByRole('group', { name: 'Doing: Can move to' }).getByRole('checkbox', { name: 'Done' }))
      .not.toBeChecked();
  });

  it('shows the saved rules of the chosen type when editing, leaving out hidden statuses', async () => {
    setup([
      {
        typeId: 'story',
        transitions: [{ fromStatusId: 'todo', toStatusId: 'doing' }],
        requirements: [{ statusId: 'done', fields: ['storyPoints'] }],
        inherited: false,
      },
    ]);
    await page.getByTestId('workflow-edit').click();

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
    await page.getByTestId('workflow-edit').click();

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
    await page.getByTestId('workflow-edit').click();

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
    await page.getByTestId('workflow-edit').click();

    await expect.element(page.getByTestId('workflow-clear')).toBeDisabled();
  });

  it('can be read but not changed by those who do not manage', async () => {
    setup([], false);

    await expect.element(page.getByTestId('workflow-none')).toBeVisible();
    expect(page.getByTestId('workflow-edit').query()).toBeNull();
    expect(page.getByRole('checkbox').query()).toBeNull();
  });

  it('tells the person when saving fails', async () => {
    const xfetch = vi.fn((_url: string, config?: any) =>
      config?.method
        ? Promise.reject([new Error(), { status: 400 }])
        : Promise.resolve({ json: () => Promise.resolve({ data: [] }) } as Response),
    );
    const notifications = { success: vi.fn(), danger: vi.fn() } as any;
    render(ItemWorkflowSettings, { xfetch, notifications, apiPrefix: '/api/teams/1', lookups, canManage: true });
    await page.getByTestId('workflow-edit').click();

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
    rememberCustomFields([severity]);
    expect(workflowErrorMessage('ITEM_FIELDS_REQUIRED:assignee,cf.sev,cf.gone', text)).toBe(
      'Fill in Assignees, Severity, Deleted custom field before moving to this status.',
    );
    expect(workflowErrorMessage('ITEM_FIELDS_REQUIRED:acceptanceCriteria', text)).toBe(
      'Meet all acceptance criteria before moving to this status.',
    );
    expect(workflowErrorMessage('ITEM_FIELDS_REQUIRED:assignee,acceptanceCriteria', text)).toBe(
      'Fill in Assignees before moving to this status. Meet all acceptance criteria before moving to this status.',
    );
    expect(workflowErrorMessage('ITEM_INVALID', text)).toBe('');
  });
});

describe('definition of done rules', () => {
  const text = get(LL);

  it('reads the error of a move that leaves criteria unticked', () => {
    expect(parseDefinitionUnmet('ITEM_DEFINITION_UNMET:done:warn:2')).toEqual({ kind: 'done', mode: 'warn', count: 2 });
    expect(parseDefinitionUnmet('ITEM_DEFINITION_UNMET:ready:block:1')).toEqual({
      kind: 'ready',
      mode: 'block',
      count: 1,
    });
    expect(parseDefinitionUnmet('ITEM_INVALID')).toBeNull();
  });

  it('explains what the server refused', () => {
    expect(workflowErrorMessage('ITEM_DEFINITION_UNMET:done:warn:2', text)).toBe(
      "2 definition of done criteria aren't ticked.",
    );
    expect(workflowErrorMessage('ITEM_DEFINITION_UNMET:ready:block:1', text)).toContain('ask a project admin');
  });

  /** answers the question the modal would be asked, counting how often it was */
  function answerWith(goAhead: boolean) {
    definitionOverrideRequest.set(null);
    const asked = vi.fn();
    const stop = definitionOverrideRequest.subscribe(request => {
      if (request) {
        asked();
        request.resolve(goAhead);
      }
    });

    return Object.assign(asked, { stop });
  }

  const refused = (code: string) => [new Error(), { clone: () => ({ json: () => Promise.resolve({ error: code }) }) }];

  it('sends again going past a warning once the person confirms', async () => {
    const confirm = answerWith(true);
    const send = vi
      .fn()
      .mockRejectedValueOnce(refused('ITEM_DEFINITION_UNMET:done:warn:2'))
      .mockResolvedValueOnce('moved');

    await expect(sendWithDefinitionOverride(send, false, text)).resolves.toBe('moved');

    expect(send).toHaveBeenLastCalledWith({ 'X-Definition-Override': 'true' });
    expect(confirm).toHaveBeenCalledOnce();
    confirm.stop();
  });

  it('leaves it be when the person declines', async () => {
    const confirm = answerWith(false);
    const error = refused('ITEM_DEFINITION_UNMET:done:warn:2');
    const send = vi.fn().mockRejectedValue(error);

    await expect(sendWithDefinitionOverride(send, false, text)).rejects.toBe(error);

    expect(send).toHaveBeenCalledOnce();
    confirm.stop();
  });

  it('only lets an admin go past a block', async () => {
    const confirm = answerWith(true);
    const error = refused('ITEM_DEFINITION_UNMET:done:block:2');

    await expect(sendWithDefinitionOverride(vi.fn().mockRejectedValue(error), false, text)).rejects.toBe(error);
    expect(confirm).not.toHaveBeenCalled();

    const send = vi.fn().mockRejectedValueOnce(error).mockResolvedValueOnce('moved');
    await expect(sendWithDefinitionOverride(send, true, text)).resolves.toBe('moved');
    expect(confirm).toHaveBeenCalledOnce();
    confirm.stop();
  });
});
