import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';

import DirectoryTree from './DirectoryTree.svelte';

const node = (id: string, name: string, reportCount = 0) => ({
  id,
  name,
  title: '',
  roles: ['Manager'],
  leads: [],
  reportCount,
  secondary: false,
});

function renderTree() {
  const data: Record<string, unknown> = {
    '/org/directory/tree': { nodes: [node('a', 'Ada', 1)], total: 1, unassignedTotal: 1 },
    '/org/directory/tree?parent=a': { nodes: [node('b', 'Bo')], total: 1 },
    '/org/directory/tree?parent=unassigned': { nodes: [node('c', 'Cy')], total: 1 },
    '/org/directory?search=bo': [{ id: 'b', name: 'Bo' }],
    '/org/directory/tree/path?userId=b': ['a', 'b'],
  };
  const xfetch = vi.fn((url: string) => Promise.resolve({ json: () => Promise.resolve({ data: data[url] }) }));
  render(DirectoryTree, {
    props: { xfetch: xfetch as any, notifications: { danger: vi.fn() } as any, apiPrefix: '/org' },
  });

  return xfetch;
}

describe('DirectoryTree', () => {
  it('loads a branch when it is opened and closes it again', async () => {
    const xfetch = renderTree();
    const toggle = page.getByRole('button', { name: 'Direct reports: 1: Ada' });

    await expect.element(page.getByText('Ada', { exact: true })).toBeVisible();
    expect(xfetch).toHaveBeenCalledTimes(1);

    await toggle.click();
    await expect.element(toggle).toHaveAttribute('aria-expanded', 'true');
    await expect.element(page.getByText('Bo', { exact: true })).toBeVisible();

    await toggle.click();
    await expect.element(page.getByText('Bo', { exact: true })).not.toBeInTheDocument();
  });

  it('lists people without a link apart', async () => {
    renderTree();

    await page.getByRole('button', { name: 'Unassigned (1)' }).click();

    await expect.element(page.getByText('Cy', { exact: true })).toBeVisible();
  });

  it('opens the way to a person who is searched for', async () => {
    renderTree();

    await page.getByTestId('org-chart-search').fill('bo');
    await page.getByRole('button', { name: 'Bo', exact: true }).click();

    await expect.element(page.getByText('Bo', { exact: true })).toBeVisible();
    await vi.waitFor(() => expect(document.activeElement?.id).toBe('org-node-b'));
  });
});
