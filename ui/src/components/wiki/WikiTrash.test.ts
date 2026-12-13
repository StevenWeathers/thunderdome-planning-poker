import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import WikiTrash from './WikiTrash.svelte';
import { user } from '../../stores';

const trashed = [
  { id: 'a', title: 'Mine', pages: 3, createdById: 'me', deletedByName: 'Sam', deletedAt: '2026-12-01T10:00:00Z' },
  { id: 'b', title: 'Theirs', pages: 1, createdById: 'them', deletedByName: 'Sam', deletedAt: '2026-12-01T09:00:00Z' },
];

const ok = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) });

function setup({ isAdmin = false, fail }: { isAdmin?: boolean; fail?: number } = {}) {
  user.create({ id: 'me', name: 'Me', rank: 'REGISTERED' });
  const xfetch = vi.fn((_path: string, options?: any) => {
    if (options?.method) {
      return fail ? Promise.reject([new Error('no'), { status: fail }]) : ok(null);
    }
    return ok(trashed);
  });
  const onRestored = vi.fn();
  const notifications = { danger: vi.fn(), success: vi.fn() };
  render(WikiTrash, {
    trashPath: '/api/projects/p/wiki/trash',
    isAdmin,
    xfetch: xfetch as any,
    notifications: notifications as any,
    onRestored,
  });

  return { xfetch, onRestored, notifications };
}

const rows = () => page.getByTestId('wiki-trashed');

describe('WikiTrash', () => {
  it('lets a member restore only what they made, and delete nothing for good', async () => {
    const { xfetch, onRestored } = setup();

    await expect.element(rows().first()).toHaveTextContent('3 pages');
    await expect.element(rows().first()).toHaveTextContent('Deleted by Sam');
    expect(page.getByTestId('wiki-restore').elements()).toHaveLength(1);
    expect(page.getByTestId('wiki-purge').query()).toBeNull();

    await userEvent.click(page.getByTestId('wiki-restore'));
    await vi.waitFor(() => expect(onRestored).toHaveBeenCalledWith('a'));
    expect(xfetch).toHaveBeenCalledWith('/api/projects/p/wiki/trash/a/restore', { method: 'POST' });
  });

  it('says when others made a page deleted with it', async () => {
    const { notifications, onRestored } = setup({ fail: 403 });

    await userEvent.click(page.getByTestId('wiki-restore'));

    await vi.waitFor(() =>
      expect(notifications.danger).toHaveBeenCalledWith('Only admins can restore pages that others made.'),
    );
    expect(onRestored).not.toHaveBeenCalled();
  });

  it('asks an admin before deleting for good', async () => {
    const { xfetch } = setup({ isAdmin: true });

    await userEvent.click(page.getByTestId('wiki-purge').last());
    expect(xfetch).toHaveBeenCalledTimes(1);
    await userEvent.click(page.getByTestId('confirm-confirm'));

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledWith('/api/projects/p/wiki/trash/b', { method: 'DELETE' }));
  });
});
