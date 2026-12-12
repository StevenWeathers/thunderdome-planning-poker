import { afterEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';

import { AppConfig } from '../../config';
import { user } from '../../stores';
import Dashboard from '../Dashboard.svelte';

const notifications = () =>
  ({ success: vi.fn(), danger: vi.fn(), warning: vi.fn(), info: vi.fn(), show: vi.fn(), removeToast: vi.fn() }) as any;
// the user is not verified, whatever else is asked for
const xfetch = () =>
  vi.fn((endpoint: string) =>
    Promise.resolve(
      new Response(
        JSON.stringify({
          data: endpoint.endsWith('/api/users/u1') || endpoint === '/api/users/u1' ? { verified: false } : [],
          meta: { count: 0 },
        }),
      ),
    ),
  );

describe('Dashboard unverified email banner', () => {
  afterEach(() => {
    delete AppConfig.RequireVerifiedEmail;
    user.delete();
  });

  it('is shown to a registered user who has not verified when the instance asks for it', async () => {
    AppConfig.RequireVerifiedEmail = true;
    user.create({ id: 'u1', name: 'Thor', rank: 'REGISTERED', verified: false } as any);
    render(Dashboard, { xfetch: xfetch(), notifications: notifications(), router: { route: vi.fn() } });

    await expect.element(page.getByTestId('unverified-email-banner')).toBeInTheDocument();
  });

  it('is not shown when the instance does not ask for it', async () => {
    user.create({ id: 'u1', name: 'Thor', rank: 'REGISTERED', verified: false } as any);
    render(Dashboard, { xfetch: xfetch(), notifications: notifications(), router: { route: vi.fn() } });

    await expect.element(page.getByRole('heading', { level: 1 })).toBeInTheDocument();
    expect(page.getByTestId('unverified-email-banner').query()).toBeNull();
  });
});
