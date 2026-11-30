import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import ProjectReleases from './ProjectReleases.svelte';
import { user } from '../../stores';

const progress = { toDo: 1, inProgress: 1, done: 2, points: 8.5, donePoints: 5, unestimated: 1 };
const release = (id: string, name: string, extra: Record<string, any> = {}) => ({
  id,
  name,
  description: '',
  startDate: '',
  targetDate: '',
  releasedAt: null,
  progress,
  ...extra,
});

function setup(role: string, releases: any[]) {
  const xfetch = vi.fn((url: string, config?: any) => {
    const responses: Record<string, any> = {
      '/api/projects/p1': { data: { name: 'App' }, meta: { role } },
      '/api/projects/p1/releases': { data: releases },
    };
    const body = config?.method === 'POST' ? { data: release('r9', 'New') } : responses[url];

    return Promise.resolve({ json: () => Promise.resolve(body) } as Response);
  });
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  render(ProjectReleases, { xfetch, notifications, router: { route: vi.fn() }, projectId: 'p1' });

  return { xfetch };
}

describe('ProjectReleases', () => {
  beforeEach(() => {
    user.create({ id: 'u1', name: 'Sam', rank: 'REGISTERED' } as any);
  });

  it('lists upcoming and released releases with their progress', async () => {
    setup('MEMBER', [
      release('r1', 'Version 2', { targetDate: '2000-01-01' }),
      release('r2', 'Version 1', { releasedAt: '2026-05-01T10:00:00Z' }),
    ]);

    const upcoming = page.getByTestId('releases-upcoming');
    await expect
      .element(upcoming.getByRole('link', { name: 'Version 2' }))
      .toHaveAttribute('href', '/projects/p1/releases/r1');
    await expect.element(upcoming.getByText('Overdue')).toBeVisible();
    await expect.element(upcoming.getByText('2 of 4 done')).toBeVisible();
    await expect.element(upcoming.getByText('5 of 8.5 points')).toBeVisible();
    await expect.element(upcoming.getByText('1 without points')).toBeVisible();
    await expect.element(page.getByTestId('releases-released').getByText(/^Released [0-9]/)).toBeVisible();
    // members don't manage them
    expect(page.getByTestId('release-create').query()).toBeNull();
  });

  it('lets an admin create one', async () => {
    const { xfetch } = setup('ADMIN', []);

    await expect.element(page.getByText('No releases yet.')).toBeVisible();
    await userEvent.click(page.getByTestId('release-create'));
    await userEvent.fill(page.getByRole('dialog').getByLabelText('Name'), 'Version 3');
    await userEvent.click(page.getByTestId('release-save'));

    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/releases', {
      method: 'POST',
      body: { name: 'Version 3', description: '', startDate: '', targetDate: '' },
    });
  });
});
