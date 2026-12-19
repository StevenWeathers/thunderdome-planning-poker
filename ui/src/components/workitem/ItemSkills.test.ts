import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import ItemFields from './ItemFields.svelte';

const lookup = (id: string, name: string) => ({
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
});

const go = { id: 's-go', name: 'Go', category: 'Languages', retired: false };
const sql = { id: 's-sql', name: 'SQL', category: 'Languages', retired: false };
const cobol = { id: 's-cobol', name: 'COBOL', category: '', retired: true };

function setup({ skills = [go], readOnly = false, enabled = true } = {}) {
  const onSave = vi.fn(() => Promise.resolve(true));
  const answers: Record<string, unknown> = {
    'item-labels': [],
    'item-skills': { enabled, skills: enabled ? [go, sql] : [] },
    'skill-holders': [
      { userId: 'ada', skillId: 's-go', learning: false, level: 'expert' },
      { userId: 'bo', skillId: 's-go', learning: true, level: '' },
    ],
  };
  const xfetch = vi.fn((url: string) =>
    Promise.resolve({ json: () => Promise.resolve({ data: answers[url.split('/').pop()!] ?? [] }) }),
  );
  render(ItemFields, {
    item: {
      id: 'i1',
      projectId: 'p1',
      itemKey: 'APP-1',
      title: 'Skilled work',
      typeId: 't1',
      statusId: 's1',
      priorityId: null,
      assignees: [],
      reporter: null,
      labels: [],
      skills,
      importedReporter: '',
      importedAssignee: '',
    } as any,
    lookups: { types: [lookup('t1', 'Story')], statuses: [lookup('s1', 'To do')], priorities: [] } as any,
    users: [
      { id: 'ada', name: 'Ada', avatar: '', gravatarHash: '' },
      { id: 'bo', name: 'Bo', avatar: '', gravatarHash: '' },
      { id: 'cy', name: 'Cy', avatar: '', gravatarHash: '' },
    ] as any,
    releases: [],
    sprints: [],
    projectId: 'p1',
    projectPrefix: '/api/projects/p1',
    readOnly,
    onSave,
    xfetch: xfetch as any,
    notifications: { danger: vi.fn() } as any,
  });

  return { onSave, xfetch };
}

describe('Skills needed on a work item', () => {
  it('adds a catalog skill the item does not have yet', async () => {
    const { onSave } = setup();
    const add = page.getByRole('combobox', { name: 'Skills needed' });

    await expect.element(add).toBeEnabled();
    await userEvent.selectOptions(add, 's-sql');

    expect(onSave).toHaveBeenCalledWith({ skillIds: ['s-go', 's-sql'] });
  });

  it('removes a skill, keeping the rest, and marks a retired one', async () => {
    const { onSave } = setup({ skills: [cobol, go] });

    await expect.element(page.getByTestId('item-skills')).toHaveTextContent('(retired)');
    await page.getByRole('button', { name: 'Remove Go' }).click();

    expect(onSave).toHaveBeenCalledWith({ skillIds: ['s-cobol'] });
  });

  it('shows who has the skills in the assignee list, and lets anyone be chosen', async () => {
    const { onSave } = setup();
    await page.getByTestId('item-assignees').click();

    await expect.element(page.getByRole('checkbox', { name: 'Ada' })).toHaveAccessibleDescription('Go: Expert');
    await expect.element(page.getByRole('checkbox', { name: 'Bo' })).toHaveAccessibleDescription('Go: Want to learn');
    await page.getByRole('checkbox', { name: 'Cy' }).click();
    await userEvent.keyboard('{Escape}');

    expect(onSave).toHaveBeenCalledWith({ assigneeIds: ['cy'] });
  });

  it('reads nothing about holders for an item that needs no skills', async () => {
    const { xfetch } = setup({ skills: [] });

    await expect.element(page.getByRole('combobox', { name: 'Skills needed' })).toBeInTheDocument();
    expect(xfetch).not.toHaveBeenCalledWith('/api/projects/p1/items/i1/skill-holders');
  });

  it('is hidden where the project has no skills to offer', async () => {
    const { xfetch } = setup({ skills: [], enabled: false });

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/item-skills'));
    await expect.element(page.getByTestId('item-skills')).not.toBeInTheDocument();
  });

  it('only lists the skills of an item that can not be changed', async () => {
    setup({ readOnly: true });

    await expect.element(page.getByTestId('item-skills')).toHaveTextContent('Go');
    await expect.element(page.getByRole('combobox', { name: 'Skills needed' })).not.toBeInTheDocument();
    await expect.element(page.getByRole('button', { name: 'Remove Go' })).not.toBeInTheDocument();
  });
});
