import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import WikiShare from './WikiShare.svelte';

const ok = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) });

describe('sharing a wiki page', () => {
  it('makes a link, and takes it away', async () => {
    const xfetch = vi.fn((_: string, options?: any) => ok({ token: options?.method === 'POST' ? 'abc' : '' }));
    const onChange = vi.fn();
    render(WikiShare, {
      path: '/api/teams/1/wiki/pages/p/share',
      settingsPath: '/api/teams/1/wiki/share/settings',
      xfetch: xfetch as any,
      notifications: { danger: vi.fn(), success: vi.fn() } as any,
      onChange,
      toggleClose: vi.fn(),
    });

    await page.getByRole('button', { name: 'Create link' }).click();
    await expect
      .element(page.getByRole('textbox', { name: 'Link' }))
      .toHaveValue(`${window.location.origin}/shared/wiki/abc`);
    expect(onChange).toHaveBeenLastCalledWith(true);

    await page.getByRole('button', { name: 'Stop sharing' }).click();
    await expect.element(page.getByRole('button', { name: 'Create link' })).toBeVisible();
    expect(onChange).toHaveBeenLastCalledWith(false);
  });
});

describe('sharing a wiki page with its sub pages', () => {
  function setup(share: object = { token: '', subpages: false }, adminOnly = false) {
    const xfetch = vi.fn((path: string, options?: any) => {
      if (path.endsWith('/share/settings')) {
        return ok({ adminOnly });
      }
      return ok(options?.method === 'POST' ? { token: 'abc', subpages: options.body.subpages } : share);
    });
    render(WikiShare, {
      path: '/api/teams/1/wiki/pages/p/share',
      settingsPath: '/api/teams/1/wiki/share/settings',
      xfetch: xfetch as any,
      notifications: { danger: vi.fn(), success: vi.fn() } as any,
      onChange: vi.fn(),
      toggleClose: vi.fn(),
    });
    return xfetch;
  }

  it('shares only the page unless asked', async () => {
    const xfetch = setup();

    await expect.element(page.getByRole('radio', { name: 'This page', exact: true })).toBeChecked();
    await page.getByRole('button', { name: 'Create link' }).click();

    expect(xfetch).toHaveBeenCalledWith('/api/teams/1/wiki/pages/p/share', {
      method: 'POST',
      body: { subpages: false },
    });
  });

  it('shares the page and its sub pages when chosen', async () => {
    const xfetch = setup();

    await page.getByRole('radio', { name: 'This page and its sub pages' }).click();
    await expect.element(page.getByText(/nothing above or outside it/)).toBeVisible();
    await page.getByRole('button', { name: 'Create link' }).click();

    expect(xfetch).toHaveBeenCalledWith('/api/teams/1/wiki/pages/p/share', {
      method: 'POST',
      body: { subpages: true },
    });
  });

  it('warns that anyone who can edit can add to what the link shows, until that is left to admins', async () => {
    const xfetch = setup({ token: 'abc', subpages: true });

    await expect.element(page.getByTestId('wiki-share-subpages-warning')).toBeVisible();
    await page.getByRole('checkbox', { name: 'Only admins can add pages under publicly shared pages' }).click();

    expect(xfetch).toHaveBeenCalledWith('/api/teams/1/wiki/share/settings', {
      method: 'PUT',
      body: { adminOnly: true },
    });
    await expect.element(page.getByTestId('wiki-share-subpages-warning')).not.toBeInTheDocument();
  });

  it('shows a wiki that leaves it to admins, without the warning', async () => {
    setup({ token: 'abc', subpages: true }, true);

    await expect.element(page.getByTestId('wiki-share-admin-only')).toBeChecked();
    expect(page.getByTestId('wiki-share-subpages-warning').query()).toBeNull();
  });

  it('shows what a link already shares, and keeps the choice for a new one', async () => {
    const xfetch = setup({ token: 'abc', subpages: true });

    await expect.element(page.getByRole('radio', { name: 'This page and its sub pages' })).toBeChecked();
    await page.getByRole('button', { name: 'New link' }).click();

    expect(xfetch).toHaveBeenLastCalledWith('/api/teams/1/wiki/pages/p/share', {
      method: 'POST',
      body: { subpages: true },
    });
  });
});

describe('sharing a wiki page an admin has locked', () => {
  it('says why, and offers only to stop sharing', async () => {
    const onChange = vi.fn();
    const xfetch = vi.fn((path: string, _?: unknown) =>
      ok(path.endsWith('/settings') ? {} : { token: 'abc', locked: true, lockReason: 'abusive content' }),
    );
    render(WikiShare, {
      path: '/api/teams/1/wiki/pages/p/share',
      settingsPath: '/api/teams/1/wiki/share/settings',
      xfetch: xfetch as any,
      notifications: { danger: vi.fn(), success: vi.fn() } as any,
      onChange,
      toggleClose: vi.fn(),
    });

    await expect.element(page.getByTestId('share-locked')).toHaveTextContent('Reason: abusive content');
    await expect.element(page.getByRole('button', { name: 'Stop sharing' })).toBeVisible();
    expect(page.getByRole('button', { name: 'Create a new link' }).query()).toBeNull();
    expect(page.getByRole('textbox', { name: 'Link' }).query()).toBeNull();
  });
});
