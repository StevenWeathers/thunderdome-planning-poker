import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import ItemChecklist from './ItemChecklist.svelte';
import ChecklistBadge from './ChecklistBadge.svelte';

const entry = (id: string, text: string, checked = false, position = 0) => ({
  id,
  itemId: 'i1',
  text,
  checked,
  criterionId: '',
  position,
  createdAt: new Date().toISOString(),
});

const entries = [entry('e1', 'Write', true, 0), entry('e2', 'Review', false, 1), entry('e3', 'Ship', false, 2)];

function setup({ data = entries, readOnly = false, failure = '' } = {}) {
  const xfetch = vi.fn((_: string, config?: any) => {
    if (config?.method && failure) {
      return Promise.reject([new Error(), { status: 409, json: () => Promise.resolve({ error: failure }) }]);
    }

    return Promise.resolve({ json: () => Promise.resolve({ data }) } as Response);
  });
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  const onChange = vi.fn();
  render(ItemChecklist, { xfetch, notifications, projectPrefix: '/api/projects/p1', itemId: 'i1', readOnly, onChange });

  return { xfetch, notifications, onChange };
}

const base = '/api/projects/p1/items/i1/checklist';

describe('ItemChecklist', () => {
  it('lists the entries with how many are done', async () => {
    setup();

    await expect.element(page.getByTestId('checklist-count')).toHaveTextContent('1/3');
    expect(page.getByTestId('checklist-entry').elements()).toHaveLength(3);
    await expect.element(page.getByRole('checkbox', { name: 'Mark Write as done' })).toBeChecked();
    await expect.element(page.getByRole('progressbar')).toHaveAttribute('aria-valuenow', '1');
  });

  it('adds an entry on Enter', async () => {
    const { xfetch, onChange } = setup();

    await userEvent.fill(page.getByPlaceholder('Add an entry, or paste a list'), 'Deploy');
    await userEvent.keyboard('{Enter}');

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledWith(base, { method: 'POST', body: { text: 'Deploy' } }));
    await vi.waitFor(() => expect(onChange).toHaveBeenCalled());
  });

  it('checks an entry at once and tells the server', async () => {
    const { xfetch } = setup();

    await userEvent.click(page.getByRole('checkbox', { name: 'Mark Review as done' }));

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith(`${base}/e2`, { method: 'PUT', body: { checked: true } }),
    );
  });

  it('moves an entry with the buttons', async () => {
    const { xfetch } = setup();

    await userEvent.click(page.getByRole('button', { name: 'Move Ship up' }));

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledWith(`${base}/e3`, { method: 'PUT', body: { position: 1 } }));
    await expect.element(page.getByRole('button', { name: 'Move Write up' })).toBeDisabled();
  });

  it('removes an entry', async () => {
    const { xfetch } = setup();

    await userEvent.click(page.getByRole('button', { name: 'Remove Review' }));

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledWith(`${base}/e2`, { method: 'DELETE' }));
  });

  it('turns an entry into a sub-item', async () => {
    const { xfetch, notifications } = setup();

    await userEvent.click(page.getByRole('button', { name: 'Make Review a sub-item' }));

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledWith(`${base}/e2/convert`, { method: 'POST' }));
    await vi.waitFor(() => expect(notifications.success).toHaveBeenCalledWith('Sub-item created'));
  });

  it('says why a change was refused', async () => {
    const { notifications } = setup({ failure: 'CHECKLIST_NO_SUB_ITEM_TYPE' });

    await userEvent.click(page.getByRole('button', { name: 'Make Review a sub-item' }));

    await vi.waitFor(() => expect(notifications.danger).toHaveBeenCalledWith("This type of item can't have sub-items"));
  });

  it('is only read when the item is archived or the person a viewer', async () => {
    setup({ readOnly: true });

    await expect.element(page.getByTestId('checklist-count')).toHaveTextContent('1/3');
    await expect.element(page.getByRole('checkbox', { name: 'Mark Review as done' })).toBeDisabled();
    expect(page.getByPlaceholder('Add an entry, or paste a list').query()).toBeNull();
    expect(page.getByRole('button', { name: 'Remove Review' }).query()).toBeNull();
  });

  it('is left out of a read only item that has none', async () => {
    setup({ data: [], readOnly: true });

    await vi.waitFor(() => expect(page.getByTestId('item-checklist').query()).toBeNull());
  });
});

describe('ChecklistBadge', () => {
  it('shows done and total, and nothing without a checklist', async () => {
    render(ChecklistBadge, { done: 3, total: 5 });
    await expect.element(page.getByTestId('item-checklist-progress')).toHaveTextContent('3/5');
  });

  it('is left out with no entries', async () => {
    render(ChecklistBadge, { done: 0, total: 0 });
    expect(page.getByTestId('item-checklist-progress').query()).toBeNull();
  });
});

describe('ItemChecklist entries from a definition', () => {
  it("can be ticked but not edited or removed, as the project's settings change them", async () => {
    setup({ data: [{ ...entry('e1', 'Tests pass'), criterionId: 'c1' }, entry('e2', 'Own step', false, 1)] });

    await expect.element(page.getByTestId('checklist-definition-entry')).toBeDisabled();
    await expect.element(page.getByRole('checkbox', { name: 'Mark Tests pass as done' })).toBeEnabled();
    expect(page.getByRole('button', { name: 'Remove Tests pass' }).query()).toBeNull();
    expect(page.getByRole('button', { name: 'Remove Own step' }).query()).not.toBeNull();
  });
});
