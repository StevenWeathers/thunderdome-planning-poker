import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { afterEach, describe, expect, it, vi } from 'vitest';
import Wiki from './Wiki.svelte';
import { clearDrafts, draftKey, readDraft, writeDraft } from './drafts';

const handbook = {
  id: 'a',
  parentId: null,
  title: 'Handbook',
  position: 0,
  format: 'markdown',
  markdown: 'saved text',
  bodyHtml: '<p>saved text</p>',
  version: 3,
  createdById: 'u1',
  updatedByName: 'Sam',
  updatedAt: '2026-01-02T00:00:00Z',
};
// no one is logged in under test
const pageKey = draftKey('', '/api/teams/t', 'a');
const newKey = draftKey('', '/api/teams/t', null);

const ok = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) });

function setup({ pageId = 'a' as string | undefined, canWrite = true } = {}) {
  const xfetch = vi.fn((path: string, options?: any) => {
    if (options?.method === 'PUT' && options.body.version !== handbook.version) {
      return Promise.reject([new Error(), { status: 409 }]);
    }
    if (options?.body) {
      return ok({ ...handbook, ...options.body, version: 4 });
    }
    return ok(path.endsWith('/pages') ? [handbook] : handbook);
  });
  const view = render(Wiki, {
    apiPrefix: '/api/teams/t',
    basePath: '/team/t/wiki',
    pageId,
    canWrite,
    isAdmin: false,
    router: { route: vi.fn() },
    xfetch: xfetch as any,
    notifications: { danger: vi.fn(), success: vi.fn() } as any,
  });

  return { view, xfetch };
}

const draft = (title: string, version: number, markdown = 'typed before') => ({
  title,
  content: { format: 'markdown' as const, bodyHtml: '', markdown },
  version,
  parentId: null,
  savedAt: Date.now(),
});

const source = () => page.getByTestId('wiki-markdown');

