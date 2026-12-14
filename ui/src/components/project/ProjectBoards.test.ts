import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';

import ProjectBoards from './ProjectBoards.svelte';

const board = (id: string, name: string, extra: Record<string, unknown> = {}) => ({
  id,
  projectId: 'p1',
  name,
  isDefault: false,
  teamId: null,
  teamName: '',
  filters: null,
  columnMode: 'category',
  hideDoneAfterDays: 14,
  ...extra,
});

function setup() {
  const xfetch = vi.fn((url: string, _options?: { method?: string; body?: unknown }) => {
    const data = url.endsWith('/teams')
      ? [{ id: 't1', name: 'Red' }]
      : [board('b1', 'Board', { isDefault: true }), board('b2', 'Red', { teamId: 't1', teamName: 'Red' })];

    return Promise.resolve(new Response(JSON.stringify({ data })));
  });
  const notifications = { success: vi.fn(), danger: vi.fn(), warning: vi.fn(), info: vi.fn() } as any;
  render(ProjectBoards, { xfetch, notifications, projectId: 'p1' });

  return { xfetch, notifications };
}

describe('ProjectBoards', () => {
  it('lists the boards, marking the default and the team', async () => {
    setup();

    await expect.element(page.getByText('Default', { exact: true })).toBeVisible();
    expect(page.getByTestId('board-row').elements()).toHaveLength(2);
    // the default board can't be deleted, or made the default again
    expect(page.getByTestId('board-delete').elements()).toHaveLength(1);
    expect(page.getByTestId('board-default').elements()).toHaveLength(1);
  });

  it('creates a board for a team', async () => {
    const { xfetch, notifications } = setup();

    await page.getByTestId('board-create').click();
    await userEvent.fill(page.getByRole('dialog').getByLabelText('Board name'), 'Blue');
    await userEvent.selectOptions(page.getByRole('dialog').getByLabelText('Team'), 't1');
    await page.getByTestId('board-save').click();

    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/boards', {
      method: 'POST',
      body: { name: 'Blue', teamId: 't1', filters: null },
    });
    await vi.waitFor(() => expect(notifications.success).toHaveBeenCalled());
  });

  it('renames a board', async () => {
    const { xfetch } = setup();

    await page.getByTestId('board-edit').nth(1).click();
    await userEvent.fill(page.getByRole('dialog').getByLabelText('Board name'), 'Red team');
    await page.getByTestId('board-save').click();

    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/boards/b2', {
      method: 'PUT',
      body: { name: 'Red team', teamId: 't1', filters: null },
    });
  });

  it('makes a board the default, and deletes one', async () => {
    const { xfetch } = setup();

    await page.getByTestId('board-default').click();
    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/boards/b2/default', { method: 'POST' });

    await page.getByTestId('board-delete').click();
    await page.getByRole('button', { name: 'Delete' }).last().click();
    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/boards/b2', { method: 'DELETE' });
  });
});
