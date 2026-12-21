import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';

import StoryboardShare from './StoryboardShare.svelte';

const respond = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) });
const notifications = { success: vi.fn(), danger: vi.fn(), warning: vi.fn(), info: vi.fn() };

const show = (xfetch: ReturnType<typeof vi.fn>) =>
  render(StoryboardShare, {
    xfetch: xfetch as any,
    notifications: notifications as any,
    storyboardId: 'board',
    toggleClose: vi.fn(),
  });

describe('StoryboardShare', () => {
  it('creates a link and then removes it', async () => {
    const xfetch = vi
      .fn()
      .mockImplementationOnce(() => respond({ token: '', canCreate: true }))
      .mockImplementationOnce(() => respond({ token: 'secret' }))
      .mockImplementationOnce(() => respond({}));
    show(xfetch);

    await page.getByTestId('storyboard-share-create').click();
    await expect
      .element(page.getByLabelText('View only link', { exact: true }))
      .toHaveValue(`${window.location.origin}/shared/storyboards/secret`);
    expect(xfetch).toHaveBeenLastCalledWith('/api/storyboards/board/share', { method: 'POST' });

    await page.getByTestId('storyboard-share-stop').click();
    await expect.element(page.getByTestId('storyboard-share-create')).toBeVisible();
    expect(xfetch).toHaveBeenLastCalledWith('/api/storyboards/board/share', { method: 'DELETE' });
  });

  it('offers only removal to those who cannot create', async () => {
    show(vi.fn(() => respond({ token: 'secret', canCreate: false })));

    await expect.element(page.getByTestId('storyboard-share-stop')).toBeVisible();
    expect(page.getByTestId('storyboard-share-new').query()).toBeNull();
  });

  it('says when a subscription is needed', async () => {
    show(vi.fn(() => respond({ token: '', canCreate: false, needsSubscription: true })));

    await expect.element(page.getByTestId('storyboard-share-subscription')).toBeVisible();
    expect(page.getByTestId('storyboard-share-create').query()).toBeNull();
  });

  it('shows nothing of the link to someone who may not manage it', async () => {
    show(vi.fn(() => Promise.reject([new Error('no'), { status: 403 }])));

    await expect.element(page.getByTestId('storyboard-share-forbidden')).toBeVisible();
    expect(page.getByLabelText('View only link', { exact: true }).query()).toBeNull();
  });
});

describe('StoryboardShare while an admin has locked sharing', () => {
  it('says why, and offers only to remove the link', async () => {
    show(vi.fn(() => respond({ token: 'secret', canCreate: false, locked: true, lockReason: 'spam links' })));

    await expect.element(page.getByTestId('share-locked')).toHaveTextContent('Reason: spam links');
    await expect.element(page.getByTestId('storyboard-share-stop')).toBeVisible();
    expect(page.getByTestId('storyboard-share-new').query()).toBeNull();
    expect(page.getByLabelText('View only link', { exact: true }).query()).toBeNull();
  });

  it('shows the lock when it was made after the link was looked at', async () => {
    const refused = { status: 403, json: () => Promise.resolve({ error: 'PUBLIC_LINK_LOCKED' }) };
    const xfetch = vi
      .fn()
      .mockImplementationOnce(() => respond({ token: '', canCreate: true }))
      .mockImplementationOnce(() => Promise.reject([new Error('no'), refused]))
      .mockImplementationOnce(() => respond({ token: '', canCreate: false, locked: true, lockReason: 'abuse' }));
    show(xfetch);

    await page.getByTestId('storyboard-share-create').click();

    await expect.element(page.getByTestId('share-locked')).toHaveTextContent('abuse');
  });
});
