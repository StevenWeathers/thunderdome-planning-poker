import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { afterEach, describe, expect, it, vi } from 'vitest';
import Wiki from './Wiki.svelte';
import { user } from '../../stores';
import { AppConfig } from '../../config';

afterEach(() => vi.restoreAllMocks());

const pages = [
  { id: 'a', parentId: null, title: 'Handbook', position: 0 },
  { id: 'b', parentId: 'a', title: 'Onboarding', position: 0 },
  { id: 'c', parentId: null, title: 'Decisions', position: 1 },
];
const handbook = {
  ...pages[0],
  format: 'rich',
  markdown: '',
  bodyHtml: '<p>How we work</p>',
  version: 3,
  createdById: 'me',
  updatedByName: 'Sam',
  updatedAt: '2026-12-01T10:00:00Z',
};

const ok = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) });

function setup({
  pageId,
  canWrite = true,
  isAdmin = false,
  save,
  start = {},
  home = '',
  pinned = [],
  tree = pages,
}: {
  pageId?: string;
  canWrite?: boolean;
  isAdmin?: boolean;
  save?: () => Promise<any>;
  /** what the page is, over the usual */
  start?: Record<string, unknown>;
  /** the page the wiki opens on, if one was chosen */
  home?: string;
  pinned?: string[];
  /** the pages of the wiki, over the usual */
  tree?: Record<string, unknown>[];
} = {}) {
  user.create({ id: 'me', name: 'Me', rank: 'REGISTERED' });
  let current = { ...handbook, ...start };
  const xfetch = vi.fn((path: string, options?: any) => {
    if (options?.method || options?.body) {
      return save ? save() : ok({ ...current, ...options.body, version: current.version + 1 });
    }
    if (path.endsWith('/pages')) {
      return ok(tree);
    }
    if (path.endsWith('/wiki/home')) {
      return ok({ homePageId: home, pinnedIds: pinned });
    }
    if (path.endsWith('/wiki/recent')) {
      return ok([]);
    }
    if (path.endsWith('/mentionable')) {
      return ok([]);
    }
    if (path.endsWith('/restriction')) {
      return ok({ readRestricted: false, editRestricted: false, people: [], inherited: null });
    }
    // a page of its own, whichever is asked for; opening one asks to count it as viewed
    const asked = path.match(/\/wiki\/pages\/([^/?]+)(\?.*)?$/)?.[1];
    return ok(asked && asked !== current.id ? { ...current, id: asked, title: asked } : current);
  });
  const router = { route: vi.fn() };
  const notifications = { danger: vi.fn(), success: vi.fn() };
  render(Wiki, {
    apiPrefix: '/api/projects/p',
    basePath: '/projects/p/wiki',
    pageId,
    canWrite,
    isAdmin,
    router,
    xfetch: xfetch as any,
    notifications: notifications as any,
  });

  return {
    xfetch,
    router,
    notifications,
    change: (next: Partial<typeof handbook>) => (current = { ...current, ...next }),
  };
}

const link = (name: string) => page.getByRole('link', { name });

const choose = async (menu: string, item: string) => {
  await userEvent.click(page.getByTestId(menu));
  await userEvent.click(page.getByTestId(item));
};

/** the addresses of the files the page has the browser download, which is by clicking a link made for it */
function downloads() {
  const found: string[] = [];
  vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(function (this: HTMLAnchorElement) {
    found.push(this.getAttribute('href') ?? '');
  });

  return found;
}

