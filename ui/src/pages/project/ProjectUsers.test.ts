import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';

import { user } from '../../stores';
import ProjectUsers from './ProjectUsers.svelte';

function setup(role: string, project: object = { name: 'Apollo' }, meta: object = {}) {
  user.create({ id: 'u1', name: 'Member', rank: 'REGISTERED' } as any);
  const respond = (body: unknown) => Promise.resolve(new Response(JSON.stringify(body)));
  const xfetch = vi.fn((url: string) => {
    if (url.endsWith('/teams')) {
      return respond({ data: [{ id: 't1', name: 'Platform', departmentName: '', canUse: true }] });
    }
    if (url.includes('/users')) {
      return respond({ data: [{ id: 'u2', name: 'Teammate', email: '', role: 'MEMBER', avatar: 'robohash' }] });
    }
    if (url.endsWith('/invites')) {
      return respond({ data: [] });
    }

    return respond({ data: project, meta: { role, ...meta } });
  });
  render(ProjectUsers, {
    xfetch,
    router: { route: vi.fn() },
    notifications: {
      show: vi.fn(),
      success: vi.fn(),
      danger: vi.fn(),
      warning: vi.fn(),
      info: vi.fn(),
      removeToast: vi.fn(),
    },
    projectId: 'p1',
  });

  return xfetch;
}

describe('ProjectUsers', () => {
  it('lets project admins manage members and invites, without team titles', async () => {
    const xfetch = setup('ADMIN');

    await expect.element(page.getByTestId('user-name')).toHaveTextContent('Teammate');
    await expect.element(page.getByTestId('user-add')).toBeVisible();
    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/invites');
    expect(page.getByTestId('user-title').query()).toBeNull();
  });

  it('lists the teams of an organization project', async () => {
    setup('ADMIN', { name: 'Apollo', organizationId: 'o1', teamId: null });

    await expect.element(page.getByTestId('project-team-name')).toHaveTextContent('Platform');
    await expect.element(page.getByTestId('project-team-add')).toBeVisible();
  });

  it('has no team list on a team project', async () => {
    setup('ADMIN', { name: 'Apollo', teamId: 't1' });

    await expect.element(page.getByTestId('user-name')).toHaveTextContent('Teammate');
    expect(page.getByTestId('project-teams').query()).toBeNull();
  });

  it('offers leaving only when the API allows it', async () => {
    setup('MEMBER', { name: 'Apollo' }, { canLeave: true });

    await expect.element(page.getByTestId('project-leave')).toBeVisible();
  });

  it('only lists members for everyone else', async () => {
    const xfetch = setup('MEMBER');

    await expect.element(page.getByTestId('user-name')).toHaveTextContent('Teammate');
    expect(page.getByTestId('user-add').query()).toBeNull();
    expect(page.getByTestId('project-leave').query()).toBeNull();
    expect(xfetch).not.toHaveBeenCalledWith('/api/projects/p1/invites');
  });
});
