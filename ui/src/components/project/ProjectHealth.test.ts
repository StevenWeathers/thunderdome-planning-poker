import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import ProjectHealth from './ProjectHealth.svelte';

const older = { id: 'u1', health: 'at_risk', body: 'Behind', authorName: 'Sam', createdAt: '2027-01-05T10:00:00Z' };
const newer = { id: 'u2', health: 'on_hold', body: 'Paused', authorName: 'Sam', createdAt: '2027-01-12T10:00:00Z' };

function setup({ updates = [newer, older] as any[], canManage = true } = {}) {
  const xfetch = vi.fn((url: string, config?: any) => {
    let data: any = updates;
    if (url.endsWith('/watch')) {
      data = { watching: false };
    } else if (config?.method === 'POST') {
      data = { id: 'u3', authorName: 'Me', createdAt: '2027-02-01T10:00:00Z', ...config.body };
    } else if (config?.method === 'DELETE') {
      data = {};
    }

    return Promise.resolve({ json: () => Promise.resolve({ data }) } as Response);
  });
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  render(ProjectHealth, { xfetch, notifications, projectId: 'p1', canManage });

  return { xfetch, notifications };
}

describe('ProjectHealth', () => {
  it('shows the latest status and reveals the history', async () => {
    setup();

    await expect.element(page.getByTestId('project-update')).toHaveTextContent('Paused');
    await expect.element(page.getByTestId('project-update')).toHaveTextContent('On hold');
    await userEvent.click(page.getByTestId('project-updates-toggle'));
    expect(page.getByTestId('project-update').elements()).toHaveLength(2);
  });

  it('hides the card from readers when nothing was posted', async () => {
    const { xfetch } = setup({ updates: [], canManage: false });

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/updates'));
    expect(page.getByTestId('project-updates').elements()).toHaveLength(0);
  });

  it('posts an update with a health and a note', async () => {
    const { xfetch, notifications } = setup({ updates: [] });

    await userEvent.click(page.getByTestId('project-update-open'));
    await page.getByLabelText('Health').selectOptions('cancelled');
    await userEvent.fill(page.getByTestId('project-update-note'), 'Out of budget');
    await userEvent.click(page.getByTestId('project-update-post'));

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/updates', {
        method: 'POST',
        body: { health: 'cancelled', body: 'Out of budget' },
      }),
    );
    await expect.element(page.getByTestId('project-update')).toHaveTextContent('Out of budget');
    expect(notifications.success).toHaveBeenCalled();
  });

  it('deletes an update after confirming', async () => {
    const { xfetch } = setup();

    await userEvent.click(page.getByTestId('project-update-delete'));
    await userEvent.click(page.getByTestId('confirm-confirm'));

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/updates/u2', { method: 'DELETE' }));
    await expect.element(page.getByTestId('project-update')).toHaveTextContent('Behind');
  });

  it('offers no post or delete to those who cannot manage', async () => {
    setup({ canManage: false });

    await expect.element(page.getByTestId('project-update')).toBeVisible();
    expect(page.getByTestId('project-update-open').elements()).toHaveLength(0);
    expect(page.getByTestId('project-update-delete').elements()).toHaveLength(0);
  });
});
