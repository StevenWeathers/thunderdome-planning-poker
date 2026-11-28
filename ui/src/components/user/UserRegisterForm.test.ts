import { afterEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';

import { AppConfig } from '../../config';
import UserRegisterForm from './UserRegisterForm.svelte';

const props = () => ({
  notifications: { danger: vi.fn() } as any,
  handleGuestRegistration: vi.fn(),
  handleFullAccountRegistration: vi.fn(),
  fullOnly: true,
  isAdmin: true,
});

describe('UserRegisterForm', () => {
  afterEach(() => {
    delete AppConfig.MagicLinkRequired;
  });

  it('asks for a password', async () => {
    const { container } = render(UserRegisterForm, props());

    await expect.poll(() => container.querySelector('input[name="yourPassword1"]')).not.toBeNull();
    expect(container.querySelector('input[name="yourPassword2"]')).not.toBeNull();
  });

  it('creates an account without a password when magic links are required', async () => {
    AppConfig.MagicLinkRequired = true;
    const p = props();
    const { container } = render(UserRegisterForm, p);

    await userEvent.fill(page.getByPlaceholder('Enter your name'), 'Thor');
    await userEvent.fill(page.getByPlaceholder('Enter your email'), 'thor@example.com');
    expect(container.querySelector('input[type="password"]')).toBeNull();
    await userEvent.click(page.getByRole('button', { name: 'Create Account' }));

    expect(p.handleFullAccountRegistration).toHaveBeenCalledWith('Thor', 'thor@example.com', '', '');
  });
});
