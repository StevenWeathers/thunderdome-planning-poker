import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import ProjectWatchButton from './ProjectWatchButton.svelte';

const url = '/api/projects/p1/watch';

function setup({ watching = false, failChange = false } = {}) {
  const xfetch = vi.fn((_: string, config?: any) => {
    if (config && failChange) {
      return Promise.reject([new Error(), { status: 500 }]);
    }

    return Promise.resolve({ json: () => Promise.resolve({ data: { watching } }) } as Response);
  });
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  render(ProjectWatchButton, { xfetch, notifications, projectId: 'p1' });

  return { xfetch, notifications, button: page.getByTestId('project-watch') };
}

describe('ProjectWatchButton', () => {
  it('starts and stops following the updates', async () => {
    const { xfetch, notifications, button } = setup();

    await expect.element(button).toHaveTextContent('Follow updates');
    await userEvent.click(button);
    expect(xfetch).toHaveBeenCalledWith(url, { method: 'PUT' });
    await expect.element(button).toHaveTextContent('Stop following');
    expect(notifications.success).toHaveBeenCalledWith(
      'You will be notified of the status updates posted on this project.',
    );

    await userEvent.click(button);
    expect(xfetch).toHaveBeenCalledWith(url, { method: 'DELETE' });
    await expect.element(button).toHaveTextContent('Follow updates');
  });

  it('says when a change fails and shows how it still is', async () => {
    const { notifications, button } = setup({ watching: true, failChange: true });

    await userEvent.click(button);

    await vi.waitFor(() => expect(notifications.danger).toHaveBeenCalledWith('Failed to load or change following.'));
    await expect.element(button).toHaveTextContent('Stop following');
  });
});
