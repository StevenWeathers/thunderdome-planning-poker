import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';

import UserProfile from '../UserProfile.svelte';
import { user } from '../../../stores';
import { AppConfig } from '../../../config';

const json = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) });

const notifications = () => ({ success: vi.fn(), danger: vi.fn() }) as any;

const profile = (over: object = {}) => ({
  id: 'u1',
  rank: 'REGISTERED',
  name: 'Thor Odinson',
  email: 'thor@example.com',
  company: 'Asgard',
  country: 'US',
  jobTitle: 'Engineer',
  notificationsEnabled: true,
  avatar: 'robohash',
  gravatarHash: '',
  verified: true,
  theme: 'dark',
  ...over,
});

function show({
  rank = 'REGISTERED',
  me = profile({ rank }),
  credential = { mfa_enabled: false } as object | null,
} = {}) {
  user.create({ id: 'u1', name: me.name, rank } as any);
  const xfetch = vi.fn((url: string, config?: any) => {
    if (config?.method === 'PUT' && url === '/api/users/u1') return json({});
    if (url === '/api/users/u1') return json(me);
    if (url === '/api/users/u1/credential') {
      return credential ? json(credential) : Promise.reject([new Error(), { status: 404 }]);
    }
    if (url === '/api/users/u1/apikeys') return json([]);
    if (url === '/api/integration-providers') return json([]);
    if (url === '/api/users/u1/connections') return json([]);
    if (url === '/api/users/u1/notifications/email-preferences') {
      return json({ assigned: true, mentioned: true, watched: true, replies: true, roadmaps: true, retros: true });
    }
    return json({});
  });
  const notes = notifications();
  render(UserProfile, { xfetch, notifications: notes, router: { route: vi.fn() } } as any);

  return { xfetch, notes };
}

