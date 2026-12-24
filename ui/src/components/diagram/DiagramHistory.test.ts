import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import DiagramHistory from './DiagramHistory.svelte';

const entry = (id: string, kind: string, changes: object) => ({
  id,
  kind,
  createdBy: 'Sam',
  startedAt: '2026-12-24T10:00:00Z',
  updatedAt: '2026-12-24T10:05:00Z',
  name: 'Flow',
  changes: { added: 0, removed: 0, changed: 0, moved: 0, renamed: false, ...changes },
});
const entries = [entry('b', 'edited', { added: 2, removed: 1 }), entry('a', 'created', {})];
const answer = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) });

describe('DiagramHistory', () => {
  const show = (canRestore: boolean) => {
    const xfetch = vi.fn((path: string) =>
      answer(path.endsWith('/history') ? entries : { ...entries[1], data: { nodes: [], edges: [] } }),
    );
    const onRestored = vi.fn();
    render(DiagramHistory, {
      xfetch: xfetch as any,
      notifications: { danger: vi.fn() } as any,
      diagramPath: '/d',
      canRestore,
      onRestored,
      onClose: vi.fn(),
    });

    return { xfetch, onRestored };
  };

  it('lists who changed what, shows an entry and restores an earlier one', async () => {
    const { xfetch, onRestored } = show(true);

    await expect.element(page.getByText('2 added, 1 removed')).toBeInTheDocument();
    await page.getByTestId('diagram-history-view').nth(1).click();
    await expect.element(page.getByTestId('diagram-history-image')).toBeInTheDocument();
    // only the earlier one, the newest being what is drawn now
    await page.getByTestId('diagram-history-restore').click();

    await vi.waitFor(() => expect(onRestored).toHaveBeenCalled());
    expect(xfetch).toHaveBeenLastCalledWith('/d/history/a/restore', { method: 'POST' });
  });

  it('offers no restore to those who cannot change the diagram', async () => {
    show(false);

    await expect.element(page.getByText('Created')).toBeInTheDocument();
    await expect.element(page.getByTestId('diagram-history-restore')).not.toBeInTheDocument();
  });
});
