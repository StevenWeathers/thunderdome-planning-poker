import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import ItemFlagClear from './ItemFlagClear.svelte';

const flag = {
  reason: 'Waiting on legal',
  flaggedAt: new Date().toISOString(),
  flaggedBy: 'u1',
  flaggedByName: 'Sam',
};

function setup({ reason = flag.reason, failure = '' } = {}) {
  const xfetch = vi.fn((_: string, _config?: any) => {
    if (failure) {
      return Promise.reject([new Error(), { status: 400, json: () => Promise.resolve({ error: failure }) }]);
    }
    return Promise.resolve({ json: () => Promise.resolve({ data: null }) } as Response);
  });
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  const onChange = vi.fn();
  const onClose = vi.fn();
  render(ItemFlagClear, {
    xfetch,
    notifications,
    projectPrefix: '/api/projects/p1',
    itemId: 'i1',
    flag: { ...flag, reason },
    onChange,
    onClose,
  });

  return { xfetch, notifications, onChange, onClose };
}

const url = '/api/projects/p1/items/i1/flag';
const reasonField = () => page.getByLabelText('Why is the flag being cleared? (optional)');

describe('ItemFlagClear', () => {
  it('is a dialog that says why and by whom the item was flagged', async () => {
    setup();

    await expect.element(page.getByRole('dialog', { name: 'Flagged' })).toBeVisible();
    await expect.element(page.getByTestId('item-flag-reason')).toHaveTextContent('Waiting on legal');
    await expect.element(page.getByRole('dialog')).toHaveTextContent('Flagged by Sam');
    await expect.element(reasonField()).toHaveFocus();
  });

  it('has no reason line for a flag without one', async () => {
    setup({ reason: '' });

    await expect.element(page.getByRole('dialog')).toHaveTextContent('Flagged by Sam');
    expect(page.getByTestId('item-flag-reason').query()).toBeNull();
  });

  it('clears the flag with the reason for it, then closes', async () => {
    const { xfetch, notifications, onChange, onClose } = setup();

    await userEvent.fill(reasonField(), '  Legal agreed ');
    await userEvent.click(page.getByTestId('item-flag-clear'));

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith(url, { method: 'DELETE', body: { reason: 'Legal agreed' } }),
    );
    await vi.waitFor(() => expect(onClose).toHaveBeenCalled());
    expect(onChange).toHaveBeenCalled();
    expect(notifications.success).toHaveBeenCalledWith('Flag cleared.');
  });

  it('does not need a reason for clearing the flag', async () => {
    const { xfetch } = setup();

    expect(reasonField().element().hasAttribute('required')).toBe(false);
    await userEvent.click(page.getByTestId('item-flag-clear'));

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledWith(url, { method: 'DELETE', body: { reason: '' } }));
  });

  it('puts cancel and clear flag side by side, to the right', async () => {
    setup();

    // styles aren't loaded in the test browser, so the row is checked by its markup: one right aligned row, cancel first
    const row = page.getByTestId('item-flag-clear').element().parentElement as HTMLElement;
    expect(row.classList.contains('flex')).toBe(true);
    expect(row.classList.contains('justify-end')).toBe(true);
    expect(Array.from(row.children).map(child => child.getAttribute('data-testid'))).toEqual([
      'item-flag-clear-cancel',
      'item-flag-clear',
    ]);
  });

  it('closes on cancel, leaving the flag', async () => {
    const { xfetch, onClose } = setup();

    await userEvent.fill(reasonField(), 'Maybe');
    await userEvent.click(page.getByTestId('item-flag-clear-cancel'));

    expect(onClose).toHaveBeenCalled();
    expect(xfetch).not.toHaveBeenCalled();
  });

  it('says when the flag could not be cleared, and stays open to try again', async () => {
    const { notifications, onClose } = setup({ failure: 'SOMETHING' });

    await userEvent.click(page.getByTestId('item-flag-clear'));

    await vi.waitFor(() => expect(notifications.danger).toHaveBeenCalledWith("Couldn't clear the flag."));
    expect(onClose).not.toHaveBeenCalled();
    await expect.element(page.getByTestId('item-flag-clear')).toBeEnabled();
  });

  it('says when the reason was refused', async () => {
    const { notifications } = setup({ failure: 'ITEM_FLAG_INVALID' });

    await userEvent.click(page.getByTestId('item-flag-clear'));

    await vi.waitFor(() => expect(notifications.danger).toHaveBeenCalledWith('Give a reason of up to 500 characters.'));
  });
});
