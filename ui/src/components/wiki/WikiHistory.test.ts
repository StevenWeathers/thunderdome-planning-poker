import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import WikiHistory from './WikiHistory.svelte';

const versions: Record<number, { version: number; title: string; bodyHtml: string }> = {
  1: { version: 1, title: 'Plan', bodyHtml: '<p>keep</p><p>old</p>' },
  2: { version: 2, title: 'Plan', bodyHtml: '<p>keep</p><p>new</p>' },
  3: { version: 3, title: 'Plan', bodyHtml: '<p>keep</p><p><strong>new</strong></p>' },
};
const saved = (version: number) => ({ ...versions[version], createdByName: 'Sam', createdAt: '2026-12-01T10:00:00Z' });

const ok = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) });

function setup({ canRestore = true } = {}) {
  const onRestore = vi.fn();
  const xfetch = vi.fn((path: string) => {
    const number = /versions\/(\d+)$/.exec(path)?.[1];
    return ok(number ? saved(Number(number)) : [saved(3), saved(2), saved(1)]);
  });
  render(WikiHistory, {
    pagePath: '/api/projects/p/wiki/pages/a',
    current: {
      ...versions[3],
      id: 'a',
      parentId: null,
      position: 0,
      createdById: 'me',
      updatedByName: 'Sam',
      updatedAt: '2026-12-01T10:00:00Z',
    },
    canRestore,
    xfetch: xfetch as any,
    notifications: { danger: vi.fn(), success: vi.fn() } as any,
    onRestore,
    onClose: vi.fn(),
  });

  return { onRestore };
}

const version = (number: number) => page.getByRole('button', { name: new RegExp(`Version ${number} `) });

describe('WikiHistory', () => {
  it('lists the saves and opens with what the last one changed', async () => {
    setup();

    await expect.element(version(3)).toHaveTextContent('Current');
    await expect.element(version(1)).toHaveTextContent('Sam');
    await expect.element(page.getByText('The text is the same, only the formatting differs.')).toBeVisible();
    expect(page.getByTestId('wiki-restore-version').query()).toBeNull();
  });

  it('compares an older save and restores it', async () => {
    const { onRestore } = setup();

    await userEvent.click(version(2));
    const diff = page.getByTestId('wiki-diff');
    await expect.element(diff).toBeVisible();
    expect(diff.element().querySelector('del')?.textContent).toContain('old');
    expect(diff.element().querySelector('ins')?.textContent).toContain('new');

    await userEvent.click(page.getByRole('button', { name: 'Page', exact: true }));
    await expect.element(page.getByTestId('wiki-version-body')).toHaveTextContent('keep');
    await userEvent.click(page.getByTestId('wiki-restore-version'));
    expect(onRestore).toHaveBeenCalledWith(expect.objectContaining({ version: 2, bodyHtml: versions[2].bodyHtml }));
  });

  it('offers no restore to someone who can only read', async () => {
    setup({ canRestore: false });

    await userEvent.click(version(1));
    await expect.element(page.getByTestId('wiki-diff')).toBeVisible();
    expect(page.getByTestId('wiki-restore-version').query()).toBeNull();
  });
});
