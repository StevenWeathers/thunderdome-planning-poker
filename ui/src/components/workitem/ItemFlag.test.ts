import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import ItemFlag from './ItemFlag.svelte';
import ItemFlagBadge from './ItemFlagBadge.svelte';

const flag = {
  reason: 'Waiting on legal',
  flaggedAt: new Date().toISOString(),
  flaggedBy: 'u1',
  flaggedByName: 'Sam',
};

function setup({ flagged = true, readOnly = false, failure = '' } = {}) {
  const xfetch = vi.fn((_: string, _config?: any) => {
    if (failure) {
      return Promise.reject([new Error(), { status: 400, json: () => Promise.resolve({ error: failure }) }]);
    }
    return Promise.resolve({ json: () => Promise.resolve({ data: flag }) } as Response);
  });
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  const onChange = vi.fn();
  render(ItemFlag, {
    xfetch,
    notifications,
    projectPrefix: '/api/projects/p1',
    itemId: 'i1',
    flag: flagged ? flag : null,
    readOnly,
    onChange,
  });

  return { xfetch, notifications, onChange };
}

const url = '/api/projects/p1/items/i1/flag';

describe('ItemFlag', () => {
  it('shows the reason and who flagged the item', async () => {
    setup();

    await expect.element(page.getByTestId('item-flag-reason')).toHaveTextContent('Waiting on legal');
    await expect.element(page.getByTestId('item-flag')).toHaveTextContent('Flagged by Sam');
  });

  it('flags an item with a reason', async () => {
    const { xfetch, notifications, onChange } = setup({ flagged: false });

    await userEvent.click(page.getByTestId('item-flag-add'));
    await expect.element(page.getByTestId('item-flag-save')).toBeDisabled();
    await userEvent.fill(page.getByLabelText('Why does this item need attention?'), '  Needs a decision ');
    await userEvent.click(page.getByTestId('item-flag-save'));

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith(url, { method: 'PUT', body: { reason: 'Needs a decision' } }),
    );
    await vi.waitFor(() => expect(onChange).toHaveBeenCalled());
    expect(notifications.success).toHaveBeenCalledWith('Item flagged.');
  });

  it('changes the reason, starting from the one it has', async () => {
    const { xfetch } = setup();

    await userEvent.click(page.getByTestId('item-flag-edit'));
    const field = page.getByLabelText('Why does this item need attention?');
    await expect.element(field).toHaveValue('Waiting on legal');
    await userEvent.fill(field, 'Legal said no');
    await userEvent.click(page.getByTestId('item-flag-save'));

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith(url, { method: 'PUT', body: { reason: 'Legal said no' } }),
    );
  });

  it('leaves the flag as it is when editing is cancelled', async () => {
    const { xfetch } = setup();

    await userEvent.click(page.getByTestId('item-flag-edit'));
    await userEvent.click(page.getByTestId('item-flag-cancel'));

    expect(xfetch).not.toHaveBeenCalled();
    await expect.element(page.getByTestId('item-flag-reason')).toBeVisible();
  });

  it('clears the flag', async () => {
    const { xfetch, notifications, onChange } = setup();

    await userEvent.click(page.getByTestId('item-flag-clear'));

    expect(xfetch).toHaveBeenCalledWith(url, { method: 'DELETE' });
    await vi.waitFor(() => expect(onChange).toHaveBeenCalled());
    expect(notifications.success).toHaveBeenCalledWith('Flag cleared.');
  });

  it('says when the reason was refused', async () => {
    const { notifications } = setup({ flagged: false, failure: 'ITEM_FLAG_INVALID' });

    await userEvent.click(page.getByTestId('item-flag-add'));
    await userEvent.fill(page.getByLabelText('Why does this item need attention?'), 'x');
    await userEvent.click(page.getByTestId('item-flag-save'));

    await vi.waitFor(() => expect(notifications.danger).toHaveBeenCalledWith('Give a reason of up to 500 characters.'));
  });

  it('offers nothing to change on an archived item, but still shows its flag', async () => {
    setup({ readOnly: true });

    await expect.element(page.getByTestId('item-flag-reason')).toBeVisible();
    expect(page.getByTestId('item-flag-edit').query()).toBeNull();
    expect(page.getByTestId('item-flag-clear').query()).toBeNull();
  });

  it('offers nothing to an archived item that has no flag', async () => {
    setup({ flagged: false, readOnly: true });

    expect(page.getByTestId('item-flag-add').query()).toBeNull();
    expect(page.getByTestId('item-flag').query()).toBeNull();
  });
});

describe('ItemFlagBadge', () => {
  it('names the reason for those who hover over it or use a screen reader', async () => {
    render(ItemFlagBadge, { reason: 'Waiting on legal' });

    const badge = page.getByTestId('item-flagged');
    await expect.element(badge).toHaveAttribute('title', 'Waiting on legal');
    await expect.element(badge).toHaveTextContent('Flagged');
    await expect.element(badge).toHaveTextContent('Waiting on legal');
  });
});