describe('Wiki', () => {
  it('shows the pages as a tree, each at its address', async () => {
    setup();

    await expect.element(link('Onboarding')).toHaveAttribute('href', '/projects/p/wiki/b');
    expect(link('Onboarding').element().closest('ul')?.closest('li')?.textContent).toContain('Handbook');
    await expect.element(page.getByText('Choose a page to read it.')).toBeVisible();
  });

  it('shows the chosen page and who saved it', async () => {
    setup({ pageId: 'a' });

    await expect.element(page.getByTestId('wiki-body')).toHaveTextContent('How we work');
    await expect.element(page.getByText(/Last saved by Sam/)).toBeVisible();
    await expect.element(link('Handbook')).toHaveAttribute('aria-current', 'page');
  });

  it('offers nothing to change to someone who can only read', async () => {
    setup({ pageId: 'a', canWrite: false });

    await expect.element(page.getByTestId('wiki-body')).toBeVisible();
    for (const id of ['wiki-add-page', 'wiki-edit', 'wiki-delete', 'wiki-add-subpage']) {
      expect(page.getByTestId(id).query()).toBeNull();
    }
  });

  it('creates a page under the one being read, and goes to it', async () => {
    const { xfetch, router } = setup({ pageId: 'a', save: () => ok({ ...handbook, id: 'new' }) });

    await userEvent.click(page.getByTestId('wiki-add-subpage'));
    await expect.element(page.getByTestId('wiki-save')).toBeDisabled();
    await userEvent.fill(page.getByTestId('wiki-title'), 'Holidays');
    await userEvent.click(page.getByRole('textbox', { name: 'Page content' }));
    await userEvent.keyboard('December');
    await userEvent.click(page.getByTestId('wiki-save'));

    await vi.waitFor(() => expect(router.route).toHaveBeenCalledWith('/projects/p/wiki/new'));
    const [, options] = xfetch.mock.calls.find(([, options]) => options?.body)!;
    expect(options.body.parentId).toBe('a');
    expect(options.body.title).toBe('Holidays');
    expect(options.body.bodyHtml).toContain('December');
  });

  it('saves over the version it opened', async () => {
    const { xfetch } = setup({ pageId: 'a' });

    await userEvent.click(page.getByTestId('wiki-edit'));
    await userEvent.fill(page.getByTestId('wiki-title'), 'Team handbook');
    await userEvent.click(page.getByTestId('wiki-save'));

    await expect.element(page.getByTestId('wiki-page-title')).toHaveTextContent('Team handbook');
    const [path, options] = xfetch.mock.calls.find(([, options]) => options?.method === 'PUT')!;
    expect(path).toBe('/api/projects/p/wiki/pages/a');
    expect(options.body.version).toBe(3);
  });

  it('shows what someone else saved first, and saves over it only when told to', async () => {
    let conflicts = true;
    const { xfetch, change } = setup({
      pageId: 'a',
      save: () => {
        if (conflicts) {
          conflicts = false;
          change({ version: 4, bodyHtml: '<p>Their words</p>' });
          return Promise.reject([new Error('conflict'), { status: 409 }]);
        }
        return ok({ ...handbook, version: 5, title: 'Mine' });
      },
    });

    await userEvent.click(page.getByTestId('wiki-edit'));
    await userEvent.fill(page.getByTestId('wiki-title'), 'Mine');
    await userEvent.click(page.getByTestId('wiki-save'));

    await expect.element(page.getByTestId('wiki-their-version')).toHaveTextContent('Their words');
    await expect.element(page.getByTestId('wiki-title')).toHaveValue('Mine');
    expect(page.getByTestId('wiki-save').query()).toBeNull();

    await userEvent.click(page.getByTestId('wiki-save-over'));
    await expect.element(page.getByTestId('wiki-page-title')).toHaveTextContent('Mine');
    const saves = xfetch.mock.calls.filter(([, options]) => options?.method === 'PUT');
    expect(saves.map(([, options]) => options.body.version)).toEqual([3, 4]);
  });

  it('keeps images in the wiki, and waits for them before saving', async () => {
    AppConfig.FeatureProjectImageUploads = true;
    let finish = () => {};
    const { xfetch } = setup({
      pageId: 'a',
      save: () =>
        new Promise(resolve => {
          finish = () => resolve(ok({ id: 'img' }));
        }),
    });

    await userEvent.click(page.getByTestId('wiki-edit'));
    await expect.element(page.getByRole('textbox', { name: 'Page content' })).toBeVisible();
    await userEvent.click(page.getByRole('button', { name: 'Insert image' }));
    const input = page.getByLabelText('Image file');
    await userEvent.upload(input, new File(['<png>'], 'chart.png', { type: 'image/png' }));

    await vi.waitFor(() => expect(xfetch.mock.calls.some(([path]) => path.endsWith('/wiki/files'))).toBe(true));
    await expect.element(page.getByTestId('wiki-save')).toBeDisabled();
    finish();
    await expect.element(page.getByTestId('wiki-save')).toBeEnabled();
    await expect
      .poll(() => document.querySelector('[contenteditable="true"] img')?.getAttribute('src'))
      .toBe('/api/projects/p/wiki/files/img');
    AppConfig.FeatureProjectImageUploads = false;
  });

  it('asks before giving up what was typed', async () => {
    setup({ pageId: 'a' });

    await userEvent.click(page.getByTestId('wiki-edit'));
    await userEvent.fill(page.getByTestId('wiki-title'), 'Changed');
    await userEvent.click(page.getByTestId('wiki-cancel'));
    await expect.element(page.getByRole('dialog')).toBeVisible();
    await userEvent.click(page.getByRole('button', { name: 'Discard' }));

    await expect.element(page.getByTestId('wiki-page-title')).toHaveTextContent('Handbook');
  });

  it('moves a page among its siblings and under the one above', async () => {
    const { xfetch } = setup({ pageId: 'a' });
    const moves = () =>
      xfetch.mock.calls.filter(([path]) => path.endsWith('/position')).map(([, options]) => options.body);

    await userEvent.click(page.getByTestId('wiki-organize'));
    await expect.element(page.getByRole('button', { name: 'Move up' })).toBeDisabled();
    await expect.element(page.getByRole('button', { name: 'Move out a level' })).toBeDisabled();
    await userEvent.click(page.getByRole('button', { name: 'Move down' }));

    await vi.waitFor(() => expect(moves()).toEqual([{ parentId: null, position: 1 }]));
  });

  it('moves a page to any place chosen from the tree, last among the pages there', async () => {
    const { xfetch, notifications } = setup({ pageId: 'b', start: { id: 'b', parentId: 'a', title: 'Onboarding' } });
    const moves = () =>
      xfetch.mock.calls.filter(([path]) => path.endsWith('/position')).map(([, options]) => options.body);

    await choose('wiki-organize', 'wiki-move-to');
    const places = page.getByTestId('wiki-move-places');
    await expect.element(places.getByRole('button', { name: 'Decisions' })).toBeEnabled();
    // where it is now can't be chosen
    await expect.element(places.getByRole('button', { name: 'Handbook (current location)' })).toBeDisabled();
    await userEvent.click(places.getByRole('button', { name: 'Decisions' }));

    await vi.waitFor(() => expect(moves()).toEqual([{ parentId: 'c', position: 0 }]));
    await vi.waitFor(() => expect(notifications.success).toHaveBeenCalledWith('Page moved.'));
    expect(page.getByTestId('wiki-move-places').query()).toBeNull();
  });

  it('moves a page to the top, and never offers it or those below it as its new parent', async () => {
    const { xfetch } = setup({ pageId: 'b', start: { id: 'b', parentId: 'a', title: 'Onboarding' } });

    await choose('wiki-organize', 'wiki-move-to');
    await userEvent.click(page.getByTestId('wiki-move-top'));

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/projects/p/wiki/pages/b/position', {
        method: 'PUT',
        body: { parentId: null, position: 2 },
      }),
    );
  });

  it('asks before a move takes a page out from under one that restricts it', async () => {
    const { xfetch, notifications } = setup({
      pageId: 'b',
      start: { id: 'b', parentId: 'a', title: 'Onboarding' },
      tree: [{ ...pages[0], restricted: true, restrictedHere: true }, { ...pages[1], restricted: true }, pages[2]],
    });
    const moved = () => xfetch.mock.calls.filter(([path]) => path.endsWith('/position'));

    await choose('wiki-organize', 'wiki-move-to');
    await userEvent.click(page.getByTestId('wiki-move-top'));
    await expect.element(page.getByText(/Handbook restricts who can read or change this page/)).toBeVisible();
    expect(moved()).toHaveLength(0);

    await userEvent.click(page.getByTestId('confirm-cancel'));
    expect(moved()).toHaveLength(0);
    await expect.element(page.getByTestId('wiki-move-places')).toBeVisible();

    await userEvent.click(page.getByTestId('wiki-move-top'));
    await userEvent.click(page.getByRole('button', { name: 'Move anyway' }));
    await vi.waitFor(() => expect(notifications.success).toHaveBeenCalledWith('Page moved.'));
    expect(moved()).toHaveLength(1);
  });

  it('says when only admins may put a page under a public link', async () => {
    const { notifications } = setup({
      pageId: 'b',
      start: { id: 'b', parentId: 'a', title: 'Onboarding' },
      save: () =>
        Promise.reject([
          new Error('no'),
          { status: 403, json: () => Promise.resolve({ error: 'WIKI_SHARED_ADMIN_ONLY' }) },
        ]),
    });

    await choose('wiki-organize', 'wiki-move-to');
    await userEvent.click(page.getByTestId('wiki-move-top'));

    await vi.waitFor(() =>
      expect(notifications.danger).toHaveBeenCalledWith(
        'Only admins can add pages under a publicly shared page in this wiki.',
      ),
    );
  });

  it('leaves out the page and those below it, and finds a place by its title', async () => {
    setup({ pageId: 'a' });

    await choose('wiki-organize', 'wiki-move-to');
    const places = page.getByTestId('wiki-move-places');
    await expect.element(places.getByRole('button', { name: 'Decisions' })).toBeVisible();
    expect(places.getByRole('button', { name: 'Onboarding' }).query()).toBeNull();
    expect(places.getByRole('button', { name: 'Handbook' }).query()).toBeNull();

    await userEvent.fill(page.getByLabelText('Search pages'), 'zzz');
    await expect.element(page.getByText('No pages match.')).toBeVisible();
    await userEvent.fill(page.getByLabelText('Search pages'), 'decis');
    await expect.element(places.getByRole('button', { name: 'Decisions' })).toBeVisible();
    expect(page.getByTestId('wiki-move-top').query()).toBeNull();
  });

  it('keeps the dialog open and says so when the move fails', async () => {
    const { notifications } = setup({
      pageId: 'b',
      start: { id: 'b', parentId: 'a', title: 'Onboarding' },
      save: () => Promise.reject([new Error('no'), { status: 500 }]),
    });

    await choose('wiki-organize', 'wiki-move-to');
    await userEvent.click(page.getByTestId('wiki-move-top'));

    await vi.waitFor(() => expect(notifications.danger).toHaveBeenCalledWith('The page could not be moved.'));
    await expect.element(page.getByTestId('wiki-move-places')).toBeVisible();
  });

  it('clones a page under a title that can be changed, and goes to the copy', async () => {
    const { xfetch, router, notifications } = setup({
      pageId: 'c',
      start: { id: 'c', parentId: null, title: 'Decisions' },
      save: () => ok({ ...handbook, id: 'copy', title: 'Copy of Decisions' }),
    });

    await choose('wiki-organize', 'wiki-clone');
    await expect.element(page.getByLabelText('Title of the copy')).toHaveValue('Copy of Decisions');
    // a page with nothing below it has nothing more to ask
    expect(page.getByLabelText('Also clone the pages below it').query()).toBeNull();
    await userEvent.fill(page.getByLabelText('Title of the copy'), 'Decisions, again');
    await userEvent.click(page.getByTestId('wiki-clone-submit'));

    await vi.waitFor(() => expect(router.route).toHaveBeenCalledWith('/projects/p/wiki/copy'));
    expect(xfetch).toHaveBeenCalledWith('/api/projects/p/wiki/pages/c/clone', {
      method: 'POST',
      body: { title: 'Decisions, again', includeChildren: false },
    });
    expect(notifications.success).toHaveBeenCalledWith('Page cloned.');
  });

  it('clones the pages below too when asked', async () => {
    const { xfetch } = setup({ pageId: 'a', save: () => ok({ ...handbook, id: 'copy' }) });

    await choose('wiki-organize', 'wiki-clone');
    await userEvent.click(page.getByLabelText('Also clone the pages below it'));
    await userEvent.click(page.getByTestId('wiki-clone-submit'));

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/projects/p/wiki/pages/a/clone', {
        method: 'POST',
        body: { title: 'Copy of Handbook', includeChildren: true },
      }),
    );
  });

  it('says when the wiki has no room for the copy, and stays on the page', async () => {
    const { notifications, router } = setup({
      pageId: 'a',
      save: () => Promise.reject([new Error('full'), { status: 409 }]),
    });

    await choose('wiki-organize', 'wiki-clone');
    await userEvent.click(page.getByTestId('wiki-clone-submit'));

    await vi.waitFor(() => expect(notifications.danger).toHaveBeenCalledWith('The wiki has no room for the copy.'));
    expect(router.route).not.toHaveBeenCalled();
  });

  it('offers readers neither moving nor cloning', async () => {
    setup({ pageId: 'a', canWrite: false });

    await userEvent.click(page.getByTestId('wiki-more'));
    await expect.element(page.getByTestId('wiki-download')).toBeVisible();
    expect(page.getByTestId('wiki-organize').query()).toBeNull();
  });

  it('deletes after being sure, and says when others made a page below', async () => {
    const { notifications, router } = setup({
      pageId: 'a',
      save: () => Promise.reject([new Error('forbidden'), { status: 403 }]),
    });

    await choose('wiki-more', 'wiki-delete');
    await userEvent.click(page.getByTestId('confirm-confirm'));

    await vi.waitFor(() =>
      expect(notifications.danger).toHaveBeenCalledWith('Only admins can delete pages that others made.'),
    );
    expect(router.route).not.toHaveBeenCalled();
  });
});

