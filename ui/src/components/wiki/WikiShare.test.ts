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
