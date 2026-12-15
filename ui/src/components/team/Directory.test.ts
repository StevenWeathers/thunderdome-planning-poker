import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';

import Directory from './Directory.svelte';

const people = [
  {
    id: 'u1',
    name: 'Ada Lovelace',
    avatar: 'identicon',
    gravatarHash: '',
    title: 'Backend Developer',
    skills: ['Go', 'PostgreSQL'],
    timezone: 'Europe/Berlin',
    askMeAbout: 'Database migrations',
    teams: [{ id: 't1', name: 'Platform' }],
  },
  {
    id: 'u2',
    name: 'Grace Hopper',
    avatar: 'identicon',
    gravatarHash: '',
    title: '',
    skills: [],
    timezone: '',
    askMeAbout: '',
    teams: [{ id: 't2', name: 'Compilers' }],
  },
];

function setup(props: Record<string, unknown> = {}) {
  const notifications = {
    show: vi.fn(),
    success: vi.fn(),
    danger: vi.fn(),
    warning: vi.fn(),
    info: vi.fn(),
    removeToast: vi.fn(),
  };
  const xfetch = vi.fn((url: string) => {
    if (url.includes('/directory/skills')) {
      return Promise.resolve(
        new Response(
          JSON.stringify({
            data: [
              { name: 'Go', count: 1 },
              { name: 'PostgreSQL', count: 1 },
            ],
          }),
        ),
      );
    }
    const query = new URL(url, 'http://localhost').searchParams;
    const data = people.filter(
      p =>
        (!query.get('skill') || p.skills.includes(query.get('skill') as string)) &&
        (!query.get('team') || p.teams.some(t => t.id === query.get('team'))),
    );
    return Promise.resolve(new Response(JSON.stringify({ data })));
  });
  render(Directory, { xfetch, notifications, apiPrefix: '/api/teams/t1', ...props });

  return { xfetch, notifications };
}

describe('Directory', () => {
  it('shows a card per person with only what they shared', async () => {
    setup();

    await expect.element(page.getByTestId('directory-card').first()).toBeVisible();
    expect(page.getByTestId('directory-card').elements()).toHaveLength(2);
    await expect.element(page.getByText('Backend Developer')).toBeVisible();
    await expect.element(page.getByText('Database migrations')).toBeVisible();
    await expect.element(page.getByTestId('directory-timezone')).toHaveTextContent('Europe/Berlin');
    // the second person shares nothing beyond their name and team
    expect(page.getByTestId('directory-title').elements()).toHaveLength(1);
    expect(page.getByTestId('directory-timezone').elements()).toHaveLength(1);
  });

  it('searches the directory after typing', async () => {
    const { xfetch } = setup();
    await expect.element(page.getByTestId('directory-card').first()).toBeVisible();

    await userEvent.type(page.getByTestId('directory-search'), 'ada');

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledWith('/api/teams/t1/directory?search=ada'));
  });

  it('looks up who knows a skill and clears it again', async () => {
    const { xfetch } = setup();
    await expect.element(page.getByTestId('directory-card').first()).toBeVisible();

    await page.getByTestId('directory-skill').first().click();

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledWith('/api/teams/t1/directory?skill=Go'));
    await vi.waitFor(() => expect(page.getByTestId('directory-card').elements()).toHaveLength(1));

    await page.getByTestId('directory-skill-clear').click();
    await vi.waitFor(() => expect(page.getByTestId('directory-card').elements()).toHaveLength(2));
  });

  it('filters by team when people can belong to several', async () => {
    const { xfetch } = setup({ showTeamFilter: true });
    await expect.element(page.getByTestId('directory-card').first()).toBeVisible();

    await page.getByTestId('directory-team-filter').selectOptions('t2');

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledWith('/api/teams/t1/directory?team=t2'));
    await vi.waitFor(() => expect(page.getByTestId('directory-card').elements()).toHaveLength(1));
  });

  it('hides the team filter for a single team', async () => {
    setup();
    await expect.element(page.getByTestId('directory-card').first()).toBeVisible();

    expect(page.getByTestId('directory-team-filter').elements()).toHaveLength(0);
  });

  it('says so when no one matches', async () => {
    const { xfetch } = setup();
    xfetch.mockImplementation(() => Promise.resolve(new Response(JSON.stringify({ data: [] }))));
    await userEvent.type(page.getByTestId('directory-search'), 'nobody');

    await expect.element(page.getByTestId('directory-empty')).toBeVisible();
  });
});
