import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';

import DirectoryProfileForm from './DirectoryProfileForm.svelte';

const empty = {
  skills: [],
  timezone: '',
  askMeAbout: '',
  showTitle: false,
  showSkills: false,
  showTimezone: false,
  showAskMeAbout: false,
};

function setup(profile = empty) {
  const notifications = {
    show: vi.fn(),
    success: vi.fn(),
    danger: vi.fn(),
    warning: vi.fn(),
    info: vi.fn(),
    removeToast: vi.fn(),
  };
  const xfetch = vi.fn((_url: string, options?: { method?: string }) =>
    Promise.resolve(
      new Response(JSON.stringify({ data: options?.method === 'PUT' ? {} : { hasOutsideOrgTeam: true, ...profile } })),
    ),
  );
  render(DirectoryProfileForm, { xfetch, notifications, userId: 'user-1' });

  return { xfetch, notifications };
}

describe('DirectoryProfileForm', () => {
  it('shares nothing until people choose to', async () => {
    const { xfetch } = setup();

    await expect.element(page.getByTestId('directory-profile-save')).toBeVisible();
    expect(xfetch).toHaveBeenCalledWith('/api/users/user-1/directory-profile');
    for (const name of ['showTitle', 'showSkills', 'showTimezone', 'showAskMeAbout']) {
      expect((document.querySelector(`input[name="${name}"]`) as HTMLInputElement).checked).toBe(false);
    }
  });

  it('adds skills with Enter, ignoring duplicates, and removes them', async () => {
    setup();
    await expect.element(page.getByTestId('directory-skill-input')).toBeVisible();

    const input = page.getByTestId('directory-skill-input');
    await userEvent.type(input, 'Go{Enter}');
    await userEvent.type(input, 'go{Enter}');
    await userEvent.type(input, 'Svelte{Enter}');

    expect(page.getByTestId('directory-profile-skill').elements()).toHaveLength(2);

    await page.getByRole('button', { name: 'Remove Go' }).click();
    expect(page.getByTestId('directory-profile-skill').elements()).toHaveLength(1);
  });

  it('saves the profile with what was chosen', async () => {
    const { xfetch, notifications } = setup({ ...empty, skills: ['Go'], askMeAbout: 'Migrations' });
    await expect.element(page.getByTestId('directory-profile-skill')).toBeVisible();

    await page.getByLabelText('Show my skills').click();
    await page.getByTestId('directory-profile-save').click();

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/users/user-1/directory-profile', {
        method: 'PUT',
        body: { ...empty, skills: ['Go'], askMeAbout: 'Migrations', showSkills: true },
      }),
    );
    await vi.waitFor(() => expect(notifications.success).toHaveBeenCalled());
  });

  it('reports a failed save', async () => {
    const { xfetch, notifications } = setup();
    await expect.element(page.getByTestId('directory-profile-save')).toBeVisible();
    xfetch.mockImplementation(() => Promise.reject([new Error('nope'), { status: 500 }]));

    await page.getByTestId('directory-profile-save').click();

    await vi.waitFor(() => expect(notifications.danger).toHaveBeenCalled());
  });
});

describe('DirectoryProfileForm "ask me about"', () => {
  it('is only asked for teams outside an organization, whose profiles are linked', async () => {
    setup({ ...empty, hasOutsideOrgTeam: false, organizations: [{ id: 'o1', name: 'Acme' }] } as typeof empty);

    await expect.element(page.getByRole('link', { name: 'Acme' })).toBeVisible();
    expect(document.querySelector('input[name="askMeAbout"]')).toBeNull();
    expect(document.querySelector('input[name="showSkills"]')).toBeNull();
  });

  it('is asked of someone on a team outside any', async () => {
    setup({ ...empty, hasOutsideOrgTeam: true } as typeof empty);

    await expect.element(page.getByTestId('directory-profile-save')).toBeVisible();
    expect(document.querySelector('input[name="askMeAbout"]')).not.toBeNull();
  });
});