describe('wiki drafts', () => {
  afterEach(() => localStorage.clear());

  it('keeps what is typed, and offers it after the page is left', async () => {
    const { view } = setup();
    await userEvent.click(page.getByTestId('wiki-edit'));
    await userEvent.fill(source(), 'not yet saved');

    await vi.waitFor(() => expect(readDraft(pageKey)?.content.markdown).toBe('not yet saved'));
    view.unmount();
    setup();

    await userEvent.click(page.getByTestId('wiki-draft-continue'));
    await expect.element(source()).toHaveValue('not yet saved');
    await expect.element(page.getByTestId('wiki-draft-restored')).toBeVisible();
  });

  it('keeps what was typed just before leaving, without waiting', async () => {
    const { view } = setup();
    await userEvent.click(page.getByTestId('wiki-edit'));
    await userEvent.fill(page.getByTestId('wiki-title'), 'Quickly');

    view.unmount();

    expect(readDraft(pageKey)?.title).toBe('Quickly');
  });

  it('starts Edit from the draft, so that it is not written over', async () => {
    writeDraft(pageKey, draft('Drafted', 3));
    setup();

    await userEvent.click(page.getByTestId('wiki-edit'));

    await expect.element(page.getByTestId('wiki-title')).toHaveValue('Drafted');
    await expect.element(source()).toHaveValue('typed before');
  });

  it('shows the newer version before a draft of an older one is saved over it', async () => {
    writeDraft(pageKey, draft('Drafted', 2));
    setup();

    await userEvent.click(page.getByTestId('wiki-draft-continue'));
    await expect.element(page.getByTestId('wiki-draft-restored')).toHaveTextContent('saved since');
    await userEvent.click(page.getByTestId('wiki-save'));

    await expect.element(page.getByTestId('wiki-their-version')).toBeVisible();
    expect(readDraft(pageKey)).not.toBeNull();
  });

  it('removes the draft once saved', async () => {
    writeDraft(pageKey, draft('Drafted', 3));
    const { xfetch } = setup();

    await userEvent.click(page.getByTestId('wiki-draft-continue'));
    await userEvent.click(page.getByTestId('wiki-save'));

    await expect.element(page.getByTestId('wiki-page-title')).toHaveTextContent('Drafted');
    expect(readDraft(pageKey)).toBeNull();
    expect(page.getByTestId('wiki-draft').query()).toBeNull();
    expect(xfetch).toHaveBeenCalledWith('/api/teams/t/wiki/pages/a', {
      method: 'PUT',
      body: { title: 'Drafted', format: 'markdown', bodyHtml: '', markdown: 'typed before', version: 3 },
    });
  });

  it('leaves alone what was opened while an earlier save finished', async () => {
    const { xfetch } = setup();
    const answer = xfetch.getMockImplementation()!;
    let finish = () => {};
    xfetch.mockImplementation((path: string, options?: any) =>
      options?.method === 'PUT'
        ? new Promise(resolve => (finish = () => resolve(answer(path, options))))
        : answer(path, options),
    );
    await userEvent.click(page.getByTestId('wiki-edit'));
    await userEvent.fill(source(), 'sent');
    await userEvent.click(page.getByTestId('wiki-save'));
    await userEvent.click(page.getByTestId('wiki-add-page'));
    await userEvent.fill(page.getByTestId('wiki-title'), 'Next one');
    await vi.waitFor(() => expect(readDraft(newKey)?.title).toBe('Next one'));

    finish();

    await vi.waitFor(() => expect(readDraft(pageKey)).toBeNull());
    await expect.element(page.getByTestId('wiki-title')).toHaveValue('Next one');
    expect(readDraft(newKey)?.title).toBe('Next one');
  });

  it('removes the draft when the changes are given up', async () => {
    setup();
    await userEvent.click(page.getByTestId('wiki-edit'));
    await userEvent.fill(source(), 'never mind');
    await vi.waitFor(() => expect(readDraft(pageKey)).not.toBeNull());

    await userEvent.click(page.getByTestId('wiki-cancel'));
    await userEvent.click(page.getByRole('button', { name: 'Discard' }));

    await expect.element(page.getByTestId('wiki-edit')).toBeVisible();
    expect(readDraft(pageKey)).toBeNull();
  });

  it('goes back to the saved page when a restored draft is discarded', async () => {
    writeDraft(pageKey, draft('Drafted', 3));
    setup();

    await userEvent.click(page.getByTestId('wiki-draft-continue'));
    await userEvent.click(page.getByTestId('wiki-draft-start-over'));
    await userEvent.click(page.getByRole('button', { name: 'Discard', exact: true }));

    await expect.element(source()).toHaveValue('saved text');
    await expect.element(page.getByTestId('wiki-title')).toHaveValue('Handbook');
    expect(readDraft(pageKey)).toBeNull();
  });

  it('offers a new page left unsaved, and can discard it unopened', async () => {
    writeDraft(newKey, draft('Ideas', 0));
    setup({ pageId: undefined });

    await expect.element(page.getByTestId('wiki-draft')).toHaveTextContent('unsaved new page');
    await userEvent.click(page.getByTestId('wiki-draft-discard'));
    await userEvent.click(page.getByRole('button', { name: 'Discard', exact: true }));

    await vi.waitFor(() => expect(page.getByTestId('wiki-draft').query()).toBeNull());
    expect(readDraft(newKey)).toBeNull();
  });

  it('offers readers nothing', async () => {
    writeDraft(pageKey, draft('Drafted', 3));
    setup({ canWrite: false });

    await expect.element(page.getByTestId('wiki-page-title')).toBeVisible();
    expect(page.getByTestId('wiki-draft').query()).toBeNull();
  });

  it('clears every draft, and nothing else', () => {
    writeDraft(pageKey, draft('One', 1));
    writeDraft(draftKey('u2', '/api/projects/p', null), draft('Two', 0));
    localStorage.setItem('theme', 'dark');

    clearDrafts();

    expect(Object.keys(localStorage)).toEqual(['theme']);
  });
});