describe('UserProfile page', () => {
  beforeEach(() => {
    window.history.replaceState(null, '', window.location.pathname);
    Object.assign(AppConfig as any, {
      ExternalAPIEnabled: true,
      SubscriptionsEnabled: false,
      ItemEmailNotifications: false,
      PasskeyEnabled: false,
      LdapEnabled: false,
      HeaderAuthEnabled: false,
      OIDCAuthEnabled: false,
      MagicLinkRequired: false,
    });
    (window as any).setTheme = vi.fn();
  });

  afterEach(() => {
    window.history.replaceState(null, '', window.location.pathname);
    user.delete();
  });

  it('shows the profile details without a form', async () => {
    show();

    await expect.element(page.getByTestId('profile-name')).toHaveTextContent('Thor Odinson');
    await expect.element(page.getByTestId('profile-email')).toHaveTextContent('thor@example.com');
    await expect.element(page.getByTestId('profile-company')).toHaveTextContent('Asgard');
    await expect.element(page.getByTestId('profile-jobtitle')).toHaveTextContent('Engineer');
    await expect.element(page.getByTestId('profile-theme')).toHaveTextContent('Dark');
    await expect.element(page.getByTestId('user-verified')).toBeVisible();
    expect(page.getByRole('textbox').query()).toBeNull();
  });

  it('offers to change the email only once the profile is being edited', async () => {
    show({ me: profile({ verified: false }) });

    // verifying stays on hand, as it doesn't change anything
    await expect.element(page.getByTestId('request-verify')).toBeVisible();
    expect(page.getByTestId('request-email-change').query()).toBeNull();

    await userEvent.click(page.getByTestId('profile-edit'));

    await expect.element(page.getByTestId('request-email-change')).toBeVisible();
  });

  it('says when a detail is not set', async () => {
    show({ me: profile({ company: '', jobTitle: '' }) });

    await expect.element(page.getByTestId('profile-company')).toHaveTextContent('Not set');
    await expect.element(page.getByTestId('profile-jobtitle')).toHaveTextContent('Not set');
  });

  it('edits the profile in a form and shows the saved details', async () => {
    const { xfetch, notes } = show();

    await userEvent.click(page.getByTestId('profile-edit'));
    const company = page.getByLabelText('Company');
    await expect.element(company).toHaveValue('Asgard');
    await userEvent.fill(company, 'Midgard');
    await userEvent.click(page.getByRole('button', { name: 'Update Profile' }));

    await expect.element(page.getByTestId('profile-company')).toHaveTextContent('Midgard');
    expect(page.getByLabelText('Company').query()).toBeNull();
    expect(notes.success).toHaveBeenCalledWith('Profile updated');
    expect(xfetch).toHaveBeenCalledWith(
      '/api/users/u1',
      expect.objectContaining({ method: 'PUT', body: expect.objectContaining({ company: 'Midgard' }) }),
    );
  });

  it('leaves the profile unchanged when an edit is cancelled', async () => {
    const { xfetch } = show();

    await userEvent.click(page.getByTestId('profile-edit'));
    await userEvent.fill(page.getByLabelText('Company'), 'Midgard');
    await userEvent.click(page.getByTestId('profile-edit-cancel'));

    await expect.element(page.getByTestId('profile-company')).toHaveTextContent('Asgard');
    expect(xfetch).not.toHaveBeenCalledWith('/api/users/u1', expect.objectContaining({ method: 'PUT' }));
  });

  it('keeps api keys and connections on their own tab', async () => {
    show();

    await expect.element(page.getByTestId('profile-name')).toBeVisible();
    expect(page.getByTestId('apikey-create').query()).toBeNull();

    await userEvent.click(page.getByRole('tab', { name: 'External Connections' }));

    await expect
      .element(page.getByRole('tab', { name: 'External Connections' }))
      .toHaveAttribute('aria-selected', 'true');
    await expect.element(page.getByTestId('apikeys-empty')).toBeVisible();
    await expect.element(page.getByRole('heading', { name: 'Connections' })).toBeVisible();
    expect(window.location.search).toBe('?tab=connections');
    expect(page.getByTestId('profile-name').query()).toBeNull();
  });

  it('keeps the password and 2FA on the security tab', async () => {
    show();

    await userEvent.click(page.getByRole('tab', { name: 'Security' }));

    await expect.element(page.getByTestId('toggle-updatepassword')).toBeVisible();
    await expect.element(page.getByTestId('mfa-status')).toHaveTextContent('Off');
    await expect.element(page.getByTestId('mfa-setup')).toBeVisible();
    expect(window.location.search).toBe('?tab=security');

    await userEvent.click(page.getByTestId('toggle-updatepassword'));
    await expect.element(page.getByLabelText('Current password')).toBeVisible();
  });

  it('opens the tab named in the address', async () => {
    window.history.replaceState(null, '', '?tab=security');
    show({ credential: { mfa_enabled: true } });

    await expect.element(page.getByRole('tab', { name: 'Security' })).toHaveAttribute('aria-selected', 'true');
    await expect.element(page.getByTestId('mfa-status')).toHaveTextContent('On');
    await expect.element(page.getByTestId('mfa-remove')).toBeVisible();
  });

  it('moves between tabs with the arrow keys', async () => {
    show();

    const profileTab = page.getByRole('tab', { name: 'Profile' });
    await expect.element(profileTab).toHaveAttribute('aria-selected', 'true');
    await userEvent.click(profileTab);
    await userEvent.keyboard('{ArrowRight}');
    await expect.element(page.getByRole('tab', { name: 'Directory' })).toHaveFocus();
    await userEvent.keyboard('{ArrowRight}');
    await expect.element(page.getByRole('tab', { name: 'Notifications' })).toHaveFocus();
    await userEvent.keyboard('{ArrowRight}');

    await expect.element(page.getByRole('tab', { name: 'External Connections' })).toHaveFocus();
    await expect
      .element(page.getByRole('tab', { name: 'External Connections' }))
      .toHaveAttribute('aria-selected', 'true');
    await userEvent.keyboard('{End}');
    await expect.element(page.getByRole('tab', { name: 'Security' })).toHaveAttribute('aria-selected', 'true');
  });

  it('has a directory tab for registered users', async () => {
    show();
    await expect.element(page.getByRole('tab', { name: 'Directory' })).toBeVisible();
  });

  it('has no directory tab for a guest', async () => {
    show({ rank: 'GUEST', credential: null });

    await expect.element(page.getByTestId('profile-name')).toBeVisible();
    expect(page.getByRole('tab', { name: 'Directory' }).query()).toBeNull();
  });

  it('has no security tab for a guest', async () => {
    window.history.replaceState(null, '', '?tab=security');
    const { xfetch } = show({ rank: 'GUEST', credential: null });

    await expect.element(page.getByTestId('profile-name')).toBeVisible();
    expect(page.getByRole('tab', { name: 'Security' }).query()).toBeNull();
    await expect.element(page.getByRole('tab', { name: 'Profile' })).toHaveAttribute('aria-selected', 'true');
    expect(xfetch).not.toHaveBeenCalledWith('/api/users/u1/credential');
  });

  it('has no security tab when an identity provider handles sign in and there is no password', async () => {
    (AppConfig as any).OIDCAuthEnabled = true;
    show({ credential: null });

    await expect.element(page.getByTestId('profile-name')).toBeVisible();
    expect(page.getByRole('tab', { name: 'Security' }).query()).toBeNull();
  });

  it('keeps the email notification choices on their own tab', async () => {
    (AppConfig as any).ItemEmailNotifications = true;
    show();

    await expect.element(page.getByTestId('profile-name')).toBeVisible();
    expect(page.getByTestId('item-email-preferences').query()).toBeNull();

    await userEvent.click(page.getByRole('tab', { name: 'Notifications' }));

    await expect.element(page.getByTestId('item-email-preferences')).toBeVisible();
    await expect.element(page.getByLabelText('When I am mentioned')).toBeChecked();
    expect(window.location.search).toBe('?tab=notifications');
  });

  it('opens the notifications tab from the link in a notification email', async () => {
    (AppConfig as any).ItemEmailNotifications = true;
    window.history.replaceState(null, '', '?tab=notifications');
    show();

    await expect.element(page.getByRole('tab', { name: 'Notifications' })).toHaveAttribute('aria-selected', 'true');
    await expect.element(page.getByTestId('item-email-preferences')).toBeVisible();
  });

  it('keeps the check-in reminder choice when emails are off, as reminders show in the app', async () => {
    show();
    await userEvent.click(page.getByRole('tab', { name: 'Notifications' }));

    await expect.element(page.getByTestId('checkin-reminder-preference')).toBeVisible();
    expect(page.getByTestId('item-email-preferences').query()).toBeNull();
  });

  it('has no notifications tab for a guest', async () => {
    (AppConfig as any).ItemEmailNotifications = true;
    show({ rank: 'GUEST', credential: null });

    await expect.element(page.getByTestId('profile-name')).toBeVisible();
    expect(page.getByRole('tab', { name: 'Notifications' }).query()).toBeNull();
  });
});
