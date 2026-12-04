import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import ItemCodeLinks from './ItemCodeLinks.svelte';

const now = new Date().toISOString();

const links = [
  {
    id: 'l1',
    itemId: 'i1',
    kind: 'pullRequest',
    repository: 'org/repo',
    reference: '42',
    url: 'https://git.example.com/org/repo/pull/42',
    title: 'Add the votes',
    status: 'merged',
    author: 'Ann',
    branch: 'td-1',
    createdAt: now,
    updatedAt: now,
  },
  {
    id: 'l2',
    itemId: 'i1',
    kind: 'commit',
    repository: 'org/repo',
    reference: 'abcdef1234567890',
    url: 'https://git.example.com/org/repo/commit/abcdef1234567890',
    title: 'TD-1 fix the vote',
    status: '',
    author: '',
    branch: 'td-1',
    createdAt: now,
    updatedAt: now,
  },
];

function setup(data: unknown[] = links, fail = false) {
  const xfetch = vi.fn((_: string) =>
    fail ? Promise.reject(new Error('down')) : Promise.resolve({ json: () => Promise.resolve({ data }) } as Response),
  );
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  render(ItemCodeLinks, { xfetch, notifications, projectPrefix: '/api/projects/p1', itemId: 'i1' });

  return { xfetch, notifications };
}

describe('ItemCodeLinks', () => {
  it('lists commits and pull requests, opening each in a new tab without access to this page', async () => {
    const { xfetch } = setup();

    const pr = page.getByTestId('item-code-link').first();
    const link = pr.getByRole('link', { name: 'Add the votes' });
    await expect.element(link).toHaveAttribute('href', 'https://git.example.com/org/repo/pull/42');
    await expect.element(link).toHaveAttribute('target', '_blank');
    await expect.element(link).toHaveAttribute('rel', 'noopener noreferrer nofollow');
    await expect.element(pr).toHaveTextContent('#42');
    await expect.element(pr).toHaveTextContent('Ann');
    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/items/i1/code-links');
  });

  it('shows the state of a pull request, and a commit by the start of its hash', async () => {
    setup();

    await expect.element(page.getByTestId('item-code-link-status')).toHaveTextContent('Merged');
    expect(page.getByTestId('item-code-link-status').elements()).toHaveLength(1);
    await expect.element(page.getByTestId('item-code-link').nth(1)).toHaveTextContent('abcdef1');
    await expect.element(page.getByTestId('item-code-link').nth(1)).not.toHaveTextContent('abcdef12');
  });

  it('shows nothing for an item without commits or pull requests', async () => {
    const { xfetch } = setup([]);

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalled());
    expect(page.getByTestId('item-code-links').query()).toBeNull();
  });

  it('tells when they could not be loaded', async () => {
    const { notifications } = setup([], true);

    await vi.waitFor(() =>
      expect(notifications.danger).toHaveBeenCalledWith('Failed to load commits and pull requests.'),
    );
  });
});
