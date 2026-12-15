import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { userEvent } from 'vitest/browser';
import { get } from 'svelte/store';
import { afterEach, describe, expect, it, vi } from 'vitest';
import Wiki from './Wiki.svelte';
import { user } from '../../stores';
import { showShortcutHelp } from '../work/shortcuts';

afterEach(() => showShortcutHelp.set(false));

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
// in the tree they read Handbook, Onboarding below it, then Decisions
const pages = [page_('a', 'Handbook', null), page_('c', 'Decisions', null), page_('b', 'Onboarding', 'a')];

const ok = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) });

function setup(pageId: string | undefined, canWrite = true) {
  user.create({ id: 'me', name: 'Me', rank: 'REGISTERED' });
  const xfetch = vi.fn((path: string, options?: any) => {
    if (options?.method || options?.body) {
      return ok(null);
    }
    if (path.endsWith('/wiki-watches') || path.endsWith('/wiki-favorites')) {
      return ok([]);
    }
    if (path.endsWith('/pages')) {
      return ok(pages);
    }
    return ok(pages.find(other => path.split('?')[0].endsWith(`/pages/${other.id}`)) ?? []);
  });
  const router = { route: vi.fn() };
  render(Wiki, {
    apiPrefix: '/api/projects/p',
    basePath: '/projects/p/wiki',
    pageId,
    canWrite,
    isAdmin: false,
    router,
    xfetch: xfetch as any,
    notifications: { danger: vi.fn(), success: vi.fn() } as any,
  });

  return { xfetch, router };
}

describe('the keys of a wiki', () => {
  it('J and K go through the pages in the order of the tree', async () => {
    const { router } = setup('a');
    await expect.element(page.getByTestId('wiki-page-title')).toHaveTextContent('Handbook');

    await userEvent.keyboard('j');
    expect(router.route).toHaveBeenLastCalledWith('/projects/p/wiki/b');

    await userEvent.keyboard('k');
    expect(router.route).toHaveBeenCalledTimes(1);
  });

  it('J opens the first page when none is open', async () => {
    const { router } = setup(undefined);
    await expect.element(page.getByRole('link', { name: 'Handbook' })).toBeVisible();

    await userEvent.keyboard('j');

    expect(router.route).toHaveBeenCalledWith('/projects/p/wiki/a');
  });

  it('E writes the page and Ctrl+Enter saves it', async () => {
    const { xfetch } = setup('a');
    await expect.element(page.getByTestId('wiki-page-title')).toHaveTextContent('Handbook');

    await userEvent.keyboard('e');
    // once the editor has loaded, which a page can't be saved before
    await expect.element(page.getByTestId('wiki-save')).toBeEnabled();

    await userEvent.keyboard('{Control>}{Enter}{/Control}');

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/projects/p/wiki/pages/a', expect.objectContaining({ method: 'PUT' })),
    );
  });

  it('N starts a page below the open one', async () => {
    setup('a');
    await expect.element(page.getByTestId('wiki-page-title')).toHaveTextContent('Handbook');

    await userEvent.keyboard('n');

    await expect.element(page.getByTestId('wiki-save')).toBeVisible();
  });

  it('? lists the shortcuts, for a viewer too, who is not offered what they cannot do', async () => {
    const { xfetch } = setup('a', false);
    await expect.element(page.getByTestId('wiki-page-title')).toHaveTextContent('Handbook');

    await userEvent.keyboard('e');
    expect(page.getByTestId('wiki-save').query()).toBeNull();
    await userEvent.keyboard('?');
    expect(get(showShortcutHelp)).toBe(true);

    await userEvent.keyboard('w');
    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/users/me/wiki-watches/a', {
        method: 'PUT',
        body: { includeChildren: false },
      }),
    );
  });
});
