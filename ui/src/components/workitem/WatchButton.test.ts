import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import WatchButton from './WatchButton.svelte';

const url = '/api/projects/p1/items/i1/watch';

function setup({ watching = false, failChange = false } = {}) {
  const xfetch = vi.fn((_: string, config?: any) => {
    if (config && failChange) {
      return Promise.reject([new Error(), { status: 500 }]);
    }

    return Promise.resolve({ json: () => Promise.resolve({ data: { watching } }) } as Response);
  });
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  render(WatchButton, { xfetch, notifications, projectPrefix: '/api/projects/p1', itemId: 'i1' });

  return { xfetch, notifications, button: page.getByTestId('item-watch') };
}

describe('WatchButton', () => {
  it('starts and stops watching', async () => {
    const { xfetch, button } = setup();

    await expect.element(button).toHaveTextContent('Watch');
    await userEvent.click(button);
    expect(xfetch).toHaveBeenCalledWith(url, { method: 'PUT' });
    await expect.element(button).toHaveTextContent('Stop watching');

    await userEvent.click(button);
    expect(xfetch).toHaveBeenCalledWith(url, { method: 'DELETE' });
    await expect.element(button).not.toHaveTextContent('Stop watching');
  });

  it('says when a change fails and shows how it still is', async () => {
    const { notifications, button } = setup({ watching: true, failChange: true });

    await userEvent.click(button);

    await vi.waitFor(() => expect(notifications.danger).toHaveBeenCalled());
    await expect.element(button).toHaveTextContent('Stop watching');
  });
});
