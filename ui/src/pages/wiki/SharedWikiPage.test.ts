import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import SharedWikiPage from './SharedWikiPage.svelte';

const ok = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) });
const shared = {
  id: 'home',
  rootId: 'home',
  title: 'Handbook',
  icon: '',
  cover: '',
  bodyHtml: '<p>How we work</p>',
  updatedAt: '2026-12-01T10:00:00Z',
  tree: [],
};

describe('a shared wiki page', () => {
  it('shows what the link gives', async () => {
    const xfetch = vi.fn(() => ok(shared));
    render(SharedWikiPage, { xfetch: xfetch as any, token: 'abc' });

    await expect.element(page.getByRole('heading', { level: 1 })).toHaveTextContent('Handbook');
    await expect.element(page.getByTestId('shared-wiki-body')).toHaveTextContent('How we work');
    expect(xfetch).toHaveBeenCalledWith('/api/shared/wiki-pages/abc');
    expect(page.getByTestId('shared-wiki-tree').query()).toBeNull();
  });

  it('says when the link no longer works', async () => {
    render(SharedWikiPage, { xfetch: (() => Promise.reject([new Error(), { status: 404 }])) as any, token: 'gone' });

    await expect.element(page.getByTestId('shared-wiki-missing')).toBeVisible();
  });
});

describe('a shared wiki page with sub pages', () => {
  const tree = [
    { id: 'home', parentId: null, title: 'Handbook', icon: '' },
    { id: 'guide', parentId: 'home', title: 'Guide', icon: '📘' },
    { id: 'tips', parentId: 'guide', title: 'Tips', icon: '' },
    { id: 'setup', parentId: 'home', title: 'Setup', icon: '' },
  ];

  it('lists the pages below it, to move between them', async () => {
    render(SharedWikiPage, { xfetch: (() => ok({ ...shared, tree })) as any, token: 'abc' });

    const nav = page.getByRole('navigation', { name: 'Pages in this link' });
    await expect.element(nav).toBeVisible();
    const links = nav.getByRole('link').elements();
    expect(links.map(link => link.textContent?.trim())).toEqual(['Handbook', '📘Guide', 'Tips', 'Setup']);
    expect(links.map(link => link.getAttribute('href'))).toEqual([
      '/shared/wiki/abc',
      '/shared/wiki/abc/guide',
      '/shared/wiki/abc/tips',
      '/shared/wiki/abc/setup',
    ]);
    await expect.element(nav.getByRole('link', { name: 'Handbook' })).toHaveAttribute('aria-current', 'page');
  });

  it('reads a sub page by its ID, and marks it as the one open', async () => {
    const xfetch = vi.fn(() => ok({ ...shared, id: 'guide', title: 'Guide', tree }));
    render(SharedWikiPage, { xfetch: xfetch as any, token: 'abc', pageId: 'guide' });

    await expect.element(page.getByRole('heading', { level: 1 })).toHaveTextContent('Guide');
    expect(xfetch).toHaveBeenCalledWith('/api/shared/wiki-pages/abc/pages/guide');
    await expect
      .element(page.getByRole('navigation', { name: 'Pages in this link' }).getByRole('link', { name: 'Guide' }))
      .toHaveAttribute('aria-current', 'page');
  });

  it('says so when a page isn’t in the tree', async () => {
    render(SharedWikiPage, {
      xfetch: (() => Promise.reject([new Error(), { status: 404 }])) as any,
      token: 'abc',
      pageId: 'elsewhere',
    });

    await expect.element(page.getByTestId('shared-wiki-missing')).toBeVisible();
  });
});
