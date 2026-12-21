import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';

import { user } from '../../../stores';
import User from './User.svelte';

const details = (overrides: Record<string, unknown> = {}) => ({
  id: 'u2',
  name: 'Loki',
  email: 'loki@example.com',
  rank: 'REGISTERED',
  verified: false,
  createdDate: '2026-01-01T00:00:00Z',
  updatedDate: '2026-01-01T00:00:00Z',
  lastActive: '2026-01-01T00:00:00Z',
  ...overrides,
});
const notifications = () =>
  ({ success: vi.fn(), danger: vi.fn(), warning: vi.fn(), info: vi.fn(), show: vi.fn(), removeToast: vi.fn() }) as any;
const apiFor = (userDetails: unknown, verify: () => Promise<Response> = () => Promise.resolve(new Response('{}'))) =>
  vi.fn((endpoint: string) => {
    if (endpoint === '/api/admin/users/u2/verify') {
      return verify();
    }
    if (endpoint === '/api/users/u2') {
      return Promise.resolve(new Response(JSON.stringify({ data: userDetails })));
    }
    // passkeys and anything else the page lists
    return Promise.resolve(new Response(JSON.stringify({ data: [], meta: { count: 0 } })));
  });

describe('Admin user page email verification', () => {
  beforeEach(() => user.create({ id: 'admin-id', name: 'Admin', rank: 'ADMIN' } as any));
  afterEach(() => user.delete());

  it('lets an admin mark an unverified email as verified', async () => {
    const xfetch = apiFor(details());
    const notes = notifications();
    render(User, { xfetch, router: { route: vi.fn() }, notifications: notes, userId: 'u2' });

    await userEvent.click(page.getByTestId('admin-verify-email'));

    await vi.waitFor(() => expect(notes.success).toHaveBeenCalledWith('Email marked as verified'));
    expect(xfetch).toHaveBeenCalledWith('/api/admin/users/u2/verify', { method: 'PATCH' });
    expect(page.getByTestId('admin-verify-email').query()).toBeNull();
  });

  it('says so when it could not be marked, and keeps the button', async () => {
    const xfetch = apiFor(details(), () => Promise.reject([new Error('boom'), new Response('{}', { status: 500 })]));
    const notes = notifications();
    render(User, { xfetch, router: { route: vi.fn() }, notifications: notes, userId: 'u2' });

    await userEvent.click(page.getByTestId('admin-verify-email'));

    await vi.waitFor(() => expect(notes.danger).toHaveBeenCalledTimes(1));
    expect(notes.success).not.toHaveBeenCalled();
    await expect.element(page.getByTestId('admin-verify-email')).toBeInTheDocument();
  });

  it('says from when last active is accurate', async () => {
    render(User, {
      xfetch: apiFor(details()),
      router: { route: vi.fn() },
      notifications: notifications(),
      userId: 'u2',
    });

    await expect.element(page.getByText(/only accurate from the release/)).toBeInTheDocument();
  });

  it('has no button for an email that is verified', async () => {
    const xfetch = apiFor(details({ verified: true }));
    render(User, { xfetch, router: { route: vi.fn() }, notifications: notifications(), userId: 'u2' });

    await expect.element(page.getByText('loki@example.com')).toBeInTheDocument();
    expect(page.getByTestId('admin-verify-email').query()).toBeNull();
  });

  it('has no button for a guest, who has no email', async () => {
    const xfetch = apiFor(details({ rank: 'GUEST', email: '' }));
    render(User, { xfetch, router: { route: vi.fn() }, notifications: notifications(), userId: 'u2' });

    await expect.element(page.getByText('Loki').first()).toBeInTheDocument();
    expect(page.getByTestId('admin-verify-email').query()).toBeNull();
  });
});
