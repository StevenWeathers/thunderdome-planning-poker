import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import SharedWikiPage from './SharedWikiPage.svelte';

const ok = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) });

describe('a shared wiki page', () => {
  it('shows what the link gives', async () => {
    const xfetch = vi.fn(() =>
      ok({ title: 'Handbook', icon: '', cover: '', bodyHtml: '<p>How we work</p>', updatedAt: '2026-12-01T10:00:00Z' }),
    );
    render(SharedWikiPage, { xfetch: xfetch as any, token: 'abc' });

    await expect.element(page.getByRole('heading', { level: 1 })).toHaveTextContent('Handbook');
    await expect.element(page.getByTestId('shared-wiki-body')).toHaveTextContent('How we work');
    expect(xfetch).toHaveBeenCalledWith('/api/shared/wiki-pages/abc');
  });

  it('says when the link no longer works', async () => {
    render(SharedWikiPage, { xfetch: (() => Promise.reject([new Error(), { status: 404 }])) as any, token: 'gone' });

    await expect.element(page.getByTestId('shared-wiki-missing')).toBeVisible();
  });
});
