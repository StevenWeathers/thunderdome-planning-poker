import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import ProjectItems from './ProjectItems.svelte';
import { get } from 'svelte/store';
import { user } from '../../stores';
import { pageActions } from '../../components/work/shortcuts';
import { AppConfig } from '../../config';
import {
  clearScheduleFromAddress,
  emptyItemFilters,
  writeFiltersToAddress,
} from '../../components/workitem/itemFilters';
import { defaultLayout, writeLayoutToAddress } from '../../components/workitem/itemTable';
import type { ItemLookup } from '../../types/workitem';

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

const lookups = {
  types: [
    entry({ id: 'epic', name: 'Initiative', hierarchyLevel: 0 }),
    entry({ id: 'story', name: 'Feature' }),
    entry({ id: 'old', name: 'Retired', hidden: true }),
  ],
  statuses: [entry({ id: 'todo', name: 'Ready' }), entry({ id: 'done', name: 'Shipped', category: 'done' })],
  priorities: [entry({ id: 'high', name: 'Soon' })],
};

const item = {
  id: 'item-1',
  projectId: 'p1',
  parentId: null,
  parentKey: '',
  itemKey: 'APP-1',
  title: 'Sign in page',
  typeId: 'story',
  statusId: 'todo',
  priorityId: null,
  storyPoints: '3',
  rank: 'a0',
  assignees: [],
};

function setup(items: any[] = [item]) {
  const responses: Record<string, any> = {
    '/api/projects/p1': { data: { name: 'App' }, meta: { role: 'MEMBER' } },
    '/api/projects/p1/item-options': { data: lookups },
    '/api/projects/p1/assignable-users': { data: [{ id: 'u1', name: 'Sam' }] },
    '/api/projects/p1/item-labels': { data: ['api'] },
    '/api/projects/p1/releases': { data: [] },
    '/api/projects/p1/sprints': { data: [] },
    '/api/projects/p1/item-blockers': { data: { 'item-1': [] } },
    '/api/projects/p1/item-views': { data: [] },
    '/api/projects/p1/custom-fields': {
      data: [
        { id: 'cf1', name: 'Customer', type: 'text', options: [], sortOrder: 0 },
        { id: 'cf2', name: 'Risk', type: 'select', options: ['Low', 'High'], sortOrder: 1 },
      ],
    },
  };
  const xfetch = vi.fn((url: string, config?: any) => {
    let body = responses[url];
    if (url.startsWith('/api/projects/p1/items')) {
      body = config?.method === 'POST' ? { data: item } : { data: items, meta: { count: items.length } };
    }

    return Promise.resolve({ json: () => Promise.resolve(body) } as Response);
  });
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  const router = { route: vi.fn() };
  render(ProjectItems, { xfetch, notifications, router, projectId: 'p1' });

  return { xfetch, notifications, router };
}

