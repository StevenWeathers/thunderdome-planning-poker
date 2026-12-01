import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import LabelInput from './LabelInput.svelte';
import ReporterSelect from './ReporterSelect.svelte';
import SubItems from './SubItems.svelte';

const respond = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) } as Response);

describe('LabelInput', () => {
  const setup = (labels: string[] = []) => {
    const onChange = vi.fn();
    render(LabelInput, { id: 'labels', labels, suggestions: ['Backend', 'api'], onChange });

    return { onChange, input: page.getByPlaceholder('Add a label') };
  };

  it('adds a label on Enter or comma, writing a known one as the project does', async () => {
    const { onChange, input } = setup();

    await userEvent.fill(input, '  tech   debt ');
    await userEvent.keyboard('{Enter}');
    expect(onChange).toHaveBeenLastCalledWith(['tech debt']);

    await userEvent.fill(input, 'BACKEND');
    await userEvent.keyboard(',');
    expect(onChange).toHaveBeenLastCalledWith(['Backend']);
  });

  it('ignores one already there, and removes', async () => {
    const { onChange, input } = setup(['Backend']);

    await userEvent.fill(input, 'backend');
    await userEvent.keyboard('{Enter}');
    expect(onChange).not.toHaveBeenCalled();

    await userEvent.click(page.getByRole('button', { name: 'Remove label Backend' }));
    expect(onChange).toHaveBeenCalledWith([]);
  });
});

describe('ReporterSelect', () => {
  const people = [
    { id: 'u2', name: 'Alex', avatar: '', gravatarHash: '', pictureUrl: '' },
    { id: 'u3', name: 'Alexis', avatar: '', gravatarHash: '', pictureUrl: '' },
  ];

  const setup = (results = people) => {
    const xfetch = vi.fn((_: string) => respond(results));
    const onSelect = vi.fn();
    render(ReporterSelect, {
      id: 'reporter',
      selected: { id: 'u1', name: 'Sam' },
      projectPrefix: '/api/projects/p1',
      onSelect,
      xfetch,
      notifications: { danger: vi.fn() } as any,
    });

    return { xfetch, onSelect, input: page.getByRole('combobox') };
  };

  it('searches by name and chooses with the keyboard', async () => {
    const { xfetch, onSelect, input } = setup();
    await expect.element(input).toHaveValue('Sam');

    await userEvent.click(input);
    await userEvent.keyboard('al ex');
    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenLastCalledWith('/api/projects/p1/reporter-candidates?search=al+ex'),
    );
    await expect.element(page.getByRole('option', { name: 'Alexis' })).toBeVisible();

    await userEvent.keyboard('{ArrowDown}{Enter}');

    expect(onSelect).toHaveBeenCalledWith(people[1]);
    await expect.element(input).toHaveAttribute('aria-expanded', 'false');
  });

  it('chooses by clicking', async () => {
    const { onSelect, input } = setup();

    await userEvent.click(input);
    await userEvent.click(page.getByRole('option', { name: 'Alex', exact: true }));

    expect(onSelect).toHaveBeenCalledWith(people[0]);
  });

  it('says when no one matches, and closes on Escape keeping the choice', async () => {
    const { onSelect, input } = setup([]);

    await userEvent.click(input);
    await expect.element(page.getByText('No one matches.')).toBeVisible();
    await userEvent.keyboard('{Escape}');

    await expect.element(input).toHaveValue('Sam');
    expect(onSelect).not.toHaveBeenCalled();
  });
});

describe('SubItems', () => {
  const type = (id: string, level: number) => ({ id, name: id, key: id, hierarchyLevel: level, hidden: false });
  const lookups: any = {
    types: [type('epic', 0), type('feature', 1), type('sub', 2)],
    statuses: [
      { id: 'todo', category: 'todo' },
      { id: 'done', category: 'done' },
    ],
    priorities: [],
  };
  const child = (id: string, statusId: string) => ({
    id,
    itemKey: id,
    title: id,
    typeId: 'sub',
    statusId,
    assignees: [],
    labels: [],
  });

  const setup = (typeId: string, children: any[] = []) => {
    const xfetch = vi.fn((_: string, __?: any) => respond({}));
    const onAdded = vi.fn();
    const onAddDetailed = vi.fn();
    render(SubItems, {
      parent: { id: 'parent', typeId } as any,
      children,
      lookups,
      projectId: 'p1',
      projectPrefix: '/api/projects/p1',
      onAdded,
      onAddDetailed,
      xfetch,
      notifications: { danger: vi.fn() } as any,
    });

    return { xfetch, onAdded, onAddDetailed };
  };

  it('quick adds a child one level down', async () => {
    const { xfetch, onAdded } = setup('feature');
    const input = page.getByRole('textbox', { name: 'New child item title' });
    expect(input.query()).toBeNull();

    await userEvent.click(page.getByTestId('item-add-child'));
    await expect.element(input).toHaveFocus();

    await userEvent.fill(input, 'Write the tests');
    await userEvent.keyboard('{Enter}');

    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/items', {
      method: 'POST',
      body: { title: 'Write the tests', typeId: 'sub', parentId: 'parent' },
    });
    await vi.waitFor(() => expect(onAdded).toHaveBeenCalled());
    await expect.element(input).toHaveValue('');
  });

  it('shows how many children are done and offers the full form', async () => {
    const { onAddDetailed } = setup('feature', [child('a', 'done'), child('b', 'todo'), child('c', 'done')]);

    await expect.element(page.getByText('2 of 3 done')).toBeVisible();
    await userEvent.click(page.getByTestId('item-add-child'));
    await userEvent.click(page.getByTestId('item-child-details'));
    expect(onAddDetailed).toHaveBeenCalled();
  });

  it('puts the field away on Escape, without what was typed', async () => {
    setup('feature');
    const input = page.getByRole('textbox', { name: 'New child item title' });

    await userEvent.click(page.getByTestId('item-add-child'));
    await userEvent.fill(input, 'Write the tests');
    await userEvent.keyboard('{Escape}');
    expect(input.query()).toBeNull();

    await userEvent.click(page.getByTestId('item-add-child'));
    await expect.element(input).toHaveValue('');
  });

  it('shows nothing for the lowest level without children', async () => {
    setup('sub');

    expect(page.getByTestId('sub-items').query()).toBeNull();
  });
});
