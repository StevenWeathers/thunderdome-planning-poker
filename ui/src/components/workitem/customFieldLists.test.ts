import { afterEach, describe, expect, it } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { vi } from 'vitest';
import ItemFilters, { emptyItemFilters } from './ItemFilters.svelte';
import ItemTable from './ItemTable.svelte';
import ItemTableColumns from './ItemTableColumns.svelte';
import {
  filtersFromAddress,
  filtersOfView,
  sameFilters,
  setFilters,
  withoutUnknownFields,
  writeFiltersToAddress,
} from './itemFilters';
import {
  defaultColumns,
  defaultLayout,
  groupOf,
  layoutFromAddress,
  layoutFromView,
  layoutValues,
  parseColumns,
  withoutUnknownFields as layoutWithoutUnknownFields,
} from './itemTable';
import type { CustomField } from '../../types/workitem';

const id = (n: number) => `0a1b2c3d-4e5f-4a6b-8c7d-9e0f1a2b3c4${n}`;
const field = (n: number, name: string, type: CustomField['type'], options: string[] = []): CustomField => ({
  id: id(n),
  name,
  type,
  options,
  sortOrder: n,
});
const customer = field(1, 'Customer', 'text');
const risk = field(2, 'Risk', 'select', ['Low', 'High']);
const cost = field(3, 'Cost', 'number');
const due = field(4, 'Due', 'date');
const signed = field(5, 'Signed', 'checkbox');
const fields = [customer, risk, cost, due, signed];

afterEach(() => {
  writeFiltersToAddress(emptyItemFilters());
});

describe('custom field filters in the address and views', () => {
  it('reads them from the address with the filters', () => {
    const filters = filtersFromAddress(`?search=a&cf.${id(2).toUpperCase()}=High&cf.nope=x&cf.${id(3)}=`);

    expect(filters).toEqual({ ...emptyItemFilters(), search: 'a', [`cf.${id(2)}`]: 'High' });
  });

  it('writes them to the address, and takes cleared ones out', () => {
    writeFiltersToAddress({ ...emptyItemFilters(), [`cf.${id(2)}`]: 'High' });
    expect(new URLSearchParams(window.location.search).get(`cf.${id(2)}`)).toBe('High');

    writeFiltersToAddress(emptyItemFilters());
    expect(new URLSearchParams(window.location.search).has(`cf.${id(2)}`)).toBe(false);
  });

  it('keeps them in a saved view and compares them', () => {
    const filters = { ...emptyItemFilters(), [`cf.${id(2)}`]: 'High' };

    expect(setFilters(filters)).toEqual({ [`cf.${id(2)}`]: 'High' });
    expect(filtersOfView({ [`cf.${id(2)}`]: 'High', label: 'ui' })).toEqual({ ...filters, label: 'ui' });
    expect(sameFilters({ [`cf.${id(2)}`]: 'High' }, filters)).toBe(true);
    expect(sameFilters({ [`cf.${id(2)}`]: 'Low' }, filters)).toBe(false);
  });

  it('leaves them out of pages that offer only some filters', () => {
    expect(filtersFromAddress(`?cf.${id(2)}=High`, ['label'])).toEqual(emptyItemFilters());
  });

  it('drops those of fields the project lacks', () => {
    const filters = { ...emptyItemFilters(), [`cf.${id(2)}`]: 'High', [`cf.${id(9)}`]: 'x' };

    expect(withoutUnknownFields(filters, [id(2)])).toEqual({ ...emptyItemFilters(), [`cf.${id(2)}`]: 'High' });
  });
});

