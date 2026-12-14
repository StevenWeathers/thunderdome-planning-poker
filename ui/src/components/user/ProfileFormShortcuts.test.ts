import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import ProfileForm from './ProfileForm.svelte';

const profile = (singleKeyShortcutsDisabled: boolean) => ({
  id: 'u1',
  rank: 'GUEST',
  name: 'Sam',
  email: '',
  company: '',
  country: '',
  jobTitle: '',
  notificationsEnabled: true,
  avatar: '',
  gravatarHash: '',
  verified: false,
  theme: 'auto',
  singleKeyShortcutsDisabled,
});

describe('ProfileForm single key shortcuts', () => {
  it.each([false, true])('saves the choice made, having been %s', async disabled => {
    const handleUpdate = vi.fn();
    render(ProfileForm, {
      profile: profile(disabled),
      handleUpdate,
      notifications: { danger: vi.fn() } as any,
      xfetch: vi.fn() as any,
    });

    await userEvent.click(page.getByText('Single key shortcuts', { exact: true }));
    (document.querySelector('form[name="updateProfile"]') as HTMLFormElement).requestSubmit();

    expect(handleUpdate).toHaveBeenCalledWith(expect.objectContaining({ singleKeyShortcutsDisabled: !disabled }));
  });
});
