import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';

import ProjectBoardSettings from './ProjectBoardSettings.svelte';

const url = '/api/projects/p1/board-settings';

const statuses = [
  { id: 'later', name: 'Someday', category: 'todo' },
  { id: 'next', name: 'Next up', category: 'todo' },
  { id: 'doing', name: 'Doing', category: 'in_progress' },
];

function setup(hideDoneAfterDays: number, backlogStatusIds: string[] = []) {
  const xfetch = vi.fn((requested: string, _options?: { method?: string; body?: unknown }) => {
    const data = requested.endsWith('/item-options')
      ? { statuses }
      : { columnMode: 'status', hideDoneAfterDays, backlogStatusIds };

    return Promise.resolve(new Response(JSON.stringify({ data })));
  });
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

const saved = (hideDoneAfterDays: number, backlogStatusIds: string[] = []) => ({
  method: 'PUT',
  body: { columnMode: 'status', hideDoneAfterDays, backlogStatusIds },
});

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

  it('saves the To do statuses chosen for the backlog', async () => {
    const { xfetch } = setup(14);

    await page.getByRole('checkbox', { name: 'Someday' }).click();
    // only work not yet started can be in the backlog
    expect(page.getByRole('checkbox', { name: 'Doing' }).query()).toBeNull();
    await page.getByTestId('board-settings-save').click();

    expect(xfetch).toHaveBeenCalledWith(url, saved(14, ['later']));
  });

  it('keeps one status for work that is ready to start', async () => {
    setup(14, ['later']);

    await page.getByRole('checkbox', { name: 'Next up' }).click();

    await expect.element(page.getByRole('alert')).toBeVisible();
    await expect.element(page.getByTestId('board-settings-save')).toBeDisabled();
  });

  it('does not save more than a year', async () => {
    setup(14);

    await page.getByTestId('board-settings-days').fill('366');

    await expect.element(page.getByTestId('board-settings-save')).toBeDisabled();
  });
});