describe('custom fields in the layout', () => {
  it('is sorted, grouped and shown by a field named in the address', () => {
    const layout = layoutFromAddress(
      `?layout=table&sort=cf.${id(3)}&order=desc&groupBy=cf.${id(2)}&columns=key,cf.${id(3)},title`,
    );

    expect(layout.sort).toBe(`cf.${id(3)}`);
    expect(layout.groupBy).toBe(`cf.${id(2)}`);
    expect(layout.columns).toEqual(['key', 'title', `cf.${id(3)}`]);
  });

  it('is saved and read back with a view', () => {
    const layout = { ...defaultLayout(), layout: 'table' as const, columns: parseColumns(`key,title,cf.${id(1)}`) };

    expect(layoutFromView(layoutValues(layout))).toEqual(layout);
    expect(layoutValues(layout).columns).toBe(`key,title,cf.${id(1)}`);
  });

  it('keeps each field column once', () => {
    expect(parseColumns(`title,cf.${id(1)},cf.${id(1).toUpperCase()}`)).toEqual(['title', `cf.${id(1)}`]);
  });

  it('drops fields the project lacks, or can not group by', () => {
    const layout = {
      ...defaultLayout(),
      layout: 'table' as const,
      sort: `cf.${id(9)}`,
      groupBy: `cf.${id(3)}`,
      columns: ['title', `cf.${id(9)}`, `cf.${id(1)}`] as any,
    };

    const kept = layoutWithoutUnknownFields(layout, fields);

    expect(kept.sort).toBe('');
    expect(kept.groupBy).toBe('');
    expect(kept.columns).toEqual(['title', `cf.${id(1)}`]);
    expect(layoutWithoutUnknownFields({ ...layout, groupBy: `cf.${id(2)}` }, fields).groupBy).toBe(`cf.${id(2)}`);
  });

  it('falls back to the default columns when none are left', () => {
    const kept = layoutWithoutUnknownFields({ ...defaultLayout(), columns: [`cf.${id(9)}`] }, fields);

    expect(kept.columns).toEqual(defaultColumns);
  });

  it('groups items by a choice, or a checkbox', () => {
    const LL = { workItemNone: () => 'None', yes: () => 'Yes', no: () => 'No' };
    const lookups = { types: [], statuses: [], priorities: [] } as any;
    const item = (customFields?: Record<string, unknown>) => ({ customFields }) as any;

    expect(groupOf(item({ [id(2)]: 'High' }), `cf.${id(2)}`, lookups, fields, LL)).toEqual({
      key: 'High',
      label: 'High',
      empty: '',
    });
    expect(groupOf(item(), `cf.${id(2)}`, lookups, fields, LL)).toEqual({ key: '', label: 'None', empty: '' });
    expect(groupOf(item({ [id(5)]: true }), `cf.${id(5)}`, lookups, fields, LL)).toEqual({
      key: 'true',
      label: 'Yes',
      empty: '',
    });
    expect(groupOf(item(), `cf.${id(5)}`, lookups, fields, LL)).toEqual({ key: '', label: 'No', empty: '' });
  });
});

describe('ItemFilters with custom fields', () => {
  const lookups = { types: [], statuses: [], priorities: [] };
  const setup = (filters = emptyItemFilters()) => {
    const onChange = vi.fn();
    render(ItemFilters, { filters, lookups, users: [], customFields: fields, onChange });

    return onChange;
  };

  it('filters by a choice', async () => {
    const onChange = setup();

    await userEvent.selectOptions(page.getByLabelText('Risk', { exact: true }), 'High');

    expect(onChange).toHaveBeenCalledWith({ ...emptyItemFilters(), [`cf.${id(2)}`]: 'High' });
  });

  it('filters by words in a text', async () => {
    const onChange = setup();

    await userEvent.fill(page.getByLabelText('Customer', { exact: true }), ' acme ');
    await userEvent.keyboard('{Tab}');

    expect(onChange).toHaveBeenCalledWith({ ...emptyItemFilters(), [`cf.${id(1)}`]: 'acme' });
  });

  it('filters by a checkbox, on or off', async () => {
    const onChange = setup();

    await userEvent.selectOptions(page.getByLabelText('Signed', { exact: true }), 'false');

    expect(onChange).toHaveBeenCalledWith({ ...emptyItemFilters(), [`cf.${id(5)}`]: 'false' });
  });

  it('filters by a range of numbers, left open at one end', async () => {
    const onChange = setup();

    await userEvent.fill(page.getByLabelText('Cost from'), '5');
    await userEvent.keyboard('{Tab}');

    expect(onChange).toHaveBeenCalledWith({ ...emptyItemFilters(), [`cf.${id(3)}`]: '5..' });
  });

  it('filters by a range of days', async () => {
    const onChange = setup({ ...emptyItemFilters(), [`cf.${id(4)}`]: '2027-01-01..' });

    await expect.element(page.getByLabelText('Due from')).toHaveValue('2027-01-01');
    await userEvent.fill(page.getByLabelText('Due to'), '2027-02-01');
    await userEvent.keyboard('{Tab}');

    expect(onChange).toHaveBeenCalledWith({ ...emptyItemFilters(), [`cf.${id(4)}`]: '2027-01-01..2027-02-01' });
  });

  it('takes a filter out when it is cleared', async () => {
    const onChange = setup({ ...emptyItemFilters(), [`cf.${id(2)}`]: 'High' });

    await userEvent.selectOptions(page.getByLabelText('Risk', { exact: true }), '');

    expect(onChange).toHaveBeenCalledWith(emptyItemFilters());
  });

  it('offers to clear them with the others', async () => {
    const onChange = setup({ ...emptyItemFilters(), [`cf.${id(2)}`]: 'High' });

    await userEvent.click(page.getByTestId('item-filters-clear'));

    expect(onChange).toHaveBeenCalledWith(emptyItemFilters());
  });
});

