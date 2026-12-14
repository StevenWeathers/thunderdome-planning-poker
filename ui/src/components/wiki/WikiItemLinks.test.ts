import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import ItemWikiPages from '../workitem/ItemWikiPages.svelte';
import { linkItemKeys } from './itemLinks';

const item = { id: 'i1', key: 'TD-12', title: 'Fix the build', projectId: 'p1' };
const ok = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) });

describe('work item keys in wiki pages', () => {
  it('become links, except within links and code, and only for the items given', () => {
    const root = document.createElement('div');
    root.innerHTML =
      '<p>TD-12, then TD-12 and TD-99</p><p><a href="/x">TD-12</a> <code>TD-12</code></p><pre>TD-12</pre>';

    linkItemKeys(root, [item]);

    const links = [...root.querySelectorAll('a[title]')];
    expect(links.map(link => [link.getAttribute('href'), link.textContent])).toEqual([
      ['/projects/p1/items/i1', 'TD-12'],
      ['/projects/p1/items/i1', 'TD-12'],
    ]);
    expect(root.querySelector('p')!.textContent).toBe('TD-12, then TD-12 and TD-99');
    expect(root.querySelector('code a, pre a, a a')).toBeNull();
  });
});

describe('the wiki pages of a work item', () => {
  const setup = (data: unknown) => {
    const xfetch = vi.fn(() => ok(data));
    render(ItemWikiPages, {
      xfetch: xfetch as any,
      notifications: { danger: vi.fn() } as any,
      projectPrefix: '/api/projects/p1',
      itemId: 'i1',
    });
    return xfetch;
  };

  it('are listed with where each is', async () => {
    const xfetch = setup([
      { id: 'g1', title: 'Handbook', projectId: '', teamId: 't1', departmentId: '', organizationId: 'o1' },
    ]);

    await expect
      .element(page.getByRole('link', { name: 'Handbook' }))
      .toHaveAttribute('href', '/organization/o1/team/t1/wiki/g1');
    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/items/i1/wiki-pages');
  });

  it('take no room when there are none', async () => {
    const xfetch = setup([]);

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalled());
    expect(page.getByTestId('item-wiki-pages').query()).toBeNull();
  });
});