describe('Wiki and Markdown', () => {
  it('saves a Markdown page from its source', async () => {
    const { xfetch } = setup({
      pageId: 'a',
      start: { format: 'markdown', markdown: '# source', bodyHtml: '<h1>source</h1>' },
    });

    await userEvent.click(page.getByTestId('wiki-edit'));
    await userEvent.fill(page.getByTestId('wiki-markdown'), '# changed');
    await userEvent.click(page.getByTestId('wiki-save'));

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/projects/p/wiki/pages/a', {
        method: 'PUT',
        body: { title: 'Handbook', format: 'markdown', bodyHtml: '', markdown: '# changed', version: 3 },
      }),
    );
  });

  it('imports a Markdown file as a page named after it', async () => {
    const { xfetch, router } = setup();

    await userEvent.upload(
      page.getByLabelText('Markdown file'),
      new File(['# Notes'], 'Meeting notes.md', { type: 'text/markdown' }),
    );

    await vi.waitFor(() => expect(router.route).toHaveBeenCalled());
    expect(xfetch).toHaveBeenCalledWith('/api/projects/p/wiki/pages', {
      body: { parentId: null, title: 'Meeting notes', format: 'markdown', markdown: '# Notes' },
    });
  });

  it('offers a page as a Markdown download, to readers too', async () => {
    const found = downloads();
    setup({ pageId: 'a', canWrite: false });

    await choose('wiki-more', 'wiki-download');

    expect(found).toEqual(['/api/projects/p/wiki/pages/a/markdown']);
    expect(page.getByTestId('wiki-import-export').query()).toBeNull();
  });

  it('takes the title and icon of an exported file, and leaves them out of the page', async () => {
    const { xfetch, router } = setup();

    await userEvent.upload(
      page.getByLabelText('Markdown file'),
      new File(['---\ntitle: "Handbook v2"\nicon: "📘"\n---\n\n# Notes'], 'handbook.md', { type: 'text/markdown' }),
    );

    await vi.waitFor(() => expect(router.route).toHaveBeenCalled());
    expect(xfetch).toHaveBeenCalledWith('/api/projects/p/wiki/pages', {
      body: { parentId: null, title: 'Handbook v2', format: 'markdown', markdown: '# Notes' },
    });
    expect(xfetch).toHaveBeenCalledWith(expect.stringMatching(/\/appearance$/), {
      method: 'PUT',
      body: { icon: '📘', cover: '' },
    });
  });

  it('exports a page with subpages for anyone who can read it, and not the whole wiki', async () => {
    const found = downloads();
    setup({ pageId: 'a', canWrite: false });

    await choose('wiki-more', 'wiki-export-page');

    expect(found).toEqual(['/api/projects/p/wiki/export?pageId=a']);
  });

  it('exports a page for Notion or Confluence, to readers too, with or without subpages', async () => {
    const found = downloads();
    setup({ pageId: 'a', canWrite: false });

    await choose('wiki-more', 'wiki-export-page-notion');
    await choose('wiki-more', 'wiki-export-page-confluence');

    expect(found).toEqual([
      '/api/projects/p/wiki/export?pageId=a&format=notion',
      '/api/projects/p/wiki/export?pageId=a&format=confluence',
    ]);
  });

  it('exports a page as an HTML site for readers, and the whole wiki for admins', async () => {
    const found = downloads();
    setup({ pageId: 'a', isAdmin: true });

    await choose('wiki-more', 'wiki-export-page-site');
    await userEvent.click(page.getByTestId('wiki-import-export'));
    await userEvent.click(page.getByTestId('wiki-export-site'));

    expect(found).toEqual([
      '/api/projects/p/wiki/export?pageId=a&format=html',
      '/api/projects/p/wiki/export?format=html',
    ]);
  });

  it('exports the whole wiki for Notion or Confluence for admins', async () => {
    const found = downloads();
    setup({ isAdmin: true });

    await userEvent.click(page.getByTestId('wiki-import-export'));
    await userEvent.click(page.getByTestId('wiki-export-notion'));
    await userEvent.click(page.getByTestId('wiki-import-export'));
    await userEvent.click(page.getByTestId('wiki-export-confluence'));

    expect(found).toEqual([
      '/api/projects/p/wiki/export?format=notion',
      '/api/projects/p/wiki/export?format=confluence',
    ]);
  });

  it('puts the import and the export of the whole wiki in one menu, the export and the import of Confluence for admins', async () => {
    const found = downloads();
    setup({ isAdmin: true });

    await userEvent.click(page.getByTestId('wiki-import-export'));
    await expect.element(page.getByTestId('wiki-import')).toBeVisible();
    await expect.element(page.getByTestId('wiki-import-confluence')).toBeVisible();
    await userEvent.click(page.getByTestId('wiki-export'));

    expect(found).toEqual(['/api/projects/p/wiki/export']);
  });

  it('leaves the export of the whole wiki and the import of Confluence to admins', async () => {
    setup();

    await userEvent.click(page.getByTestId('wiki-import-export'));
    await expect.element(page.getByTestId('wiki-import')).toBeVisible();
    expect(page.getByTestId('wiki-export').query()).toBeNull();
    expect(page.getByTestId('wiki-export-notion').query()).toBeNull();
    expect(page.getByTestId('wiki-export-confluence').query()).toBeNull();
    expect(page.getByTestId('wiki-export-site').query()).toBeNull();
    expect(page.getByTestId('wiki-import-confluence').query()).toBeNull();
  });
});

