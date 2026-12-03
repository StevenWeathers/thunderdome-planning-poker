import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import ItemFlagForm from './ItemFlagForm.svelte';

const flag = {
  reason: 'Waiting on legal',
  flaggedAt: new Date().toISOString(),
  flaggedBy: 'u1',
  flaggedByName: 'Sam',
};

function setup({ flagged = false, failure = '' } = {}) {
  const xfetch = vi.fn((_: string, _config?: any) => {
    if (failure) {
      return Promise.reject([new Error(), { status: 400, json: () => Promise.resolve({ error: failure }) }]);
    }
    return Promise.resolve({ json: () => Promise.resolve({ data: flag }) } as Response);
  });
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  const onChange = vi.fn();
  const onClose = vi.fn();
  render(ItemFlagForm, {
    xfetch,
    notifications,
    projectPrefix: '/api/projects/p1',
    itemId: 'i1',
    flag: flagged ? flag : null,
    onChange,
    onClose,
  });

  return { xfetch, notifications, onChange, onClose };
}

const url = '/api/projects/p1/items/i1/flag';
const reasonField = () => page.getByLabelText('Why does this item need attention? (optional)');

describe('ItemFlagForm', () => {
  it('is a dialog, with the reason ready to be typed but not needed', async () => {
    setup();

    await expect.element(page.getByRole('dialog', { name: 'Flag item' })).toBeVisible();
    await expect.element(reasonField()).toHaveFocus();
    expect(reasonField().element().hasAttribute('required')).toBe(false);
    await expect.element(page.getByTestId('item-flag-save')).toBeEnabled();
  });

  it('flags an item without a reason', async () => {
    const { xfetch, notifications, onChange, onClose } = setup();

    await userEvent.click(page.getByTestId('item-flag-save'));

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledWith(url, { method: 'PUT', body: { reason: '' } }));
    await vi.waitFor(() => expect(onClose).toHaveBeenCalled());
    expect(onChange).toHaveBeenCalled();
    expect(notifications.success).toHaveBeenCalledWith('Item flagged.');
  });

  it('takes the reason off a flag by emptying it', async () => {
    const { xfetch } = setup({ flagged: true });

    await userEvent.clear(reasonField());
    await userEvent.click(page.getByTestId('item-flag-save'));

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledWith(url, { method: 'PUT', body: { reason: '' } }));
  });

  it('flags an item with a reason, then closes', async () => {
    const { xfetch, notifications, onChange, onClose } = setup();

    await userEvent.fill(reasonField(), '  Needs a decision ');
    await userEvent.click(page.getByTestId('item-flag-save'));

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith(url, { method: 'PUT', body: { reason: 'Needs a decision' } }),
    );
    await vi.waitFor(() => expect(onClose).toHaveBeenCalled());
    expect(onChange).toHaveBeenCalled();
    expect(notifications.success).toHaveBeenCalledWith('Item flagged.');
  });

  it('changes the reason, starting from the one it has', async () => {
    const { xfetch } = setup({ flagged: true });

    await expect.element(page.getByRole('dialog', { name: 'Edit reason' })).toBeVisible();
    await expect.element(reasonField()).toHaveValue('Waiting on legal');
    await userEvent.fill(reasonField(), 'Legal said no');
    await userEvent.click(page.getByTestId('item-flag-save'));

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith(url, { method: 'PUT', body: { reason: 'Legal said no' } }),
    );
  });

  it('puts cancel and flag item side by side, to the right', async () => {
    setup();

    // styles aren't loaded in the test browser, so the row is checked by its markup: one right aligned row, cancel first
    const row = page.getByTestId('item-flag-save').element().parentElement as HTMLElement;
    expect(row.classList.contains('flex')).toBe(true);
    expect(row.classList.contains('justify-end')).toBe(true);
    expect(Array.from(row.children).map(child => child.getAttribute('data-testid'))).toEqual([
      'item-flag-cancel',
      'item-flag-save',
    ]);
  });

  it('closes on cancel without flagging', async () => {
    const { xfetch, onClose } = setup();

    await userEvent.fill(reasonField(), 'Maybe');
    await userEvent.click(page.getByTestId('item-flag-cancel'));

    expect(onClose).toHaveBeenCalled();
    expect(xfetch).not.toHaveBeenCalled();
  });

  it('says when the reason was refused, and stays open to be corrected', async () => {
    const { notifications, onClose } = setup({ failure: 'ITEM_FLAG_INVALID' });

    await userEvent.fill(reasonField(), 'x');
    await userEvent.click(page.getByTestId('item-flag-save'));

    await vi.waitFor(() => expect(notifications.danger).toHaveBeenCalledWith('Give a reason of up to 500 characters.'));
    expect(onClose).not.toHaveBeenCalled();
    await expect.element(page.getByTestId('item-flag-save')).toBeEnabled();
  });
});
