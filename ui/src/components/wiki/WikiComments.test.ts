import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import WikiComments from './WikiComments.svelte';
import { user } from '../../stores';

const ok = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) });
const comment = {
  id: 'c',
  user_id: 'other',
  user_name: 'Kim',
  avatar: '',
  gravatarHash: '',
  pictureUrl: '',
  comment: '<p>Ship it?</p>',
  created_date: '2026-12-01T10:00:00Z',
  updated_date: '2026-12-01T10:00:00Z',
  parent_id: null,
  reactions: [],
};

function setup(canWrite: boolean, isAdmin: boolean) {
  user.create({ id: 'me', name: 'Me', rank: 'REGISTERED' });
  const xfetch = vi.fn((path: string, options?: any) =>
    options ? ok(null) : ok(path.endsWith('/comments') ? [comment] : []),
  );
  render(WikiComments, {
    path: '/api/teams/1/wiki',
    pageId: 'p',
    canWrite,
    isAdmin,
    xfetch: xfetch as any,
    notifications: { danger: vi.fn(), success: vi.fn() } as any,
  });
  return xfetch;
}

describe('wiki page comments', () => {
  it('are read by a viewer, who can change nothing', async () => {
    setup(false, false);

    await expect.element(page.getByRole('article', { name: /Kim/ })).toHaveTextContent('Ship it?');
    expect(page.getByTestId('comment-add').query()).toBeNull();
    expect(page.getByTestId('comment-reply').query()).toBeNull();
  });

  it('are deleted by an admin once confirmed, and read back', async () => {
    const xfetch = setup(true, true);

    await page.getByRole('button', { name: 'Delete', exact: true }).click();
    await page.getByRole('dialog').getByRole('button', { name: 'Delete', exact: true }).click();

    expect(xfetch).toHaveBeenCalledWith('/api/teams/1/wiki/comments/c', { method: 'DELETE' });
    await vi.waitFor(() => expect(xfetch.mock.calls.filter(call => call[0].endsWith('/comments'))).toHaveLength(2));
  });
});

describe('resolving threads', () => {
  const thread = (over: object) => ({ ...comment, ...over });
  const open = thread({ id: 'open', comment: '<p>Still to do</p>' });
  const done = thread({
    id: 'done',
    comment: '<p>All sorted</p>',
    resolvedAt: '2026-12-02T10:00:00Z',
    resolvedByName: 'Sam',
  });
  const reply = thread({ id: 'reply', parent_id: 'done', comment: '<p>Thanks</p>' });

  function setupThreads(canWrite: boolean) {
    user.create({ id: 'me', name: 'Me', rank: 'REGISTERED' });
    const xfetch = vi.fn((path: string, options?: any) =>
      options ? ok(null) : ok(path.endsWith('/comments') ? [open, done, reply] : []),
    );
    render(WikiComments, {
      path: '/api/teams/1/wiki',
      pageId: 'p',
      canWrite,
      isAdmin: false,
      xfetch: xfetch as any,
      notifications: { danger: vi.fn(), success: vi.fn() } as any,
    });
    return xfetch;
  }

  it('shows who resolved a thread, and when', async () => {
    setupThreads(true);

    await expect.element(page.getByTestId('comment-resolved')).toHaveTextContent(/Resolved by Sam on/);
    expect(page.getByTestId('comment-resolved').elements()).toHaveLength(1);
  });

  it('is done by those who can write, and undone', async () => {
    const xfetch = setupThreads(true);

    await page.getByRole('button', { name: 'Resolve', exact: true }).click();
    expect(xfetch).toHaveBeenCalledWith('/api/teams/1/wiki/comments/open/resolved', {
      method: 'PUT',
      body: { resolved: true },
    });
    await page.getByRole('button', { name: 'Reopen', exact: true }).click();
    expect(xfetch).toHaveBeenCalledWith('/api/teams/1/wiki/comments/done/resolved', {
      method: 'PUT',
      body: { resolved: false },
    });
  });

  it('is left to those who can write', async () => {
    setupThreads(false);

    await expect.element(page.getByTestId('comment-resolved')).toBeVisible();
    expect(page.getByTestId('comment-resolve').query()).toBeNull();
  });

  it('is filtered to open or resolved threads, replies going with their thread', async () => {
    setupThreads(true);
    await expect.element(page.getByTestId('wiki-comment-filter-open')).toHaveTextContent('Open (1)');

    await page.getByTestId('wiki-comment-filter-open').click();
    await expect.element(page.getByText('Still to do')).toBeVisible();
    expect(page.getByText('All sorted').query()).toBeNull();
    expect(page.getByText('Thanks').query()).toBeNull();

    await page.getByTestId('wiki-comment-filter-resolved').click();
    await expect.element(page.getByText('All sorted')).toBeVisible();
    await expect.element(page.getByText('Thanks')).toBeVisible();
    expect(page.getByText('Still to do').query()).toBeNull();

    await page.getByTestId('wiki-comment-filter-all').click();
    await expect.element(page.getByText('Still to do')).toBeVisible();
    await expect.element(page.getByText('All sorted')).toBeVisible();
  });
});