describe('Wiki recent changes', () => {
  afterEach(() => {
    localStorage.clear();
    window.history.replaceState(null, '', window.location.pathname);
  });

  const changes = () => page.getByRole('region', { name: 'Recent changes' });

  it('are at their own address, for viewers too', async () => {
    setup({ pageId: 'changes', canWrite: false });

    await expect.element(changes()).toBeVisible();
    await expect.element(link('Recent changes')).toHaveAttribute('aria-current', 'page');
    expect(page.getByTestId('wiki-missing').query()).toBeNull();
  });

  it('show with no page open once asked for', async () => {
    localStorage.setItem('wikiShowChanges:me:/api/projects/p', 'true');
    setup();

    await expect.element(changes()).toBeVisible();
  });

  it('are not shown with no page open unless asked for', async () => {
    setup();

    await expect.element(page.getByText('Choose a page to read it.')).toBeVisible();
    expect(changes().query()).toBeNull();
  });

  it('open a page in its history when linked to what changed', async () => {
    window.history.replaceState(null, '', `${window.location.pathname}?history`);
    setup({ pageId: 'a' });

    await expect.element(page.getByTestId('wiki-history')).toBeVisible();
    await userEvent.click(page.getByTestId('wiki-history-close'));

    await expect.element(page.getByTestId('wiki-body')).toBeVisible();
    expect(window.location.search).toBe('');
  });
});

