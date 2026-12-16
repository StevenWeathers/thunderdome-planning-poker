import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import ItemFilters, { emptyItemFilters } from './ItemFilters.svelte';

const lookups = { types: [], statuses: [], priorities: [] };

describe('ItemFilters', () => {
  it('filters to the flagged items', async () => {
    const onChange = vi.fn();
    render(ItemFilters, { filters: emptyItemFilters(), lookups, users: [], onChange });

    await userEvent.selectOptions(page.getByLabelText('Flag'), 'true');

    expect(onChange).toHaveBeenCalledWith({ ...emptyItemFilters(), flagged: 'true' });
  });

  it('filters to the tech debt', async () => {
    const onChange = vi.fn();
    render(ItemFilters, { filters: emptyItemFilters(), lookups, users: [], onChange });

    await userEvent.selectOptions(page.getByTestId('item-filter-tech-debt'), 'true');

    expect(onChange).toHaveBeenCalledWith({ ...emptyItemFilters(), techDebt: 'true' });
  });

  it('can be left out of the filters offered', async () => {
    render(ItemFilters, {
      filters: emptyItemFilters(),
      lookups,
      users: [],
      fields: ['typeId'],
      onChange: vi.fn(),
    });

    expect(page.getByLabelText('Flag').query()).toBeNull();
  });

  it('offers to clear the flagged filter like the others', async () => {
    const onChange = vi.fn();
    render(ItemFilters, { filters: { ...emptyItemFilters(), flagged: 'true' }, lookups, users: [], onChange });

    await userEvent.click(page.getByTestId('item-filters-clear'));

    expect(onChange).toHaveBeenCalledWith(emptyItemFilters());
  });

  it('filters to the items a person reported', async () => {
    const onChange = vi.fn();
    render(ItemFilters, {
      filters: emptyItemFilters(),
      lookups,
      users: [{ id: 'u1', name: 'Sam' } as any],
      onChange,
    });

    await userEvent.selectOptions(page.getByLabelText('All reporters'), 'u1');

    expect(onChange).toHaveBeenCalledWith({ ...emptyItemFilters(), reporterId: 'u1' });
  });

  it('filters to the children of a parent found by searching, and names a parent from the address', async () => {
    const onChange = vi.fn();
    const parent = { id: 'p1', itemKey: 'APP-1', title: 'Checkout' };
    const xfetch = vi.fn((url: string) =>
      Promise.resolve({
        json: () =>
          Promise.resolve(
            url.endsWith('/item-views')
              ? { data: [] }
              : url.endsWith('/items/p1')
                ? { data: parent }
                : { data: [parent], meta: { count: 1 } },
          ),
      } as Response),
    );
    render(ItemFilters, {
      filters: { ...emptyItemFilters(), parentId: 'p1' },
      lookups,
      users: [],
      projectPrefix: '/api/projects/p1',
      xfetch: xfetch as any,
      notifications: { success: vi.fn(), danger: vi.fn() } as any,
      onChange,
    });

    // the address has its ID, people read its key and title
    await expect.element(page.getByRole('combobox', { name: '' }).first()).toBeVisible();
    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/items/p1'));
    await expect.element(page.getByTestId('item-filter-parent').getByRole('combobox')).toHaveValue('APP-1 Checkout');

    await userEvent.click(page.getByTestId('item-filters-clear'));
    expect(onChange).toHaveBeenCalledWith(emptyItemFilters());
  });

  it('runs the query that was written, and completes names the project has', async () => {
    const onChange = vi.fn();
    render(ItemFilters, {
      filters: emptyItemFilters(),
      lookups: {
        types: [{ id: 't1', name: 'Bug' }],
        statuses: [{ id: 's1', name: 'In review' }],
        priorities: [],
      } as any,
      users: [],
      onChange,
    });

    const box = page.getByTestId('item-filter-query');
    await userEvent.fill(box, 'status = In');
    await userEvent.click(page.getByRole('option', { name: '"In review"' }));
    await userEvent.click(page.getByTestId('item-filter-query-run'));

    expect(onChange).toHaveBeenCalledWith({ ...emptyItemFilters(), query: 'status = "In review"' });
  });

  it('shows where the query went wrong', async () => {
    render(ItemFilters, {
      filters: { ...emptyItemFilters(), query: 'status Done' },
      lookups,
      users: [],
      queryError: 'Expected an operator after status (at position 7)',
      onChange: vi.fn(),
    });

    await expect.element(page.getByTestId('item-query-error')).toHaveTextContent('at position 7');
  });

  it('leaves the query box out of a page that does not offer it', async () => {
    render(ItemFilters, { filters: emptyItemFilters(), lookups, users: [], fields: ['typeId'], onChange: vi.fn() });

    expect(page.getByTestId('item-filter-query').query()).toBeNull();
  });
});
