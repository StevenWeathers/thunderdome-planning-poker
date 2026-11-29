import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';

import ProjectTeams from './ProjectTeams.svelte';
import AddUser from '../team/AddUser.svelte';

const notifications = () => ({
  show: vi.fn(),
  success: vi.fn(),
  danger: vi.fn(),
  warning: vi.fn(),
  info: vi.fn(),
  removeToast: vi.fn(),
});
const respond = (data: unknown) => Promise.resolve(new Response(JSON.stringify({ data })));

describe('ProjectTeams', () => {
  it('lets an admin add an available team', async () => {
    const xfetch = vi.fn((url: string, options?: { method?: string }) => {
      if (options?.method === 'POST') return respond({});
      if (url.endsWith('/available-teams')) {
        return respond([{ id: 't2', name: 'Mobile', departmentName: 'Engineering' }]);
      }

      return respond([{ id: 't1', name: 'Platform', departmentName: '', canUse: true }]);
    });
    render(ProjectTeams, {
      xfetch,
      notifications: notifications(),
      projectPrefix: '/api/projects/p1',
      isAdmin: true,
    });

    await expect.element(page.getByTestId('project-team-name')).toHaveTextContent('Platform');
    await page.getByTestId('project-team-add').click();
    await expect.element(page.getByText('Engineering / Mobile')).toBeVisible();
    await page.getByRole('button', { name: 'Add', exact: true }).click();

    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/teams/t2', { method: 'POST' });
  });

  it('is read only for members', async () => {
    render(ProjectTeams, {
      xfetch: vi.fn(() => respond([])),
      notifications: notifications(),
      projectPrefix: '/api/projects/p1',
    });

    await expect.element(page.getByText('No teams have been added yet.')).toBeVisible();
    expect(page.getByTestId('project-team-add').query()).toBeNull();
  });
});

describe('AddUser for a project', () => {
  it('offers people who need no invite', async () => {
    const xfetch = vi.fn(() => respond([{ id: 'u2', name: 'Colleague', email: 'c@thunderdome.dev' }]));
    render(AddUser, {
      xfetch,
      notifications: notifications(),
      pageType: 'project',
      availableUsersEndpoint: '/api/projects/p1/available-users',
    });

    await expect.element(page.getByLabelText('Select existing members')).toBeVisible();
    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/available-users');
  });

  it('stays quiet when the admin may not list them', async () => {
    const notify = notifications();
    const xfetch = vi.fn(() => Promise.reject(['Forbidden', new Response(null, { status: 403 })]));
    render(AddUser, {
      xfetch,
      notifications: notify,
      pageType: 'project',
      availableUsersEndpoint: '/api/projects/p1/available-users',
    });

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalled());
    expect(page.getByLabelText('Select existing members').query()).toBeNull();
    expect(notify.danger).not.toHaveBeenCalled();
  });
});
