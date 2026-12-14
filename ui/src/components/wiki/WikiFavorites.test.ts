import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import Wiki from './Wiki.svelte';
import { user } from '../../stores';

const handbook = {
  id: 'a',
  parentId: null,
  title: 'Handbook',
  position: 0,
  icon: '',
  cover: '',
  format: 'rich',
  markdown: '',
  bodyHtml: '<p>How we work</p>',
  version: 1,
  createdById: 'me',
  updatedByName: 'Sam',
  updatedAt: '2026-12-01T10:00:00Z',
};

const ok = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) });

describe('favorite wiki pages', () => {
  it('are listed above the tree, and marked from the page by a viewer too', async () => {
    user.create({ id: 'me', name: 'Me', rank: 'REGISTERED' });
    const xfetch = vi.fn((path: string, options?: any) => {
      if (options?.method) {
        return ok(null);
      }
      if (path.endsWith('/wiki-favorites')) {
        return ok([]);
      }
      return ok(path.endsWith('/pages') ? [handbook] : handbook);
    });
    render(Wiki, {
      apiPrefix: '/api/projects/p',
      basePath: '/projects/p/wiki',
      pageId: 'a',
      canWrite: false,
      isAdmin: false,
      router: { route: vi.fn() },
      xfetch: xfetch as any,
      notifications: { danger: vi.fn(), success: vi.fn() } as any,
    });
    const star = page.getByRole('button', { name: 'Favorite' });
    const list = () => page.getByTestId('wiki-favorites');

    await expect.element(star).toHaveAttribute('aria-pressed', 'false');
    expect(list().query()).toBeNull();
    await star.click();

    await expect.element(list().getByRole('link', { name: 'Handbook' })).toBeInTheDocument();
    expect(xfetch).toHaveBeenCalledWith('/api/users/me/wiki-favorites/a', { method: 'PUT' });

    await star.click();
    await expect.element(star).toHaveAttribute('aria-pressed', 'false');
    expect(list().query()).toBeNull();
  });
});