describe('Wiki page tree', () => {
  it('moves a page dragged onto another under it, last among its pages', async () => {
    const { xfetch } = setup();

    await userEvent.dragAndDrop(link('Decisions'), link('Handbook'));

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/projects/p/wiki/pages/c/position', {
        method: 'PUT',
        body: { parentId: 'a', position: 1 },
      }),
    );
  });

  it('leaves the pages where they are for those who can only read', async () => {
    const { xfetch } = setup({ canWrite: false });

    await expect.element(link('Decisions')).not.toHaveAttribute('draggable');
    await userEvent.dragAndDrop(link('Decisions'), link('Handbook'));

    expect(xfetch).not.toHaveBeenCalledWith(expect.stringContaining('/position'), expect.anything());
  });

  it('says why a move was refused, and leaves the tree as it was', async () => {
    const { notifications } = setup({
      save: () => Promise.reject([new Error('no'), { json: () => Promise.resolve({ error: 'WIKI_PARENT_INVALID' }) }]),
    });

    await userEvent.dragAndDrop(link('Decisions'), link('Handbook'));

    await vi.waitFor(() =>
      expect(notifications.danger).toHaveBeenCalledWith('A page cannot go under itself or one of its own subpages.'),
    );
    expect(link('Decisions').element().closest('ul')?.closest('li')).toBeNull();
  });
});

