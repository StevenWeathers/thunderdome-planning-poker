import { afterEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';

import { AppConfig } from '../../../config';
import { takeTargetPage } from '../../../components/auth/magicLinkTarget';
import { user } from '../../../stores';
import Register from '../Register.svelte';

describe('Register Page with magic links required', () => {
  afterEach(() => {
    delete AppConfig.MagicLinkRequired;
    delete AppConfig.AllowRegistration;
    localStorage.clear();
    vi.restoreAllMocks();
  });

  it('asks the user to check their email instead of logging in', async () => {
    AppConfig.MagicLinkRequired = true;
    AppConfig.AllowRegistration = true;
    const create = vi.spyOn(user, 'create');
    const router = { route: vi.fn() };
    const xfetch = vi
      .fn()
      .mockResolvedValue(new Response(JSON.stringify({ data: { id: 'u1', email: 'thor@example.com' } })));
    render(Register, {
      xfetch,
      router,
      notifications: { danger: vi.fn() } as any,
      battleId: 'b1',
      retroId: null,
      storyboardId: null,
      orgInviteId: null,
      teamInviteId: null,
    });

    await userEvent.fill(page.getByPlaceholder('Enter your name'), 'Thor');
    await userEvent.fill(page.getByPlaceholder('Enter your email'), 'thor@example.com');
    await userEvent.click(page.getByRole('button', { name: 'Create Account' }));

    await expect.element(page.getByRole('status')).toHaveTextContent('We sent a link to thor@example.com');
    expect(create).not.toHaveBeenCalled();
    expect(router.route).not.toHaveBeenCalled();
    expect(takeTargetPage('', '/dashboard')).toContain('b1');
  });
});
