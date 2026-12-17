import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import ItemScheduleField from './ItemScheduleField.svelte';

const choices = [
  { id: 'r1', name: 'v1' },
  { id: 'r2', name: 'v2' },
];

function setup(extra: object = {}) {
  const onChange = vi.fn();
  render(ItemScheduleField, {
    id: 'fieldRelease',
    label: 'Release',
    choices,
    currentId: 'r1',
    currentName: 'v1',
    href: '/projects/p/releases/r1',
    onChange,
    ...extra,
  });

  return { onChange };
}

describe('ItemScheduleField', () => {
  it('reports the choice made', async () => {
    const { onChange } = setup();
    await userEvent.selectOptions(page.getByLabelText('Release'), 'r2');
    expect(onChange).toHaveBeenCalledWith('r2');
  });

  it('links to what the item has', async () => {
    setup();
    await expect.element(page.getByRole('link', { name: 'v1' })).toHaveAttribute('href', '/projects/p/releases/r1');
  });

  it('has no link when the item has none', () => {
    setup({ currentId: '', currentName: '' });
    expect(page.getByRole('link').query()).toBeNull();
  });

  it('is text when read only', async () => {
    setup({ readOnly: true });
    expect(page.getByRole('combobox').query()).toBeNull();
    await expect.element(page.getByText('v1')).toBeVisible();
  });

  it('is disabled with the reason when locked', async () => {
    setup({ lockedReason: 'Locked' });
    const select = page.getByLabelText('Release');
    await expect.element(select).toBeDisabled();
    await expect.element(select).toHaveAttribute('title', 'Locked');
  });
});
