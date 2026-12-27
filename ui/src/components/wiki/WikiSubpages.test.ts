import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { describe, expect, it } from 'vitest';
import WikiSubpages from './WikiSubpages.svelte';
import type { WikiPageSummary } from '../../types/wiki';

const pages = [
  { id: 'root', parentId: '', title: 'Runbooks', position: 0 },
  { id: 'b', parentId: 'root', title: 'Restore', position: 2, icon: '🔁' },
  { id: 'a', parentId: 'root', title: 'Deploy', position: 1 },
  { id: 'c', parentId: 'a', title: 'Roll back', position: 0 },
] as unknown as WikiPageSummary[];

describe('WikiSubpages', () => {
  it('links the pages directly under a page', async () => {
    render(WikiSubpages, { pages, pageId: 'root', basePath: '/wiki' });

    await expect.element(page.getByRole('link', { name: 'Deploy' })).toHaveAttribute('href', '/wiki/a');
    await expect.element(page.getByRole('link', { name: 'Restore' })).toHaveAttribute('href', '/wiki/b');
    await expect.element(page.getByRole('link', { name: 'Roll back' })).not.toBeInTheDocument();
  });

  it('is left out for a page with none under it', async () => {
    render(WikiSubpages, { pages, pageId: 'b', basePath: '/wiki' });

    await expect.element(page.getByTestId('wiki-subpages')).not.toBeInTheDocument();
  });
});
