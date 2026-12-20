import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import DepartmentUsers from './DepartmentUsers.svelte';
import { user } from '../../stores';

const url = '/api/organizations/o1/departments/d1';

function setup(departmentRole: string) {
  const xfetch = vi.fn((requested: string) => {
    const data =
      requested === url
        ? {
            organization: { id: 'o1', name: 'Acme' },
            department: { id: 'd1', name: 'Platform' },
            organizationRole: '',
            departmentRole,
          }
        : requested.startsWith(`${url}/users?`)
          ? [{ id: 'u2', name: 'Robin', email: 'robin@example.com', role: 'MEMBER' }]
          : [];

    return Promise.resolve({ json: () => Promise.resolve({ data, meta: { count: 0 } }) } as Response);
  });
  render(DepartmentUsers, {
    xfetch,
    router: { route: vi.fn() },
    notifications: { success: vi.fn(), danger: vi.fn() } as any,
    organizationId: 'o1',
    departmentId: 'd1',
  });

  return { xfetch };
}

describe('DepartmentUsers', () => {
  beforeEach(() => user.create({ id: 'u1', name: 'Sam', rank: 'REGISTERED' } as any));
  afterEach(() => user.delete());

  it('shows an admin the invites and the users of the department', async () => {
    const { xfetch } = setup('ADMIN');

    await expect.element(page.getByRole('heading', { level: 1 })).toHaveTextContent('Platform');
    await expect.element(page.getByText('Robin', { exact: true })).toBeVisible();
    await expect.element(page.getByRole('heading', { name: 'User Invites' })).toBeVisible();
    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledWith(`${url}/invites`));
  });

  it('shows a member the users without the invites', async () => {
    setup('MEMBER');

    await expect.element(page.getByText('Robin', { exact: true })).toBeVisible();
    expect(page.getByRole('heading', { name: 'User Invites' }).query()).toBeNull();
  });
});