describe('comments about text in the page', () => {
  const anchored = (quote: string) => ({
    ...comment,
    id: 'a1',
    comment: '<p>Why May?</p>',
    anchor: { quote, prefix: '', suffix: '' },
  });

  function setupAnchored(quote: string) {
    user.create({ id: 'me', name: 'Me', rank: 'REGISTERED' });
    const body = document.createElement('div');
    body.innerHTML = '<p>Move the launch date to May.</p>';
    document.body.append(body);
    const xfetch = vi.fn((path: string, options?: any) =>
      options ? ok(null) : ok(path.endsWith('/comments') ? [anchored(quote)] : []),
    );
    const screen = render(WikiComments, {
      path: '/api/teams/1/wiki',
      pageId: 'p',
      canWrite: true,
      isAdmin: false,
      bodyRoot: body,
      bodyHtml: body.innerHTML,
      xfetch: xfetch as any,
      notifications: { danger: vi.fn(), success: vi.fn() } as any,
    });
    return { xfetch, body, screen };
  }

  it('marks the text in the page and leads to it from the thread', async () => {
    const { body } = setupAnchored('launch date');

    await expect.element(page.getByTestId('comment-anchor')).toHaveTextContent('launch date');
    await expect.element(page.getByTestId('comment-show-in-page')).toBeVisible();
    await vi.waitFor(() => expect((CSS as any).highlights.get('wiki-comment')?.size).toBe(1));
    expect([...(CSS as any).highlights.get('wiki-comment')][0].toString()).toBe('launch date');
    body.remove();
  });

  it('says so, rather than losing the comment, when the text is gone', async () => {
    const { body } = setupAnchored('a sentence that was deleted');

    await expect.element(page.getByTestId('comment-unanchored')).toBeVisible();
    await expect.element(page.getByText('Why May?')).toBeVisible();
    expect(page.getByTestId('comment-show-in-page').query()).toBeNull();
    expect((CSS as any).highlights.get('wiki-comment')?.size ?? 0).toBe(0);
    body.remove();
  });

  it('is written about the text selected in the page', async () => {
    const { xfetch, body } = setupAnchored('launch date');
    const text = body.querySelector('p')!.firstChild!;
    const range = document.createRange();
    range.setStart(text, 9);
    range.setEnd(text, 20);
    const selection = window.getSelection()!;
    selection.removeAllRanges();
    selection.addRange(range);
    document.dispatchEvent(new Event('selectionchange'));

    await page.getByTestId('wiki-comment-on-selection').click();
    await expect.element(page.getByTestId('wiki-comment-anchored-form')).toHaveTextContent('launch date');
    await userEvent.click(page.getByTestId('wiki-comment-anchored-form').getByRole('textbox'));
    await userEvent.keyboard('Needs a date');
    await userEvent.click(page.getByTestId('comment-submit'));

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/teams/1/wiki/pages/p/comments', {
        body: {
          comment: expect.stringContaining('Needs a date'),
          parentId: undefined,
          anchor: { quote: 'launch date', prefix: 'Move the ', suffix: ' to May.' },
        },
      }),
    );
    await expect.element(page.getByTestId('wiki-comment-anchored-form')).not.toBeInTheDocument();
    body.remove();
  });

  it('is not offered to a viewer', async () => {
    user.create({ id: 'me', name: 'Me', rank: 'REGISTERED' });
    const body = document.createElement('div');
    body.innerHTML = '<p>Move the launch date to May.</p>';
    document.body.append(body);
    render(WikiComments, {
      path: '/api/teams/1/wiki',
      pageId: 'p',
      canWrite: false,
      isAdmin: false,
      bodyRoot: body,
      bodyHtml: body.innerHTML,
      xfetch: vi.fn(() => ok([])) as any,
      notifications: { danger: vi.fn(), success: vi.fn() } as any,
    });
    const range = document.createRange();
    range.selectNodeContents(body.querySelector('p')!);
    window.getSelection()!.removeAllRanges();
    window.getSelection()!.addRange(range);
    document.dispatchEvent(new Event('selectionchange'));
    await new Promise(done => setTimeout(done, 50));

    expect(page.getByTestId('wiki-comment-on-selection').query()).toBeNull();
    body.remove();
  });
});
