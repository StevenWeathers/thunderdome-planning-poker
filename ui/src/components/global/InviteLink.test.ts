import { describe, it, expect, vi, afterEach } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import InviteLink from './InviteLink.svelte';

const url = 'https://example.com/storyboard/1';

describe('InviteLink', () => {
  afterEach(() => vi.restoreAllMocks());

  it('copies the link and says so', async () => {
    const write = vi.spyOn(navigator.clipboard, 'writeText').mockResolvedValue();
    render(InviteLink, { url });

    await expect.element(page.getByRole('textbox', { name: 'Share invite link' })).toHaveValue(url);
    await page.getByRole('button', { name: 'Copy invite link' }).click();

    expect(write).toHaveBeenCalledWith(url);
    await expect.element(page.getByRole('status')).toHaveTextContent('Invite Link copied to clipboard');
  });

  it('says when the link could not be copied', async () => {
    vi.spyOn(navigator.clipboard, 'writeText').mockRejectedValue(new Error('denied'));
    render(InviteLink, { url });

    await page.getByRole('button', { name: 'Copy invite link' }).click();

    await expect.element(page.getByRole('status')).toHaveTextContent("Couldn't copy invite link to clipboard");
  });
});