describe('Wiki printing', () => {
  it('offers to print a page, to readers too, in the view that leaves the app out', async () => {
    setup({ pageId: 'a', canWrite: false });

    await choose('wiki-more', 'wiki-print-page');

    await expect.element(page.getByTestId('wiki-print')).toBeVisible();
    await expect.element(page.getByTestId('wiki-print').getByText('How we work')).toBeVisible();
    await userEvent.click(page.getByTestId('wiki-print-close'));
    expect(page.getByTestId('wiki-print').query()).toBeNull();
    expect(document.body.classList.contains('wiki-printing')).toBe(false);
  });

  it('prints the page open when the browser is asked to print', async () => {
    setup({ pageId: 'a' });
    await expect.element(page.getByTestId('wiki-body')).toBeVisible();

    window.dispatchEvent(new Event('beforeprint'));
    await expect.element(page.getByTestId('wiki-print')).toBeVisible();

    window.dispatchEvent(new Event('afterprint'));
    await vi.waitFor(() => expect(page.getByTestId('wiki-print').query()).toBeNull());
  });

  it('reads the pages below a page to print them with it, in the order of the tree', async () => {
    const { xfetch } = setup({ pageId: 'a' });

    await choose('wiki-more', 'wiki-print-subpages');

    await expect.element(page.getByTestId('wiki-print')).toBeVisible();
    expect(xfetch).toHaveBeenCalledWith('/api/projects/p/wiki/pages/b', undefined);
    expect(document.querySelectorAll('.wiki-print-page')).toHaveLength(2);
  });

  it('offers the pages below a page only on a page that has them', async () => {
    setup({ pageId: 'c' });

    await userEvent.click(page.getByTestId('wiki-more'));
    await expect.element(page.getByTestId('wiki-print-page')).toBeVisible();
    expect(page.getByTestId('wiki-print-subpages').query()).toBeNull();
  });
});

