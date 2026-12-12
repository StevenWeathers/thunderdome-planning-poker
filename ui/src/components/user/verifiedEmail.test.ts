import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { get } from 'svelte/store';

import { user } from '../../stores';
import { refreshVerifiedEmail } from './verifiedEmail';

import type { SessionUser } from '../../types/user';

const registered = (overrides: Partial<SessionUser> = {}) =>
  ({
    id: 'u1',
    name: 'Thor',
    email: 'thor@example.com',
    rank: 'REGISTERED',
    verified: false,
    ...overrides,
  }) as SessionUser;
const respond = (data: any) => Promise.resolve(new Response(JSON.stringify({ data })));

describe('refreshVerifiedEmail', () => {
  beforeEach(() => user.delete());
  afterEach(() => user.delete());

  it('marks the user verified when the server says so', async () => {
    user.create(registered());
    const xfetch = vi.fn(() => respond({ verified: true }));

    await refreshVerifiedEmail(xfetch as any);

    expect(xfetch).toHaveBeenCalledWith('/api/users/u1');
    expect(get(user).verified).toBe(true);
  });

  it('leaves the user unverified when the server says so', async () => {
    user.create(registered());

    await refreshVerifiedEmail((() => respond({ verified: false })) as any);

    expect(get(user).verified).toBe(false);
  });

  it('keeps the rest of the user as it was', async () => {
    user.create(registered({ name: 'Odin' }));

    await refreshVerifiedEmail((() => respond({ verified: true })) as any);

    expect(get(user)).toMatchObject({ id: 'u1', name: 'Odin', email: 'thor@example.com', verified: true });
  });

  it('does not ask for a guest or when signed out', async () => {
    const xfetch = vi.fn(() => respond({ verified: true }));

    await refreshVerifiedEmail(xfetch as any);
    user.create(registered({ rank: 'GUEST' }));
    await refreshVerifiedEmail(xfetch as any);

    expect(xfetch).not.toHaveBeenCalled();
    expect(get(user).verified).toBe(false);
  });

  it('keeps what it had when the request fails', async () => {
    user.create(registered());

    await refreshVerifiedEmail((() => Promise.reject([new Error('boom'), new Response('', { status: 500 })])) as any);

    expect(get(user).verified).toBe(false);
  });

  it('keeps what it had when the response is not JSON', async () => {
    user.create(registered());

    await refreshVerifiedEmail((() => Promise.resolve(new Response('<html>'))) as any);

    expect(get(user).verified).toBe(false);
  });

  it('ignores an answer for someone who has since signed out or changed', async () => {
    user.create(registered());
    let finish: (r: Response) => void = () => {};
    const slow = new Promise<Response>(resolve => (finish = resolve));

    const pending = refreshVerifiedEmail((() => slow) as any);
    user.create(registered({ id: 'u2', name: 'Loki' }));
    finish(new Response(JSON.stringify({ data: { verified: true } })));
    await pending;

    expect(get(user)).toMatchObject({ id: 'u2', verified: false });

    user.create(registered());
    const later = new Promise<Response>(resolve => (finish = resolve));
    const second = refreshVerifiedEmail((() => later) as any);
    user.delete();
    finish(new Response(JSON.stringify({ data: { verified: true } })));
    await second;

    expect(get(user).id).toBeUndefined();
  });
});
