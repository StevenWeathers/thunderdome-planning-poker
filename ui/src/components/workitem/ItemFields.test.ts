import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import ItemFields from './ItemFields.svelte';

const lookup = (id: string, name: string, extra = {}) => ({
  id,
  name,
  key: id,
  description: '',
  color: 'blue',
  sortOrder: 1,
  category: 'todo',
  hierarchyLevel: 1,
  isGlobal: false,
  inherited: false,
  hidden: false,
  hiddenByParent: false,
  ...extra,
});

const lookups = {
  types: [lookup('t1', 'Story')],
  statuses: [lookup('s1', 'To do')],
  priorities: [],
};

function setup(change: object = {}, readOnly = false) {
  const onSave = vi.fn(() => Promise.resolve(true));
  const xfetch = vi.fn(() => Promise.resolve({ json: () => Promise.resolve({ data: [] }) }));
  render(ItemFields, {
    item: {
      id: 'i1',
      projectId: 'p1',
      itemKey: 'APP-1',
      title: 'Imported',
      typeId: 't1',
      statusId: 's1',
      priorityId: null,
      assignees: [],
      reporter: null,
      labels: [],
      importedReporter: '',
      importedAssignee: '',
      ...change,
    } as any,
    lookups: lookups as any,
    users: [],
    releases: [],
    sprints: [],
    projectId: 'p1',
    projectPrefix: '/api/projects/p1',
    readOnly,
    onSave,
    xfetch: xfetch as any,
    notifications: { danger: vi.fn() } as any,
  });

  return onSave;
}

describe('ItemFields imported names', () => {
  it('says who was named on the issue an item was imported from', async () => {
    setup({ importedReporter: 'Bob Outsider', importedAssignee: 'Carol Elsewhere' });

    await expect
      .element(page.getByTestId('imported-reporter'))
      .toHaveTextContent('Named on the imported issue as: Bob Outsider');
    await expect.element(page.getByTestId('imported-assignee')).toHaveTextContent('Carol Elsewhere');
  });

  it('shows them for an item that can not be changed too', async () => {
    setup({ importedAssignee: 'Carol Elsewhere' }, true);

    await expect.element(page.getByTestId('imported-assignee')).toBeInTheDocument();
  });

  it('shows nothing for an item that was not imported', async () => {
    setup();

    await expect.element(page.getByText('Story points', { exact: false })).toBeInTheDocument();
    expect(page.getByTestId('imported-reporter').query()).toBeNull();
    expect(page.getByTestId('imported-assignee').query()).toBeNull();
  });
});

describe('ItemFields original estimate', () => {
  it('saves the hours typed', async () => {
    const onSave = setup({ originalEstimateHours: 0 });

    const input = page.getByLabelText('Original estimate (hours)');
    await input.fill('6.5');
    (input.element() as HTMLInputElement).blur();

    await vi.waitFor(() => expect(onSave).toHaveBeenCalledWith({ originalEstimateHours: 6.5 }));
  });

  it('clears the estimate when the box is emptied', async () => {
    const onSave = setup({ originalEstimateHours: 4 });

    const input = page.getByLabelText('Original estimate (hours)');
    await input.fill('');
    (input.element() as HTMLInputElement).blur();

    await vi.waitFor(() => expect(onSave).toHaveBeenCalledWith({ originalEstimateHours: 0 }));
  });

  it('only shows the estimate for an item that can not be changed', async () => {
    const onSave = setup({ originalEstimateHours: 2.5 }, true);

    await expect.element(page.getByText('2.5h')).toBeInTheDocument();
    expect(page.getByLabelText('Original estimate (hours)').query()).toBeNull();
    expect(onSave).not.toHaveBeenCalled();
  });
});

describe('ItemFields tech debt', () => {
  it('flags the item as tech debt', async () => {
    const onSave = setup();

    await page.getByRole('checkbox', { name: 'This is tech debt' }).click();

    expect(onSave).toHaveBeenCalledWith({ techDebt: true });
  });

  it('rates the debt once it is flagged', async () => {
    const onSave = setup({ techDebt: true, debtImpact: '', debtEffort: 'low' });

    await expect.element(page.getByTestId('item-debtEffort')).toHaveValue('low');
    await page.getByTestId('item-debtImpact').selectOptions('high');

    expect(onSave).toHaveBeenCalledWith({ debtImpact: 'high' });
  });

  it('offers no ratings for work that is not debt', async () => {
    setup();

    expect(page.getByTestId('item-debtImpact').query()).toBeNull();
  });

  it('says what it is without letting it change when read only', async () => {
    setup({ techDebt: true, debtImpact: 'high', debtEffort: '' }, true);

    await expect.element(page.getByTestId('item-tech-debt')).toHaveTextContent('This is tech debt');
    await expect.element(page.getByTestId('item-tech-debt')).toHaveTextContent('Impact: High');
    expect(page.getByRole('checkbox', { name: 'This is tech debt' }).query()).toBeNull();
  });
});