describe('Wiki home and pinned pages', () => {
  it('opens on the home page when no page is named', async () => {
    const { xfetch } = setup({ home: 'c' });

    await expect.element(page.getByTestId('wiki-page-title')).toHaveTextContent('c');
    expect(xfetch).toHaveBeenCalledWith('/api/projects/p/wiki/pages/c?recent=true', undefined);
    await expect.element(page.getByTestId('wiki-home')).toBeVisible();
  });

  it('opens on recent changes instead when the person chose that', async () => {
    localStorage.setItem('wikiShowChanges:me:/api/projects/p', 'true');
    setup({ home: 'c' });

    await expect.element(page.getByRole('region', { name: 'Recent changes' })).toBeVisible();
    localStorage.removeItem('wikiShowChanges:me:/api/projects/p');
  });

  it('lists pinned pages above the tree', async () => {
    setup({ pageId: 'a', pinned: ['c'] });

    await expect.element(page.getByTestId('wiki-pinned').getByRole('link', { name: 'Decisions' })).toBeVisible();
  });

  it('shows the breadcrumbs of a subpage', async () => {
    setup({ pageId: 'b', start: { id: 'b', parentId: 'a', title: 'Onboarding' } });

    await expect.element(page.getByTestId('wiki-breadcrumbs').getByRole('link', { name: 'Handbook' })).toBeVisible();
  });

  it('lets admins make the open page the home page and pin it', async () => {
    const { xfetch } = setup({ pageId: 'a', isAdmin: true });

    await choose('wiki-more', 'wiki-set-home');
    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/projects/p/wiki/home', { method: 'PUT', body: { pageId: 'a' } }),
    );

    await choose('wiki-more', 'wiki-pin');
    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/projects/p/wiki/pages/a/pin', {
        method: 'PUT',
        body: { pinned: true },
      }),
    );
  });

  it('does not offer them to anyone else', async () => {
    setup({ pageId: 'a', isAdmin: false });

    await userEvent.click(page.getByTestId('wiki-more'));
    expect(page.getByTestId('wiki-set-home').query()).toBeNull();
    expect(page.getByTestId('wiki-pin').query()).toBeNull();
  });
});

