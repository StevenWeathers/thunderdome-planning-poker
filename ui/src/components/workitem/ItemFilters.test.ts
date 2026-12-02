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
});
