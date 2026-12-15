import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import WikiChanges from './WikiChanges.svelte';

const change = (id: string, kind: string, title: string) => ({
  id,
  title,
  icon: '',
  kind,
  version: 2,
  userName: 'Sam',
  changedAt: '2026-12-01T10:00:00Z',
});

const ok = (data: unknown, meta?: unknown) => Promise.resolve({ json: () => Promise.resolve({ data, meta }) });

function setup({ changes = [change('a', 'edited', 'Handbook')], count = changes.length, canSeeTrash = true } = {}) {
  const xfetch = vi.fn((path: string) => {
    if (path.endsWith('/authors')) {
      return ok([{ id: 'u1', name: 'Sam' }]);
    }
    const offset = Number(new URLSearchParams(path.split('?')[1]).get('offset'));
    return ok(offset ? [change('z', 'created', 'Older')] : changes, { count });
  });
  const onLanding = vi.fn();
  render(WikiChanges, {
    changesPath: '/api/projects/p/wiki/changes',
    basePath: '/projects/p/wiki',
    canSeeTrash,
    landing: false,
    onLanding,
    xfetch: xfetch as any,
    notifications: { danger: vi.fn() } as any,
  });
  const listed = () => xfetch.mock.calls.map(call => call[0]).filter(path => path.includes('?'));

  return { xfetch, onLanding, listed, query: () => new URLSearchParams(listed().at(-1)!.split('?')[1]) };
}

const link = (name: string) => page.getByRole('link', { name, exact: true });

describe('WikiChanges', () => {
  it('links each page, its latest edit and the trash', async () => {
    setup({ changes: [change('a', 'edited', 'Handbook'), change('b', 'deleted', 'Old notes')] });

    await expect.element(link('Handbook')).toHaveAttribute('href', '/projects/p/wiki/a');
    await expect.element(link('View changes to Handbook')).toHaveAttribute('href', '/projects/p/wiki/a?history');
    await expect.element(page.getByText('Deleted', { exact: true })).toBeVisible();
    // a deleted page can't be opened
    expect(link('Old notes').query()).toBeNull();
    await expect.element(link('Trash')).toHaveAttribute('href', '/projects/p/wiki/trash');
  });

  it('offers no trash to those who cannot use it', async () => {
    setup({ changes: [change('b', 'deleted', 'Old notes')], canSeeTrash: false });

    await expect.element(page.getByText('Old notes')).toBeVisible();
    expect(link('Trash').query()).toBeNull();
  });

  it('pages through the changes', async () => {
    const { query } = setup({ count: 2 });

    await userEvent.click(page.getByRole('button', { name: 'Show older changes' }));

    await expect.element(link('Older')).toBeVisible();
    await expect.element(link('Handbook')).toBeVisible();
    expect(query().get('offset')).toBe('1');
    expect(page.getByRole('button', { name: 'Show older changes' }).query()).toBeNull();
  });

  it('narrows by person and by whole days of the reader', async () => {
    const { query } = setup();

    await expect.element(page.getByRole('option', { name: 'Sam' })).toBeInTheDocument();
    await userEvent.selectOptions(page.getByLabelText('Changed by'), 'u1');
    await userEvent.fill(page.getByLabelText('From', { exact: true }), '2026-03-01');
    await userEvent.fill(page.getByLabelText('To', { exact: true }), '2026-03-02');

    await vi.waitFor(() => expect(query().get('to')).toBe(new Date(2026, 2, 3).toISOString()));
    expect(query().get('from')).toBe(new Date(2026, 2, 1).toISOString());
    expect(query().get('userId')).toBe('u1');
    expect(query().get('offset')).toBe('0');

    await userEvent.click(page.getByTestId('wiki-changes-clear'));

    await vi.waitFor(() => expect(query().has('userId')).toBe(false));
    expect(query().has('from')).toBe(false);
  });

  it('says when there is nothing, and asks to be shown when the wiki opens', async () => {
    const { onLanding } = setup({ changes: [] });

    await expect.element(page.getByText('Nothing has changed in this wiki yet.')).toBeVisible();
    await userEvent.click(page.getByText('Show this when the wiki opens'));

    expect(onLanding).toHaveBeenCalledWith(true);
  });
});