describe('Wiki restricted pages', () => {
  it('marks a restricted page, and lets those who may only read it do just that', async () => {
    setup({ pageId: 'a', start: { restricted: true, readOnly: true } });

    await expect.element(page.getByTestId('wiki-page-restricted')).toBeVisible();
    await expect.element(page.getByTestId('wiki-page-read-only')).toHaveTextContent('only some people can change it');
    for (const id of ['wiki-edit', 'wiki-add-subpage', 'wiki-delete']) {
      expect(page.getByTestId(id).query()).toBeNull();
    }
  });

  it('does not mark a page that is open to everyone', async () => {
    setup({ pageId: 'a' });

    await expect.element(page.getByTestId('wiki-edit')).toBeVisible();
    expect(page.getByTestId('wiki-page-restricted').query()).toBeNull();
    expect(page.getByTestId('wiki-page-read-only').query()).toBeNull();
  });

  it('lets only admins and the owner of a page restrict it', async () => {
    setup({ pageId: 'a', start: { ownerId: 'someone' } });
    await userEvent.click(page.getByTestId('wiki-more'));
    expect(page.getByTestId('wiki-restrictions').query()).toBeNull();
  });

  it('lets the owner restrict a page', async () => {
    setup({ pageId: 'a', start: { ownerId: 'me' } });

    await choose('wiki-more', 'wiki-restrictions');
    await expect.element(page.getByTestId('wiki-restriction')).toBeVisible();
  });

  it('lets an admin restrict a page, and marks it once it is', async () => {
    const { xfetch } = setup({
      pageId: 'a',
      isAdmin: true,
      start: { ownerId: 'someone' },
    });

    await choose('wiki-more', 'wiki-restrictions');
    await page.getByRole('radio', { name: 'Only the people chosen below' }).first().click();
    await page.getByTestId('wiki-restriction-save').click();

    await expect.element(page.getByTestId('wiki-page-restricted')).toBeVisible();
    expect(xfetch).toHaveBeenCalledWith(
      '/api/projects/p/wiki/pages/a/restriction',
      expect.objectContaining({ method: 'PUT', body: expect.objectContaining({ readRestricted: true }) }),
    );
  });
});