describe('ItemTable with custom fields', () => {
  const lookups = { types: [], statuses: [], priorities: [] } as any;
  const item = (n: number, customFields: Record<string, unknown>) =>
    ({
      id: `i${n}`,
      projectId: 'p1',
      itemKey: `APP-${n}`,
      title: `Item ${n}`,
      typeId: 't',
      statusId: 's',
      priorityId: null,
      assignees: [],
      labels: [],
      createdAt: '2027-01-02T10:00:00Z',
      updatedAt: '2027-01-03T10:00:00Z',
      customFields,
    }) as any;

  function setup(layout = {}, onSort = vi.fn()) {
    render(ItemTable, {
      items: [item(1, { [id(2)]: 'High', [id(5)]: true }), item(2, { [id(2)]: 'Low' })],
      lookups,
      fields,
      projectId: 'p1',
      layout: { ...defaultLayout(), layout: 'table', columns: ['key', `cf.${id(2)}`, `cf.${id(5)}`], ...layout },
      onSort,
    });

    return onSort;
  }

  it('shows a column for a field, with its values', async () => {
    setup();

    await expect.element(page.getByRole('columnheader', { name: /Risk/ })).toBeVisible();
    await expect.element(page.getByTestId(`item-field-${id(2)}`).first()).toHaveTextContent('High');
    await expect.element(page.getByTestId(`item-field-${id(5)}`)).toHaveTextContent('Yes');
  });

  it('sorts by the field, and says which way', async () => {
    const onSort = setup({ sort: `cf.${id(2)}`, order: 'desc' });

    await expect.element(page.getByRole('columnheader', { name: /Risk/ })).toHaveAttribute('aria-sort', 'descending');
    await userEvent.click(page.getByTestId(`sort-cf.${id(2)}`));
    expect(onSort).toHaveBeenCalledWith(`cf.${id(2)}`);
  });

  it('groups by a choice, naming each group', async () => {
    setup({ groupBy: `cf.${id(2)}` });

    const groups = page.getByTestId('item-group');
    await expect.element(groups.first()).toHaveTextContent('High');
    await expect.element(groups.last()).toHaveTextContent('Low');
  });

  it('leaves out a column of a field the project lacks', async () => {
    setup({ columns: ['key', `cf.${id(9)}`] });

    await expect.element(page.getByRole('columnheader', { name: /Key/ })).toBeVisible();
    expect(page.getByRole('columnheader').elements()).toHaveLength(2);
  });
});

describe('ItemTableColumns with custom fields', () => {
  it('chooses fields as columns after the built in ones', async () => {
    const onSave = vi.fn();
    render(ItemTableColumns, { fields, columns: ['key', 'title'], toggleClose: vi.fn(), onSave });

    await userEvent.click(page.getByTestId(`table-column-cf.${id(3)}`));
    await userEvent.click(page.getByTestId('table-column-status'));
    await userEvent.click(page.getByTestId('table-columns-save'));

    expect(onSave).toHaveBeenCalledWith(['key', 'title', 'status', `cf.${id(3)}`]);
  });
});
