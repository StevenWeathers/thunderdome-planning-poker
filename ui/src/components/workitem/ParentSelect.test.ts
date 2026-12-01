import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import ParentSelect from './ParentSelect.svelte';

const found = (id: string, title: string) => ({ id, itemKey: `APP-${id}`, title });

function setup(selected: any = null, count = 2) {
  const xfetch = vi.fn((url: string) => {
    const data = url.includes('search=') ? [found('2', 'Billing')] : [found('1', 'Accounts'), found('2', 'Billing')];

    return Promise.resolve({
      json: () => Promise.resolve({ data, meta: { count: url.includes('search=') ? 1 : count } }),
    } as Response);
  });
  const onSelect = vi.fn();
  render(ParentSelect, {
    selected,
    level: 0,
    projectPrefix: '/api/projects/p1',
    id: 'parent',
    onSelect,
    xfetch,
    notifications: { danger: vi.fn() } as any,
  });

  return { xfetch, onSelect, input: page.getByRole('combobox') };
}

describe('ParentSelect', () => {
  it('asks for nothing until opened, then for items one level up', async () => {
    const { xfetch, input } = setup();
    expect(xfetch).not.toHaveBeenCalled();

    await userEvent.click(input);

    await expect.element(page.getByRole('option', { name: 'APP-1 Accounts' })).toBeVisible();
    await expect.element(page.getByRole('option', { name: 'None' })).toBeVisible();
    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/items?level=0&limit=20');
  });

  it('searches the server and chooses what is found', async () => {
    const { xfetch, onSelect, input } = setup();

    await userEvent.fill(input, 'bill');
    await expect.poll(() => xfetch.mock.calls.at(-1)?.[0]).toBe('/api/projects/p1/items?level=0&limit=20&search=bill');
    await userEvent.click(page.getByRole('option', { name: 'APP-2 Billing' }));

    expect(onSelect).toHaveBeenCalledWith(expect.objectContaining({ id: '2' }));
  });

  it('shows the chosen parent and can take it away', async () => {
    const { onSelect, input } = setup(found('1', 'Accounts'));
    await expect.element(input).toHaveValue('APP-1 Accounts');

    await userEvent.click(input);
    await userEvent.click(page.getByRole('option', { name: 'None' }));

    expect(onSelect).toHaveBeenCalledWith(null);
  });

  it('says there are more than it lists', async () => {
    const { input } = setup(null, 50);

    await userEvent.click(input);

    await expect.element(page.getByText('Keep typing to find others.')).toBeVisible();
  });
});
