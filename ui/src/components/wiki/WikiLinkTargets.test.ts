import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { afterEach, describe, expect, it, vi } from 'vitest';
import Wiki from './Wiki.svelte';
import WikiBrokenLinks from './WikiBrokenLinks.svelte';

const retro = '11111111-1111-4111-8111-111111111111';
const gone = '22222222-2222-4222-8222-222222222222';
const secret = '33333333-3333-4333-8333-333333333333';
const mine = '44444444-4444-4444-8444-444444444444';

const handbook = {
  id: 'a',
  parentId: null,
  title: 'Handbook',
  position: 0,
  format: 'rich',
  markdown: '',
  bodyHtml:
    `<p>See <a href="/retro/${retro}">Sprint notes</a>, <a href="/retro/${gone}">Old retro</a> ` +
    `and <a href="/storyboard/${secret}">Hidden board</a></p>`,
  version: 1,
  createdById: 'u1',
  updatedByName: 'Sam',
  updatedAt: '2026-01-02T00:00:00Z',
  links: [
    { kind: 'retro', id: retro, text: 'Sprint notes', state: 'ok', title: 'Sprint retro' },
    { kind: 'retro', id: gone, text: 'Old retro', state: 'deleted', title: '' },
    { kind: 'storyboard', id: secret, text: 'Hidden board', state: 'restricted', title: '' },
  ],
};

const ok = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) });

function setup(pageId = 'a') {
  const xfetch = vi.fn((path: string, options?: any) => {
    if (path.endsWith('/mentionable')) {
      return ok([]);
    }
    if (path.startsWith('/api/link-targets')) {
      const query = new URLSearchParams(path.split('?')[1]);
      if (query.get('kind') === 'item') {
        return ok([{ kind: 'item', id: mine, projectId: 'p1', key: 'TD-1', title: 'Fix the login' }]);
      }
      return ok([{ kind: 'retro', id: retro, title: 'Sprint retro' }]);
    }
    if (path.endsWith('/links/broken')) {
      return ok([{ pageId: 'a', pageTitle: 'Handbook', kind: 'retro', id: gone, text: 'Old retro' }]);
    }
    if (options?.body) {
      return ok({ ...handbook, ...options.body, version: 2 });
    }
    return ok(path.endsWith('/pages') ? [handbook] : handbook);
  });
  render(Wiki, {
    apiPrefix: '/api/teams/t',
    basePath: '/team/t/wiki',
    pageId,
    canWrite: true,
    isAdmin: false,
    router: { route: vi.fn() },
    xfetch: xfetch as any,
    notifications: { danger: vi.fn(), success: vi.fn() } as any,
  });

  return { xfetch };
}

describe('links to retros, storyboards, games and work items', () => {
  afterEach(() => localStorage.clear());

  it('shows a deleted or restricted target without a link and without telling what it is called', async () => {
    setup();

    await expect.element(page.getByRole('link', { name: 'Sprint notes' })).toHaveAttribute('title', 'Sprint retro');
    const body = page.getByText('See').element().parentElement!;
    await vi.waitFor(() => {
      const deleted = body.querySelector('[data-link-state="deleted"]');
      const restricted = body.querySelector('[data-link-state="restricted"]');
      expect(deleted?.textContent).toBe('Old retro');
      expect(deleted?.getAttribute('title')).toBe('This link points to something that was deleted');
      expect(restricted?.textContent).toBe('Hidden board');
      expect(restricted?.getAttribute('title')).toBe('You do not have access to this link');
      expect(body.querySelectorAll('a')).toHaveLength(1);
      expect(body.textContent).not.toContain('Secret');
    });
  });

  it('links to the retro chosen after typing [[', async () => {
    const { xfetch } = setup();

    await userEvent.click(page.getByTestId('wiki-edit'));
    await userEvent.click(page.getByRole('textbox', { name: 'Page content' }));
    await userEvent.keyboard('{End} and [[[[sprint');
    await expect
      .element(page.getByRole('listbox', { name: 'Link to a page' }).getByRole('option'))
      .toHaveTextContent('Retro · Sprint retro');
    await userEvent.keyboard('{Enter}');
    await userEvent.click(page.getByTestId('wiki-save'));

    await vi.waitFor(() => {
      const saved = xfetch.mock.calls.find(([, options]) => options?.method === 'PUT');
      expect(saved?.[1].body.bodyHtml).toContain(`href="/retro/${retro}"`);
    });
  });

  it('links to the work item chosen after typing #', async () => {
    const { xfetch } = setup();

    await userEvent.click(page.getByTestId('wiki-edit'));
    await userEvent.click(page.getByRole('textbox', { name: 'Page content' }));
    await userEvent.keyboard('{End} fix #login');
    await expect
      .element(page.getByRole('listbox', { name: 'Link to a page' }).getByRole('option'))
      .toHaveTextContent('Work item · TD-1 Fix the login');
    expect(xfetch).toHaveBeenCalledWith('/api/link-targets?q=login&kind=item');
    await userEvent.keyboard('{Enter}');
    await userEvent.click(page.getByTestId('wiki-save'));

    await vi.waitFor(() => {
      const saved = xfetch.mock.calls.find(([, options]) => options?.method === 'PUT');
      const html = new DOMParser().parseFromString(saved?.[1].body.bodyHtml ?? '', 'text/html');
      const link = [...html.querySelectorAll('a')].find(a => a.getAttribute('href')?.includes('/items/'));
      expect(link?.getAttribute('href')).toBe(`/projects/p1/items/${mine}`);
      expect(link?.textContent).toBe('TD-1 Fix the login');
    });
  });

  it('lists the broken links of the wiki', async () => {
    setup('links');

    const row = page.getByTestId('wiki-broken-row');
    await expect.element(row).toHaveTextContent('Handbook');
    await expect.element(row).toHaveTextContent('Old retro');
    await expect.element(row).toHaveTextContent('Retro');
    await expect.element(row.getByRole('link', { name: 'Handbook' })).toHaveAttribute('href', '/team/t/wiki/a');
  });
});

describe('the broken links report', () => {
  it('says so when no link is broken', async () => {
    render(WikiBrokenLinks, {
      wikiPath: '/api/teams/t/wiki',
      basePath: '/team/t/wiki',
      xfetch: (() => ok([])) as any,
      notifications: { danger: vi.fn() } as any,
    });

    await expect.element(page.getByTestId('wiki-broken-none')).toHaveTextContent('No broken links');
  });
});
