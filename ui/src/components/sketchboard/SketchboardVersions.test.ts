import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import SketchboardVersions from './SketchboardVersions.svelte';

const version = { version: 1, note: 'First pass', createdBy: 'Sam', createdAt: '2026-12-24T10:00:00Z' };

function show(props: Record<string, unknown> = {}) {
  const xfetch = vi.fn((url: string, config?: { method?: string }) =>
    Promise.resolve({
      json: () =>
        Promise.resolve({
          data:
            config?.method === 'POST'
              ? { version: 2 }
              : url.endsWith('/versions')
                ? [version]
                : { ...version, content: { background: '', elements: [] } },
        }),
    }),
  );
  const notifications = { success: vi.fn(), danger: vi.fn() };
  const onRestored = vi.fn();
  render(SketchboardVersions, {
    xfetch: xfetch as any,
    notifications: notifications as any,
    path: '/b',
    canEdit: true,
    userId: 'me',
    current: { background: '', elements: [] },
    saved: vi.fn().mockResolvedValue(7),
    onRestored,
    onClose: vi.fn(),
    ...props,
  });

  return { xfetch, notifications, onRestored };
}

describe('SketchboardVersions', () => {
  it('publishes what is saved, and views and restores a version', async () => {
    const { xfetch, notifications, onRestored } = show();

    await expect.element(page.getByText('First pass')).toBeInTheDocument();
    await page.getByRole('textbox').fill('Second pass');
    await page.getByTestId('sketchboard-publish').click();
    await vi.waitFor(() => expect(notifications.success).toHaveBeenCalled());
    expect(xfetch).toHaveBeenCalledWith('/b/versions', { method: 'POST', body: { note: 'Second pass', revision: 7 } });

    await page.getByTestId('sketchboard-version-view').click();
    await expect.element(page.getByTestId('sketchboard-version-image')).toBeInTheDocument();
    await page.getByTestId('sketchboard-version-restore').click();
    await vi.waitFor(() => expect(onRestored).toHaveBeenCalled());
    expect(xfetch).toHaveBeenCalledWith('/b/versions/1/restore', { method: 'POST' });
  });

  it('publishes nothing when what is drawn could not be saved', async () => {
    const { xfetch, notifications } = show({ saved: vi.fn().mockResolvedValue(undefined) });

    await page.getByTestId('sketchboard-publish').click();

    await vi.waitFor(() => expect(notifications.danger).toHaveBeenCalled());
    expect(xfetch).not.toHaveBeenCalledWith('/b/versions', expect.objectContaining({ method: 'POST' }));
  });

  it('gives those who can only read no way to publish or restore', async () => {
    show({ canEdit: false });

    await expect.element(page.getByText('First pass')).toBeInTheDocument();
    await expect.element(page.getByTestId('sketchboard-publish')).not.toBeInTheDocument();
    await expect.element(page.getByTestId('sketchboard-version-restore')).not.toBeInTheDocument();
  });
});
