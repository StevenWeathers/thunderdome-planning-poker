import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';

import FeedbackPortalSettings from './FeedbackPortalSettings.svelte';

const notifications = () =>
  ({ success: vi.fn(), danger: vi.fn(), warning: vi.fn(), info: vi.fn(), show: vi.fn(), removeToast: vi.fn() }) as any;

const settings = (extra: object = {}) => ({
  projectId: 'p1',
  enabled: true,
  slug: 'acme',
  title: '',
  description: '',
  moderate: true,
  requireLogin: false,
  requireLoginLocked: false,
  categories: [],
  ...extra,
});

describe('FeedbackPortalSettings require sign in', () => {
  it('saves the choice of the portal', async () => {
    const xfetch = vi.fn(() =>
      Promise.resolve(new Response(JSON.stringify({ data: settings({ requireLogin: true }) }))),
    );
    render(FeedbackPortalSettings, {
      xfetch: xfetch as any,
      notifications: notifications(),
      projectPrefix: '/api/projects/p1',
      portal: settings(),
      onChange: vi.fn(),
    });

    const box = page.getByLabelText('Require sign in to submit feedback');
    await expect.element(box).not.toBeChecked();
    await userEvent.click(box);
    await userEvent.click(page.getByTestId('feedback-save'));

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith(
        '/api/projects/p1/feedback/portal',
        expect.objectContaining({ method: 'PUT', body: expect.objectContaining({ requireLogin: true }) }),
      ),
    );
  });

  it('shows it on and locked when the instance requires it, and keeps the portal choice', async () => {
    const xfetch = vi.fn(() => Promise.resolve(new Response(JSON.stringify({ data: settings() }))));
    render(FeedbackPortalSettings, {
      xfetch: xfetch as any,
      notifications: notifications(),
      projectPrefix: '/api/projects/p1',
      portal: settings({ requireLoginLocked: true }),
      onChange: vi.fn(),
    });

    const box = page.getByLabelText('Require sign in to submit feedback');
    await expect.element(box).toBeChecked();
    await expect.element(box).toBeDisabled();
    await expect
      .element(page.getByTestId('feedback-require-login-help'))
      .toHaveTextContent('requires sign in on every portal');

    await userEvent.click(page.getByTestId('feedback-save'));
    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith(
        '/api/projects/p1/feedback/portal',
        expect.objectContaining({ body: expect.objectContaining({ requireLogin: false }) }),
      ),
    );
  });
});

describe('FeedbackPortalSettings locked by an admin', () => {
  const lock = { reason: 'spam links', lockedAt: '2026-12-21T00:00:00Z' };
  const show = (extra: object, xfetch = vi.fn()) =>
    render(FeedbackPortalSettings, {
      xfetch: xfetch as any,
      notifications: notifications(),
      projectPrefix: '/api/projects/p1',
      portal: settings({ lock, ...extra }),
      onChange: vi.fn(),
    });

  it('says why and offers no public link', async () => {
    show({ enabled: false });

    await expect.element(page.getByTestId('share-locked')).toHaveTextContent('spam links');
    await expect.element(page.getByLabelText('Turn on the public feedback portal')).toBeDisabled();
    expect(page.getByTestId('feedback-link').query()).toBeNull();
  });

  it('lets a portal that is on be turned off', async () => {
    show({ enabled: true });

    await expect.element(page.getByLabelText('Turn on the public feedback portal')).toBeEnabled();
    expect(page.getByTestId('feedback-link').query()).toBeNull();
  });
});

describe('FeedbackPortalSettings locked while open', () => {
  it('gets the lock and its reason when saving is refused', async () => {
    const locked = settings({ enabled: false, lock: { reason: 'spam', lockedAt: '2026-12-21T00:00:00Z' } });
    const xfetch = vi.fn((_url: string, options?: { method?: string }) =>
      options?.method === 'PUT'
        ? Promise.reject([new Error(), new Response(JSON.stringify({ error: 'PUBLIC_LINK_LOCKED' }), { status: 403 })])
        : Promise.resolve(new Response(JSON.stringify({ data: locked }))),
    );
    const onChange = vi.fn();
    render(FeedbackPortalSettings, {
      xfetch: xfetch as any,
      notifications: notifications(),
      projectPrefix: '/api/projects/p1',
      portal: settings({ enabled: false }),
      onChange,
    });

    await userEvent.click(page.getByTestId('feedback-save'));

    await vi.waitFor(() => expect(onChange).toHaveBeenCalledWith(locked));
  });
});
