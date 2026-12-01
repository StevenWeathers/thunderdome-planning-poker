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
    onSave: vi.fn(() => Promise.resolve(true)),
    xfetch: xfetch as any,
    notifications: { danger: vi.fn() } as any,
  });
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
