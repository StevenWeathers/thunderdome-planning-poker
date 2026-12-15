import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { afterEach, describe, expect, it, vi } from 'vitest';
import PrintView from './PrintView.svelte';

import type { PrintComment, PrintPage } from './wikiPrint';

afterEach(() => {
  document.documentElement.classList.remove('dark');
  vi.restoreAllMocks();
});

const one: PrintPage[] = [{ id: 'a', title: 'Handbook', icon: '📘', depth: 0, bodyHtml: '<p>How we work</p>' }];
const several: PrintPage[] = [
  ...one,
  {
    id: 'b',
    title: 'Onboarding',
    icon: '',
    depth: 1,
    bodyHtml: '<details><summary>More</summary><p>Hidden</p></details>',
  },
];

const comment = (over: Partial<PrintComment> = {}): PrintComment => ({
  id: 'c1',
  userName: 'Sam',
  createdAt: '2026-12-01T10:00:00Z',
  html: '<p>Looks right</p>',
  reply: false,
  resolved: false,
  ...over,
});

function setup(pages = one, props: Record<string, unknown> = {}) {
  const calls = {
    onClose: vi.fn(),
    onCommentsError: vi.fn(),
    loadComments: vi.fn(() => Promise.resolve([comment()])),
  };
  render(PrintView, { title: pages[0].title, pages, ...calls, ...props } as any);

  return calls;
}

describe('PrintView', () => {
  it('shows a page on its own, with no contents to choose', async () => {
    setup();

    await expect.element(page.getByRole('heading', { name: 'Handbook', level: 1 })).toBeVisible();
    await expect.element(page.getByText('How we work')).toBeVisible();
    expect(page.getByTestId('wiki-print-contents-option').query()).toBeNull();
  });

  it('covers the app while it is shown, so that printing leaves the app out, and gives the page back', async () => {
    document.documentElement.classList.add('dark');
    const { onClose } = setup();

    expect(document.body.classList.contains('wiki-printing')).toBe(true);
    expect(document.documentElement.classList.contains('dark')).toBe(false);
    expect(page.getByTestId('wiki-print').element().parentElement).toBe(document.body);

    await userEvent.click(page.getByTestId('wiki-print-close'));
    expect(onClose).toHaveBeenCalled();
  });

  it('prints with the browser', async () => {
    const print = vi.spyOn(window, 'print').mockImplementation(() => {});
    setup();

    await userEvent.click(page.getByTestId('wiki-print-now'));

    expect(print).toHaveBeenCalled();
  });

  it('closes with Escape', async () => {
    const { onClose } = setup();

    await userEvent.keyboard('{Escape}');

    expect(onClose).toHaveBeenCalled();
  });

  it('lists the pages of several as contents that lead to them, which can be left out', async () => {
    setup(several);

    await expect.element(page.getByRole('heading', { name: 'Handbook', level: 1 })).toBeVisible();
    const contents = page.getByRole('navigation', { name: 'Table of contents' });
    await expect.element(contents.getByRole('link', { name: 'Onboarding' })).toHaveAttribute('href', '#wiki-print-b');
    // each page is a section of the document below its title
    expect(document.getElementById('wiki-print-b')).not.toBeNull();

    await userEvent.click(page.getByTestId('wiki-print-contents-option'));
    expect(page.getByRole('navigation', { name: 'Table of contents' }).query()).toBeNull();
  });

  it('opens what folds away, and points links between the pages at each other', async () => {
    setup([
      ...several.slice(0, 1).map(p => ({
        ...p,
        bodyHtml: '<p><a href="/projects/p/wiki/00000000-0000-4000-8000-00000000000b">on</a></p>',
      })),
      { ...several[1], id: '00000000-0000-4000-8000-00000000000b' },
    ]);

    await vi.waitFor(() => expect(document.querySelector('.wiki-print-root details')?.hasAttribute('open')).toBe(true));
    await vi.waitFor(() =>
      expect(document.querySelector('.wiki-print-root p a')?.getAttribute('href')).toBe(
        '#wiki-print-00000000-0000-4000-8000-00000000000b',
      ),
    );
  });

  it('prints the comments of a page only when asked, replies and resolved threads marked', async () => {
    setup(one, {
      loadComments: vi.fn(() =>
        Promise.resolve([
          comment({ resolved: true }),
          comment({ id: 'c2', reply: true, html: '<p>Agreed</p>', resolved: true }),
        ]),
      ),
    });

    expect(page.getByTestId('wiki-print-comments').query()).toBeNull();
    await userEvent.click(page.getByTestId('wiki-print-comments-option'));

    await expect.element(page.getByText('Looks right')).toBeVisible();
    await expect.element(page.getByText('Agreed')).toBeVisible();
    await expect.element(page.getByText(/Sam · .* · resolved/).first()).toBeVisible();
  });

  it('says so when the comments cannot be had, and leaves them out', async () => {
    const { onCommentsError } = setup(one, { loadComments: vi.fn(() => Promise.reject(new Error('no'))) });

    await userEvent.click(page.getByTestId('wiki-print-comments-option'));

    await vi.waitFor(() => expect(onCommentsError).toHaveBeenCalled());
    await expect.element(page.getByTestId('wiki-print-comments-option')).not.toBeChecked();
  });

  it('prints a work-items block as the table it reads, and holds Print until it has', async () => {
    let arrive = () => {};
    const xfetch = vi.fn(
      () =>
        new Promise(resolve => {
          arrive = () =>
            resolve({
              json: () =>
                Promise.resolve({
                  data: [{ id: 'i1', key: 'TD-1', title: 'Fix it', projectId: 'p', status: 'Open', assignees: [] }],
                }),
            });
        }),
    );
    const pages: PrintPage[] = [
      {
        id: 'a',
        title: 'Status',
        icon: '',
        depth: 0,
        bodyHtml: '<pre data-language="work-items">project: TD\ncolumns: key, title</pre>',
      },
    ];
    setup(pages, { xfetch, apiPrefix: '/api/projects/p' });

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledWith('/api/projects/p/wiki/items?project=TD'));
    await expect.element(page.getByTestId('wiki-print-now')).toBeDisabled();
    arrive();

    await expect.element(page.getByTestId('wiki-item-row')).toBeVisible();
    await expect.element(page.getByTestId('wiki-print-now')).toBeEnabled();
    expect(document.querySelector('[data-testid="wiki-print"] pre')).toBeNull();
  });

  it('prints a key alone as a card from the items its page names', async () => {
    const pages: PrintPage[] = [
      {
        id: 'a',
        title: 'Status',
        icon: '',
        depth: 0,
        bodyHtml: '<p>TD-1</p>',
        items: [
          {
            id: 'i1',
            key: 'TD-1',
            title: 'Fix it',
            projectId: 'p',
            status: 'Open',
            statusCategory: 'todo',
            type: 'Bug',
            priority: 'High',
            assignees: [],
          },
        ],
      },
    ];
    setup(pages, { xfetch: vi.fn(), apiPrefix: '/api/projects/p' });

    await expect.element(page.getByTestId('wiki-item-card')).toHaveTextContent('Fix it');
  });
});
