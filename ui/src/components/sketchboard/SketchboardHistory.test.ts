import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import SketchboardHistory from './SketchboardHistory.svelte';

const entry = (id: string, kind: string, changes: object = {}) => ({
  id,
  kind,
  createdBy: 'Sam',
  updatedAt: '2026-12-24T10:05:00Z',
  changes: { added: 0, removed: 0, changed: 0, moved: 0, background: false, ...changes },
});
const entries = [entry('b', 'edited', { added: 2, removed: 1 }), entry('a', 'created')];

function show(canRestore: boolean) {
  const xfetch = vi.fn((path: string) =>
    Promise.resolve({
      json: () =>
        Promise.resolve({
          data: path.endsWith('/history') ? entries : { ...entries[1], content: { background: '', elements: [] } },
        }),
    }),
  );
  const onRestored = vi.fn();
  render(SketchboardHistory, {
    xfetch: xfetch as any,
    notifications: { danger: vi.fn() } as any,
    path: '/b',
    canRestore,
    onRestored,
    onClose: vi.fn(),
  });

  return { xfetch, onRestored };
}

describe('SketchboardHistory', () => {
  it('lists who changed what, shows an entry and restores an earlier one', async () => {
    const { xfetch, onRestored } = show(true);

    await expect.element(page.getByText('2 added, 1 removed')).toBeInTheDocument();
    await page.getByTestId('sketchboard-history-view').nth(1).click();
    await expect.element(page.getByTestId('sketchboard-history-image')).toBeInTheDocument();
    // the newest is what is drawn now, so only the older one can be gone back to
    expect(page.getByTestId('sketchboard-history-restore').elements()).toHaveLength(1);
    await page.getByTestId('sketchboard-history-restore').click();

    expect(xfetch).toHaveBeenCalledWith('/b/history/a/restore', { method: 'POST' });
    await vi.waitFor(() => expect(onRestored).toHaveBeenCalled());
  });

  it('offers no restore to those who can only read', async () => {
    show(false);

    await expect.element(page.getByText('2 added, 1 removed')).toBeInTheDocument();
    await expect.element(page.getByTestId('sketchboard-history-restore')).not.toBeInTheDocument();
  });
});
