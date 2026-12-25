import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';

import { user } from '../../stores';
import PublicLinks from './PublicLinks.svelte';

const link = (overrides = {}) => ({
  type: 'wiki_page',
  id: 'p1',
  name: 'Handbook',
  ownerType: 'team',
  ownerName: 'Platform',
  token: 'secret',
  subpages: true,
  lock: null,
  lockedByName: '',
  ...overrides,
});

const show = (links: unknown[]) => {
  user.create({ id: 'u1', name: 'Admin', rank: 'ADMIN' } as any);
  const xfetch = vi.fn((_endpoint: string, _options?: unknown) =>
    Promise.resolve(new Response(JSON.stringify({ data: links, meta: { count: links.length } }))),
  );
  render(PublicLinks, {
    xfetch: xfetch as any,
    router: { route: vi.fn() },
    notifications: { success: vi.fn(), danger: vi.fn() } as any,
  });

  return xfetch;
};

describe('PublicLinks', () => {
  it('lists what is public and locks it with a reason', async () => {
    const xfetch = show([link()]);

    await expect.element(page.getByText('Handbook')).toBeVisible();
    await expect.element(page.getByText('Platform')).toBeVisible();
    await expect
      .element(page.getByRole('link', { name: `${window.location.origin}/shared/wiki/secret` }))
      .toHaveAttribute('href', '/shared/wiki/secret');

    await page.getByTestId('public-link-lock').click();
    await expect.element(page.getByTestId('public-link-lock-save')).toBeDisabled();
    await page.getByLabelText('Reason', { exact: true }).fill(' spam ');
    await page.getByTestId('public-link-lock-save').click();

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/admin/public-links/wiki_page/p1/lock', {
        method: 'PUT',
        body: { reason: 'spam' },
      }),
    );
  });

  it('shows why something is locked and unlocks it', async () => {
    const xfetch = show([
      link({ token: '', lock: { reason: 'abuse', lockedAt: '2026-12-21T00:00:00Z' }, lockedByName: 'Sam' }),
    ]);

    await expect.element(page.getByText('abuse')).toBeVisible();
    await expect.element(page.getByText(/Locked by Sam on/)).toBeVisible();
    expect(page.getByRole('link', { name: /shared\/wiki/ }).query()).toBeNull();

    await page.getByTestId('public-link-unlock').click();

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/admin/public-links/wiki_page/p1/lock', { method: 'DELETE' }),
    );
  });

  it('filters by type and locked', async () => {
    const xfetch = show([]);
    await expect.element(page.getByText('Nothing found.')).toBeVisible();

    await page.getByTestId('public-link-type').selectOptions('roadmap');
    await page.getByTestId('public-link-locked').selectOptions('true');

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenLastCalledWith('/api/admin/public-links?limit=25&offset=0&type=roadmap&locked=true'),
    );
  });
});

describe('PublicLinks diagrams', () => {
  it('links a diagram’s public page', async () => {
    show([link({ type: 'diagram', name: 'Network', subpages: false })]);

    await expect.element(page.getByRole('cell', { name: 'Diagram', exact: true })).toBeVisible();
    await expect
      .element(page.getByRole('link', { name: `${window.location.origin}/shared/diagrams/secret` }))
      .toHaveAttribute('href', '/shared/diagrams/secret');
  });
});

describe('PublicLinks feedback portals', () => {
  it('shows what a feedback portal is set up to do and links its public page', async () => {
    show([
      link({
        type: 'feedback_portal',
        name: 'Website',
        token: 'acme',
        subpages: false,
        portal: { title: 'Ideas', requireLogin: true, moderated: true, posts: 7 },
      }),
    ]);

    await expect.element(page.getByText('Ideas')).toBeVisible();
    await expect.element(page.getByText('Sign-in required')).toBeVisible();
    await expect.element(page.getByText('Moderated')).toBeVisible();
    await expect.element(page.getByText('Posts: 7')).toBeVisible();
    await expect
      .element(page.getByRole('link', { name: `${window.location.origin}/feedback/acme` }))
      .toHaveAttribute('href', '/feedback/acme');
  });
});
