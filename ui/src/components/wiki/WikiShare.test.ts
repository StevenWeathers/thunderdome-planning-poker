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
  function setup(share: object = { token: '', subpages: false }) {
    const xfetch = vi.fn((_: string, options?: any) =>
      ok(options?.method === 'POST' ? { token: 'abc', subpages: options.body.subpages } : share),
    );
    render(WikiShare, {
      path: '/api/teams/1/wiki/pages/p/share',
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