describe('ProjectItems', () => {
  beforeEach(() => {
    user.create({ id: 'u1', name: 'Sam', rank: 'REGISTERED' } as any);
    // earlier tests leave their filters in the address
    writeFiltersToAddress(emptyItemFilters());
    clearScheduleFromAddress();
    writeLayoutToAddress(defaultLayout());
  });

  it('keeps the filters in the address, and starts from those it is given', async () => {
    const { xfetch } = setup();
    await expect.element(page.getByTestId('item-row')).toBeVisible();

    await userEvent.selectOptions(page.getByRole('combobox', { name: 'All reporters' }), 'u1');
    expect(xfetch).toHaveBeenLastCalledWith('/api/projects/p1/items?limit=50&offset=0&reporterId=u1');
    expect(new URLSearchParams(window.location.search).get('reporterId')).toBe('u1');

    await userEvent.click(page.getByTestId('item-filters-clear'));
    expect(new URLSearchParams(window.location.search).has('reporterId')).toBe(false);
  });

  it('opens with the filters of a shared address', async () => {
    window.history.replaceState(null, '', `${window.location.pathname}?statusId=done&reporterId=u1`);
    const { xfetch } = setup();

    await expect.element(page.getByTestId('item-row')).toBeVisible();
    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/items?limit=50&offset=0&statusId=done&reporterId=u1');
    await expect.element(page.getByRole('combobox', { name: 'All reporters' })).toHaveValue('u1');
  });

  it('lists the open work of the days the workload page linked to, until cleared', async () => {
    window.history.replaceState(
      null,
      '',
      `${window.location.pathname}?scheduledFrom=2027-03-01&scheduledTo=2027-03-07`,
    );
    const { xfetch } = setup();

    await expect.element(page.getByTestId('item-row')).toBeVisible();
    await expect.element(page.getByTestId('schedule-window')).toHaveTextContent('2027-03-01');
    expect(xfetch).toHaveBeenCalledWith(
      '/api/projects/p1/items?limit=50&offset=0&open=true&scheduledFrom=2027-03-01&scheduledTo=2027-03-07',
    );

    await userEvent.click(page.getByTestId('schedule-window-clear'));
    expect(xfetch).toHaveBeenLastCalledWith('/api/projects/p1/items?limit=50&offset=0');
    expect(page.getByTestId('schedule-window').query()).toBeNull();
    expect(window.location.search).not.toContain('scheduledFrom');
  });

  it('lists the work with no dates', async () => {
    window.history.replaceState(null, '', `${window.location.pathname}?unscheduled=true`);
    const { xfetch } = setup();

    await expect.element(page.getByTestId('item-row')).toBeVisible();
    await expect.element(page.getByTestId('schedule-window')).toBeVisible();
    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/items?limit=50&offset=0&open=true&unscheduled=true');
  });

  it('lists the items with links to them', async () => {
    const { xfetch } = setup();

    await expect.element(page.getByRole('link', { name: 'APP-1 Sign in page' })).toBeVisible();
    await expect.element(page.getByTestId('item-list').getByText('Ready')).toBeVisible();
    await expect.element(page.getByTestId('item-blocked')).toHaveTextContent('Blocked');
    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/items?limit=50&offset=0');
  });

  it('changes the chosen items together', async () => {
    const { xfetch, notifications } = setup([{ ...item, labels: ['old'] }]);
    await userEvent.click(page.getByRole('checkbox', { name: 'Select APP-1' }));
    await userEvent.click(page.getByTestId('bulk-edit'));

    const apply = page.getByTestId('bulk-apply');
    await expect.element(apply).toBeDisabled();
    const dialog = page.getByRole('dialog');
    await userEvent.selectOptions(dialog.getByLabelText('Status'), 'done');
    await userEvent.selectOptions(dialog.getByLabelText('Assignees'), 'Unassigned');
    await userEvent.click(dialog.getByRole('checkbox', { name: 'old' }));
    await userEvent.click(apply);

    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/item-bulk', {
      method: 'PUT',
      body: { itemIds: ['item-1'], statusId: 'done', assigneeIds: [], removeLabels: ['old'] },
    });
    await expect.poll(() => notifications.success.mock.calls.length).toBe(1);
    // the selection starts over
    await expect.poll(() => page.getByTestId('bulk-edit').query()).toBeNull();
  });

  it('flags the chosen items as tech debt and rates them', async () => {
    const { xfetch } = setup();
    await userEvent.click(page.getByRole('checkbox', { name: 'Select APP-1' }));
    await userEvent.click(page.getByTestId('bulk-edit'));

    const dialog = page.getByRole('dialog');
    await userEvent.selectOptions(dialog.getByLabelText('Tech debt', { exact: true }), 'yes');
    await userEvent.selectOptions(dialog.getByLabelText('Impact'), 'high');
    await userEvent.click(page.getByTestId('bulk-apply'));

    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/item-bulk', {
      method: 'PUT',
      body: { itemIds: ['item-1'], techDebt: true, debtImpact: 'high' },
    });
  });

  it('takes the tech debt flag off the chosen items without sending ratings', async () => {
    const { xfetch } = setup();
    await userEvent.click(page.getByRole('checkbox', { name: 'Select APP-1' }));
    await userEvent.click(page.getByTestId('bulk-edit'));

    const dialog = page.getByRole('dialog');
    await userEvent.selectOptions(dialog.getByLabelText('Tech debt', { exact: true }), 'no');
    await userEvent.click(page.getByTestId('bulk-apply'));

    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/item-bulk', {
      method: 'PUT',
      body: { itemIds: ['item-1'], techDebt: false },
    });
  });

  it('changes priority, type, parent, dates, estimate and custom fields of the chosen items', async () => {
    const { xfetch } = setup();
    await userEvent.click(page.getByRole('checkbox', { name: 'Select APP-1' }));
    await userEvent.click(page.getByTestId('bulk-edit'));

    const dialog = page.getByRole('dialog');
    await userEvent.selectOptions(dialog.getByLabelText('Priority'), 'high');
    await userEvent.selectOptions(dialog.getByLabelText('Type'), 'story');
    await userEvent.selectOptions(dialog.getByLabelText('Parent'), 'none');
    await dialog.getByLabelText('Start date').fill('2026-03-01');
    await dialog.getByLabelText('Original estimate (hours)').fill('6.5');
    await dialog.getByLabelText('Customer').fill('Acme');
    await userEvent.selectOptions(dialog.getByLabelText('Risk'), 'High');
    await userEvent.click(page.getByTestId('bulk-apply'));

    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/item-bulk', {
      method: 'PUT',
      body: {
        itemIds: ['item-1'],
        priorityId: 'high',
        typeId: 'story',
        parentId: '',
        startDate: '2026-03-01',
        originalEstimateHours: 6.5,
        customFields: { cf1: 'Acme', cf2: 'High' },
      },
    });
  });

  it('clears dates, the estimate and custom fields when asked to', async () => {
    const { xfetch } = setup();
    await userEvent.click(page.getByRole('checkbox', { name: 'Select APP-1' }));
    await userEvent.click(page.getByTestId('bulk-edit'));

    const dialog = page.getByRole('dialog');
    const clears = dialog.getByRole('checkbox', { name: 'Clear' });
    // start date, end date, estimate and the text field have one each
    await expect.element(clears.nth(3)).toBeVisible();
    await clears.nth(0).click();
    await clears.nth(1).click();
    await clears.nth(2).click();
    await clears.nth(3).click();
    await userEvent.selectOptions(dialog.getByLabelText('Risk'), 'None');
    await userEvent.click(page.getByTestId('bulk-apply'));

    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/item-bulk', {
      method: 'PUT',
      body: {
        itemIds: ['item-1'],
        startDate: '',
        endDate: '',
        originalEstimateHours: 0,
        customFields: { cf1: null, cf2: null },
      },
    });
  });

  it('only offers a parent when the chosen items sit on one level', async () => {
    setup([item, { ...item, id: 'item-2', itemKey: 'APP-2', typeId: 'epic' }]);
    await userEvent.click(page.getByRole('checkbox', { name: 'Select APP-1' }));
    await userEvent.click(page.getByRole('checkbox', { name: 'Select APP-2' }));
    await userEvent.click(page.getByTestId('bulk-edit'));

    const dialog = page.getByRole('dialog');
    expect(dialog.getByRole('option', { name: 'Choose a parent' }).query()).toBeNull();
    await userEvent.selectOptions(dialog.getByLabelText('Type'), 'story');
    await expect.element(dialog.getByRole('option', { name: 'Choose a parent' })).toBeInTheDocument();
  });

  it('archives the chosen items once confirmed', async () => {
    const { xfetch } = setup();
    await userEvent.click(page.getByRole('checkbox', { name: 'Select APP-1' }));
    await userEvent.click(page.getByTestId('bulk-archive'));
    await userEvent.click(page.getByTestId('confirm-confirm'));

    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/item-bulk', {
      method: 'PUT',
      body: { itemIds: ['item-1'], archive: true },
    });
  });

  it('says when there are none', async () => {
    setup([]);

    await expect.element(page.getByText('No work items yet.')).toBeVisible();
  });

  it('filters by status and clears the filters', async () => {
    const { xfetch } = setup();
    await expect.element(page.getByTestId('item-row')).toBeVisible();

    await userEvent.selectOptions(page.getByRole('combobox', { name: 'All statuses' }), 'done');
    expect(xfetch).toHaveBeenLastCalledWith('/api/projects/p1/items?limit=50&offset=0&statusId=done');

    await userEvent.click(page.getByTestId('item-filters-clear'));
    expect(xfetch).toHaveBeenLastCalledWith('/api/projects/p1/items?limit=50&offset=0');
  });

  it.each([
    ['offers', true],
    ['does not offer', false],
  ])('%s images in the description when uploads are set to %s', async (_, enabled) => {
    (AppConfig as any).FeatureProjectImageUploads = enabled;
    setup();
    await expect.element(page.getByTestId('item-row')).toBeVisible();

    await userEvent.click(page.getByTestId('item-create'));

    await expect.element(page.getByRole('button', { name: 'Bold' })).toBeVisible();
    expect(page.getByRole('button', { name: 'Insert image' }).query() !== null).toBe(enabled);
  });

  it('creates an item with a standard type and the first status, without offering hidden entries', async () => {
    const { xfetch } = setup();
    await expect.element(page.getByTestId('item-row')).toBeVisible();

    await userEvent.click(page.getByTestId('item-create'));
    const dialog = page.getByRole('dialog');
    await userEvent.fill(dialog.getByLabelText('Title'), 'Password reset');
    expect(dialog.getByRole('option', { name: 'Retired' }).query()).toBeNull();
    await userEvent.click(dialog.getByLabelText('Sam'));
    await userEvent.click(page.getByTestId('item-save'));

    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/items', {
      method: 'POST',
      body: expect.objectContaining({
        title: 'Password reset',
        typeId: 'story',
        statusId: 'todo',
        priorityId: '',
        assigneeIds: ['u1'],
      }),
    });
  });

  it('offers creating an item to the keyboard shortcut, and can keep the form open for another', async () => {
    const { xfetch, notifications } = setup();
    await expect.element(page.getByTestId('item-row')).toBeVisible();

    // what pressing C runs
    get(pageActions)
      .find(action => action.key === 'c')!
      .run();
    const dialog = page.getByRole('dialog');
    await userEvent.fill(dialog.getByLabelText('Title'), 'First');
    await userEvent.click(page.getByTestId('item-create-another'));
    await userEvent.click(page.getByTestId('item-save'));

    await vi.waitFor(() => expect(notifications.success).toHaveBeenCalled());
    // still open, and empty for the next
    await expect.element(dialog.getByLabelText('Title')).toHaveValue('');
    await userEvent.fill(dialog.getByLabelText('Title'), 'Second');
    await userEvent.click(page.getByTestId('item-create-another'));
    await userEvent.click(page.getByTestId('item-save'));

    await vi.waitFor(() => expect(page.getByRole('dialog').query()).toBeNull());
    const posted = xfetch.mock.calls.filter(([, config]) => config?.method === 'POST');
    expect(posted.map(([, config]) => config.body.title)).toEqual(['First', 'Second']);
  });
  it('exports the chosen items in the format picked', async () => {
    const download = vi.spyOn(URL, 'createObjectURL').mockReturnValue('blob:export');
    const click = vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => {});
    const { xfetch } = setup([item, { ...item, id: 'item-2', itemKey: 'APP-2', archivedAt: '2026-01-02T00:00:00Z' }]);

    await userEvent.click(page.getByRole('checkbox', { name: 'Select all on this page' }));
    await expect.element(page.getByRole('status')).toHaveTextContent('2 selected');
    xfetch.mockImplementationOnce(() => Promise.resolve(new Response('[]')));
    await userEvent.selectOptions(page.getByLabelText('Export format'), 'json');
    await userEvent.click(page.getByTestId('items-export'));

    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/item-export', {
      method: 'POST',
      body: { itemIds: ['item-1', 'item-2'], format: 'json' },
    });
    await vi.waitFor(() => expect(click).toHaveBeenCalled());
    download.mockRestore();
    click.mockRestore();
  });

  it('says when a chosen item is gone', async () => {
    const { xfetch, notifications } = setup();

    await userEvent.click(page.getByRole('checkbox', { name: 'Select APP-1' }));
    xfetch.mockImplementationOnce(() => Promise.reject([new Error(), { status: 404 }]));
    await userEvent.click(page.getByTestId('items-export'));

    await vi.waitFor(() =>
      expect(notifications.danger).toHaveBeenCalledWith(
        'Some chosen items no longer exist. Clear the selection and choose again.',
      ),
    );
  });

  it('shows a table that is sorted and grouped by the server, and keeps that in the address', async () => {
    const { xfetch } = setup();
    await expect.element(page.getByTestId('item-row')).toBeVisible();

    await userEvent.click(page.getByTestId('layout-table'));
    await expect.element(page.getByTestId('item-table')).toBeVisible();
    expect(new URLSearchParams(window.location.search).get('layout')).toBe('table');

    await userEvent.click(page.getByTestId('sort-title'));
    expect(xfetch).toHaveBeenLastCalledWith('/api/projects/p1/items?limit=50&offset=0&sort=title&order=asc');
    await expect.element(page.getByRole('columnheader', { name: /Title/ })).toHaveAttribute('aria-sort', 'ascending');

    await userEvent.click(page.getByTestId('sort-title'));
    expect(xfetch).toHaveBeenLastCalledWith('/api/projects/p1/items?limit=50&offset=0&sort=title&order=desc');

    await userEvent.selectOptions(page.getByTestId('table-group-by'), 'status');
    expect(xfetch).toHaveBeenLastCalledWith(
      '/api/projects/p1/items?limit=50&offset=0&sort=title&order=desc&groupBy=status',
    );
    expect(new URLSearchParams(window.location.search).get('groupBy')).toBe('status');

    await userEvent.click(page.getByTestId('sort-title'));
    expect(new URLSearchParams(window.location.search).has('sort')).toBe(false);
  });

  it('opens as a table when the address says so, and goes back to the ranked list', async () => {
    window.history.replaceState(null, '', `${window.location.pathname}?layout=table&sort=points&order=desc`);
    const { xfetch } = setup();

    await expect.element(page.getByTestId('item-table')).toBeVisible();
    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/items?limit=50&offset=0&sort=points&order=desc'),
    );

    await userEvent.click(page.getByTestId('layout-list'));
    await expect.element(page.getByTestId('item-list')).toBeVisible();
    expect(xfetch).toHaveBeenLastCalledWith('/api/projects/p1/items?limit=50&offset=0');
    expect(new URLSearchParams(window.location.search).has('layout')).toBe(false);
  });

  it('chooses the columns of the table', async () => {
    setup();
    await userEvent.click(page.getByTestId('layout-table'));
    await expect.element(page.getByRole('columnheader', { name: /Priority/ })).toBeVisible();

    await userEvent.click(page.getByTestId('table-columns'));
    await userEvent.click(page.getByTestId('table-column-priority'));
    await userEvent.click(page.getByTestId('table-column-reporter'));
    await userEvent.click(page.getByTestId('table-columns-save'));

    expect(page.getByRole('columnheader', { name: /Priority/ }).query()).toBeNull();
    await expect.element(page.getByRole('columnheader', { name: /Reporter/ })).toBeVisible();
    expect(new URLSearchParams(window.location.search).get('columns')).toContain('reporter');
  });
});
