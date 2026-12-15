import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import Wiki from './Wiki.svelte';

const handbook = {
  id: 'a',
  parentId: null,
  title: 'Handbook',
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
};

const ok = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) });

describe('leaving a wiki page whose comments are still on the way', () => {
  it('says nothing has gone wrong when they arrive', async () => {
    let arrive = () => {};
    const xfetch = vi.fn((path: string) => {
      if (path.endsWith('/comments')) {
        return new Promise(resolve => (arrive = () => resolve(ok([]))));
      }
      if (path.endsWith('/pages')) {
        return ok([handbook]);
      }
      // the page gone to never arrives, which leaves nothing shown
      return path.split('?')[0].endsWith('/pages/a') ? ok(handbook) : new Promise(() => {});
    });
    const danger = vi.fn();
    const screen = render(Wiki, {
      apiPrefix: '/api/projects/p',
      basePath: '/projects/p/wiki',
      pageId: 'a',
      canWrite: false,
      isAdmin: false,
      router: { route: vi.fn() },
      xfetch: xfetch as any,
      notifications: { danger, success: vi.fn() } as any,
    });
    await expect.element(page.getByTestId('wiki-comments')).toBeInTheDocument();

    await screen.rerender({ pageId: 'b' });
    await expect.element(page.getByTestId('wiki-comments')).not.toBeInTheDocument();
    arrive();
    await new Promise(done => setTimeout(done, 100));

    expect(danger).not.toHaveBeenCalled();
  });
});
