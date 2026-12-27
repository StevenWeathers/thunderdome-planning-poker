import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import WikiSearch from './WikiSearch.svelte';

function show(found: unknown[] = [], fail = false) {
  const xfetch = vi.fn((url: string) => {
    if (fail && url.includes('/wiki/search')) return Promise.reject([new Error(), { status: 500 }]);
    const data = url.includes('/wiki/search')
      ? found
      : url.includes('/wiki/questions')
        ? [{ id: 'q', title: 'How do we deploy?', answerCount: 1 }]
        : [];

    return Promise.resolve({ json: () => Promise.resolve({ data, meta: { count: data.length } }) });
  });
  const notifications = { danger: vi.fn() };
  const onSearching = vi.fn();
  render(WikiSearch, {
    apiPrefix: '/api/projects/p',
    basePath: '/wiki',
    people: [{ id: 'sam', name: 'Sam' }],
    xfetch: xfetch as any,
    notifications: notifications as any,
    onSearching,
  });

  return { xfetch, notifications, onSearching };
}

const urls = (xfetch: ReturnType<typeof vi.fn>) => xfetch.mock.calls.map(call => String(call[0]));

describe('WikiSearch', () => {
  it('finds pages and questions with the words, and clears', async () => {
    const { xfetch, onSearching } = show([{ id: 'a', title: 'Deploy runbook', snippet: '' }]);

    await page.getByTestId('wiki-search').fill(' deploy ');

    await expect.element(page.getByTestId('wiki-search-result')).toHaveAttribute('href', '/wiki/a');
    await expect.element(page.getByTestId('wiki-search-question')).toHaveTextContent('How do we deploy?');
    expect(urls(xfetch)).toContain('/api/projects/p/wiki/search?limit=20&q=deploy');
    expect(onSearching).toHaveBeenLastCalledWith(true);

    await page.getByTestId('wiki-search-clear').click();
    await expect.element(page.getByTestId('wiki-search-results')).not.toBeInTheDocument();
    expect(onSearching).toHaveBeenLastCalledWith(false);
  });

  it('searches by owner and state of sign-off without any words, for pages alone', async () => {
    const { xfetch } = show();

    await page.getByTestId('wiki-search-filters').click();
    await page.getByTestId('wiki-search-owner').selectOptions('sam');
    await page.getByTestId('wiki-search-approval').selectOptions('approved');

    await expect.element(page.getByText('No pages match.')).toBeInTheDocument();
    expect(urls(xfetch)).toContain('/api/projects/p/wiki/search?limit=20&ownerId=sam&approval=approved');
    expect(urls(xfetch).some(url => url.includes('/wiki/questions'))).toBe(false);
  });

  it('says when the search fails', async () => {
    const { notifications } = show([], true);

    await page.getByTestId('wiki-search').fill('deploy');

    await vi.waitFor(() => expect(notifications.danger).toHaveBeenCalled());
  });
});
