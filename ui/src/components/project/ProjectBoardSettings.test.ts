import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';

import ProjectBoardSettings from './ProjectBoardSettings.svelte';

const url = '/api/projects/p1/board-settings';

function setup(hideDoneAfterDays: number) {
  const xfetch = vi.fn((_url: string, _options?: { method?: string; body?: unknown }) =>
    Promise.resolve(new Response(JSON.stringify({ data: { columnMode: 'status', hideDoneAfterDays } }))),
  );
  const notifications = {
    show: vi.fn(),
    success: vi.fn(),
    danger: vi.fn(),
    warning: vi.fn(),
    info: vi.fn(),
    removeToast: vi.fn(),
  };
  render(ProjectBoardSettings, { xfetch, notifications, projectId: 'p1' });

  return { xfetch, notifications };
}

const saved = (hideDoneAfterDays: number) => ({ method: 'PUT', body: { columnMode: 'status', hideDoneAfterDays } });

describe('ProjectBoardSettings', () => {
  it('saves the days, keeping the columns of the board', async () => {
    const { xfetch, notifications } = setup(14);

    await expect.element(page.getByTestId('board-settings-days')).toHaveValue(14);
    await page.getByTestId('board-settings-days').fill('30');
    await page.getByTestId('board-settings-save').click();

    expect(xfetch).toHaveBeenCalledWith(url, saved(30));
    await vi.waitFor(() => expect(notifications.success).toHaveBeenCalled());
  });

  it('saves 0 for never hiding', async () => {
    const { xfetch } = setup(14);

    await page.getByTestId('board-settings-hide-done').click();
    await page.getByTestId('board-settings-save').click();

    expect(xfetch).toHaveBeenCalledWith(url, saved(0));
  });

  it('shows a board that never hides as unchecked', async () => {
    setup(0);

    await expect.element(page.getByTestId('board-settings-hide-done')).not.toBeChecked();
    expect(page.getByTestId('board-settings-days').query()).toBeNull();
  });

  it('does not save more than a year', async () => {
    setup(14);

    await page.getByTestId('board-settings-days').fill('366');

    await expect.element(page.getByTestId('board-settings-save')).toBeDisabled();
  });
});
