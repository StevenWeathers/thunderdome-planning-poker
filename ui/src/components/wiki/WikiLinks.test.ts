import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { afterEach, describe, expect, it, vi } from 'vitest';
import Wiki from './Wiki.svelte';

const summary = (id: string, title: string) => ({ id, parentId: null, title, position: 0 });
const handbook = {
  ...summary('a', 'Handbook'),
  format: 'rich',
  markdown: '',
  bodyHtml: '<p>How we work</p>',
  version: 1,
  createdById: 'u1',
  updatedByName: 'Sam',
  updatedAt: '2026-01-02T00:00:00Z',
  backlinks: [{ id: 'b', title: 'Release notes' }],
};

const ok = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) });

function setup() {
  const xfetch = vi.fn((path: string, options?: any) => {
    if (path.endsWith('/mentionable')) {
      return ok([]);
    }
    if (options?.body) {
      return ok({ ...handbook, ...options.body, version: 2 });
    }
    return ok(path.endsWith('/pages') ? [handbook, summary('b', 'Release notes')] : handbook);
  });
  render(Wiki, {
    apiPrefix: '/api/teams/t',
    basePath: '/team/t/wiki',
    pageId: 'a',
    canWrite: true,
    isAdmin: false,
    router: { route: vi.fn() },
    xfetch: xfetch as any,
    notifications: { danger: vi.fn(), success: vi.fn() } as any,
  });

  return { xfetch };
}

describe('links between wiki pages', () => {
  afterEach(() => localStorage.clear());

  it('lists the pages that link to the one read', async () => {
    setup();

    const backlinks = page.getByTestId('wiki-backlinks');
    await expect
      .element(backlinks.getByRole('link', { name: 'Release notes' }))
      .toHaveAttribute('href', '/team/t/wiki/b');
  });

  it('links to the page chosen after typing [[', async () => {
    const { xfetch } = setup();

    await userEvent.click(page.getByTestId('wiki-edit'));
    const body = page.getByRole('textbox', { name: 'Page content' });
    await userEvent.click(body);
    // [ is written twice to type one, as the keyboard reads it as the start of a key's name
    await userEvent.keyboard('{End} see [[[[rel');
    const list = page.getByRole('listbox', { name: 'Link to a page' });
    // never the page being written
    await expect.element(list.getByRole('option')).toHaveTextContent('Release notes');
    await userEvent.keyboard('{Enter}today');
    await userEvent.click(page.getByTestId('wiki-save'));

    await vi.waitFor(() => {
      const saved = xfetch.mock.calls.find(([, options]) => options?.method === 'PUT');
      const html = new DOMParser().parseFromString(saved?.[1].body.bodyHtml ?? '', 'text/html');
      expect(html.querySelector('a')?.getAttribute('href')).toBe('/team/t/wiki/b');
      expect(html.body.textContent).toBe('How we work see Release notes today');
    });
  });

  it("links a team's wiki to its working agreement", async () => {
    const { xfetch } = setup();

    await userEvent.click(page.getByTestId('wiki-edit'));
    await userEvent.click(page.getByRole('textbox', { name: 'Page content' }));
    await userEvent.keyboard('{End} see [[[[working');
    await expect
      .element(page.getByRole('listbox', { name: 'Link to a page' }).getByRole('option'))
      .toHaveTextContent('Working Agreement');
    await userEvent.keyboard('{Enter}');
    await userEvent.click(page.getByTestId('wiki-save'));

    await vi.waitFor(() => {
      const saved = xfetch.mock.calls.find(([, options]) => options?.method === 'PUT');
      expect(saved?.[1].body.bodyHtml).toContain('href="/team/t/agreement"');
    });
  });
});
