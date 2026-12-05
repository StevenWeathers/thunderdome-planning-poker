import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import ItemForm from './ItemForm.svelte';
import { user } from '../../stores';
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
  types: [entry({ id: 'story', name: 'Feature' }), entry({ id: 'bug', name: 'Defect' })],
  statuses: [entry({ id: 'todo', name: 'Ready' })],
  priorities: [entry({ id: 'high', name: 'Soon' })],
};

const bugTemplate = {
  id: 't1',
  projectId: 'p1',
  name: 'Bug report',
  typeId: 'bug',
  priorityId: 'high',
  titlePrefix: 'Bug: ',
  description: '',
  labels: ['bug'],
  storyPoints: '2',
  subItems: ['Reproduce', 'Fix'],
  createdAt: '',
  updatedAt: '',
};

function setup(templates: unknown[]) {
  user.create({ id: 'u1', name: 'Sam', rank: 'REGISTERED' } as any);
  const xfetch = vi.fn((url: string, _config?: any) => {
    const data = url.endsWith('/item-templates') ? templates : url.endsWith('/item-labels') ? [] : { id: 'new' };
    return Promise.resolve({ json: () => Promise.resolve({ data }) } as Response);
  });
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  render(ItemForm, {
    lookups,
    users: [],
    projectPrefix: '/api/projects/p1',
    toggleClose: vi.fn(),
    handleSaved: vi.fn(),
    xfetch,
    notifications,
  });

  return { xfetch };
}

describe('ItemForm templates', () => {
  it('offers no template picker when the project has none', async () => {
    setup([]);

    await expect.element(page.getByLabelText('Title')).toBeVisible();
    expect(page.getByTestId('item-template').query()).toBeNull();
  });

  it('fills in what a template holds, keeping what was typed, and creates the item from it', async () => {
    const { xfetch } = setup([bugTemplate]);

    await userEvent.fill(page.getByLabelText('Title'), 'Login fails');
    await userEvent.selectOptions(page.getByTestId('item-template'), 't1');

    await expect.element(page.getByLabelText('Title')).toHaveValue('Bug: Login fails');
    await expect.element(page.getByLabelText('Type')).toHaveValue('bug');
    await expect.element(page.getByLabelText('Priority')).toHaveValue('high');
    await expect.element(page.getByLabelText('Story points')).toHaveValue('2');
    await expect.element(page.getByTestId('item-template-sub-items')).toHaveTextContent('Adds 2 sub-items');

    await userEvent.click(page.getByTestId('item-save'));

    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/items', {
      method: 'POST',
      body: expect.objectContaining({
        title: 'Bug: Login fails',
        typeId: 'bug',
        priorityId: 'high',
        storyPoints: '2',
        labels: ['bug'],
        templateId: 't1',
      }),
    });
  });

  it('swaps the prefix when another template is chosen, and sends no template when none is', async () => {
    const other = { ...bugTemplate, id: 't2', name: 'Chore', titlePrefix: 'Chore: ', subItems: [] };
    const { xfetch } = setup([bugTemplate, other]);

    await userEvent.fill(page.getByLabelText('Title'), 'Tidy');
    await userEvent.selectOptions(page.getByTestId('item-template'), 't1');
    await userEvent.selectOptions(page.getByTestId('item-template'), 't2');
    await expect.element(page.getByLabelText('Title')).toHaveValue('Chore: Tidy');
    expect(page.getByTestId('item-template-sub-items').query()).toBeNull();

    await userEvent.selectOptions(page.getByTestId('item-template'), '');
    await userEvent.click(page.getByTestId('item-save'));
    const body = xfetch.mock.calls.find(call => call[1]?.method === 'POST')![1].body;
    expect(body).not.toHaveProperty('templateId');
  });
});
