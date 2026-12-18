import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';

import MemberProfile from './MemberProfile.svelte';
import { linkify } from './linkify';

const base = {
  id: 'u1',
  name: 'Ada Lovelace',
  avatar: 'identicon',
  gravatarHash: '',
  title: 'Backend Developer',
  orgRole: '',
  skills: [],
  timezone: '',
  askMeAbout: 'Database migrations',
  teams: [{ id: 't1', name: 'Platform' }],
  contacts: [],
  bio: 'I write things down. See https://example.com/notes.',
  startDate: '2024-03-01',
  showBio: false,
  showAskMeAbout: false,
  updatedAt: '2026-01-02T10:00:00Z',
  roles: ['Staff Engineer'],
  leads: [{ id: 'u2', name: 'Grace Hopper', roleName: 'Manager', roleKind: 'reporting', isPrimary: true }],
  reports: [],
  isSelf: false,
  isAdmin: false,
  accountAskMeAbout: '',
  showSkills: true,
  skillEntries: [],
  accountSkills: [],
  showCredentials: true,
  credentials: [],
};

function setup(profile: Record<string, unknown> = {}) {
  const notifications = {
    show: vi.fn(),
    success: vi.fn(),
    danger: vi.fn(),
    warning: vi.fn(),
    info: vi.fn(),
    removeToast: vi.fn(),
  };
  const xfetch = vi.fn((_url: string, _options?: { method?: string; body?: unknown }) =>
    Promise.resolve(new Response(JSON.stringify({ data: { ...base, ...profile } }))),
  );
  render(MemberProfile, { xfetch, notifications, organizationId: 'o1', userId: 'u1' });

  return { xfetch, notifications };
}

const url = '/api/organizations/o1/users/u1/profile';

describe('MemberProfile', () => {
  it('shows someone else without any way to write their profile', async () => {
    setup();

    await expect.element(page.getByRole('heading', { name: 'Ada Lovelace' })).toBeVisible();
    await expect.element(page.getByText('Database migrations')).toBeVisible();
    await expect.element(page.getByRole('link', { name: 'Grace Hopper' })).toBeVisible();
    await expect.element(page.getByRole('link', { name: 'https://example.com/notes' })).toBeVisible();
    for (const id of ['member-profile-edit', 'member-profile-remove-bio', 'member-profile-start-save']) {
      expect(page.getByTestId(id).query()).toBeNull();
    }
  });

  it('lets people write their own', async () => {
    const { xfetch } = setup({ isSelf: true, showBio: true, showAskMeAbout: true });

    await userEvent.click(page.getByTestId('member-profile-edit'));
    await userEvent.fill(page.getByLabelText('Bio', { exact: true }), 'New bio');
    await userEvent.click(page.getByTestId('member-profile-save'));

    expect(xfetch).toHaveBeenCalledWith(url, {
      method: 'PUT',
      body: { bio: 'New bio', askMeAbout: 'Database migrations', showBio: true, showAskMeAbout: true },
    });
  });

  it('offers to copy from the account only while there is nothing here', async () => {
    const { xfetch } = setup({ isSelf: true, askMeAbout: '', accountAskMeAbout: 'Go' });

    await userEvent.click(page.getByTestId('member-profile-copy'));

    expect(xfetch).toHaveBeenCalledWith(`${url}/copy-account`, { method: 'POST', body: {} });
  });

  it('lets an admin remove text after confirming', async () => {
    const { xfetch } = setup({ isAdmin: true });

    await userEvent.click(page.getByTestId('member-profile-remove-bio'));
    await userEvent.click(page.getByRole('dialog').getByRole('button', { name: 'Remove' }));

    expect(xfetch).toHaveBeenCalledWith(`${url}/bio`, { method: 'DELETE', body: undefined });
  });
});

describe('linkify', () => {
  it('links web addresses without the punctuation after them, and nothing else', () => {
    expect(linkify('See (http://a.example/x), javascript:alert(1).')).toEqual([
      { text: 'See (' },
      { text: 'http://a.example/x', href: 'http://a.example/x' },
      { text: '), javascript:alert(1).' },
    ]);
  });
});
