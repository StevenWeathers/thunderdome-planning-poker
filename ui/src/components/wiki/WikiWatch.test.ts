import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import Wiki from './Wiki.svelte';
import { user } from '../../stores';

const page_ = (id: string, title: string, parentId: string | null) => ({
  id,
  parentId,
  title,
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
});
const handbook = page_('a', 'Handbook', null);
const pages = [handbook, page_('b', 'Onboarding', 'a')];

const ok = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) });

describe('watching wiki pages', () => {
  it('starts and stops from the page menu, with its sub pages when chosen, for a viewer too', async () => {
    user.create({ id: 'me', name: 'Me', rank: 'REGISTERED' });
    const xfetch = vi.fn((path: string, options?: any) => {
      if (options?.method) {
        return ok(null);
      }
      if (path.endsWith('/wiki-watches')) {
        return ok([]);
      }
      if (path.endsWith('/wiki-favorites')) {
        return ok([]);
      }
      return ok(path.endsWith('/pages') ? pages : handbook);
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
    const more = page.getByTestId('wiki-more');

    await more.click();
    await page.getByTestId('wiki-watch').click();
    expect(xfetch).toHaveBeenCalledWith('/api/users/me/wiki-watches/a', {
      method: 'PUT',
      body: { includeChildren: false },
    });

    await more.click();
    expect(page.getByTestId('wiki-watch').query()).toBeNull();
    await page.getByTestId('wiki-watch-children').click();
    expect(xfetch).toHaveBeenCalledWith('/api/users/me/wiki-watches/a', {
      method: 'PUT',
      body: { includeChildren: true },
    });

    await more.click();
    expect(page.getByTestId('wiki-watch-children').query()).toBeNull();
    await page.getByTestId('wiki-unwatch').click();
    expect(xfetch).toHaveBeenCalledWith('/api/users/me/wiki-watches/a', { method: 'DELETE' });

    await more.click();
    await expect.element(page.getByTestId('wiki-watch')).toBeInTheDocument();
  });
});
