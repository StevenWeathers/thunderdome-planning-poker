import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import DepartmentSettings from './DepartmentSettings.svelte';
import { user } from '../../stores';

const url = '/api/organizations/o1/departments/d1';

function setup(departmentRole: string) {
  const xfetch = vi.fn((requested: string, config?: any) => {
    if (config?.method === 'PUT') {
      return Promise.resolve({ json: () => Promise.resolve({}) });
    }
    const data =
      requested === url
        ? {
            organization: { id: 'o1', name: 'Acme', subscribed: true },
            department: { id: 'd1', name: 'Platform' },
            organizationRole: '',
            departmentRole,
          }
        : [];

    return Promise.resolve({ json: () => Promise.resolve({ data, meta: { count: 0 } }) } as Response);
  });
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  const router = { route: vi.fn() };
  render(DepartmentSettings, {
    xfetch,
    router,
    notifications,
    organizationId: 'o1',
    departmentId: 'd1',
  });

  return { xfetch, notifications, router };
}

describe('DepartmentSettings', () => {
  beforeEach(() => user.create({ id: 'u1', name: 'Sam', rank: 'REGISTERED' } as any));
  afterEach(() => user.delete());

  it('lets an admin rename the department', async () => {
    const { xfetch, notifications } = setup('ADMIN');
    await expect.element(page.getByRole('heading', { level: 1 })).toHaveTextContent('Platform');

    await page.getByTestId('department-edit').click();
    const name = page.getByRole('dialog').getByRole('textbox');
    await expect.element(name).toHaveValue('Platform');
    await userEvent.fill(name, 'Core');
    await userEvent.keyboard('{Enter}');

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith(url, { method: 'PUT', body: { name: 'Core', color: 'gray' } }),
    );
    await vi.waitFor(() => expect(notifications.success).toHaveBeenCalledWith('Department updated successfully'));
  });

  it('lets an admin delete the department after confirming, then leaves for its departments', async () => {
    const { xfetch, notifications, router } = setup('ADMIN');

    await page.getByTestId('department-delete').click();
    await page.getByTestId('confirm-confirm').click();

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledWith(url, { method: 'DELETE' }));
    await vi.waitFor(() => expect(notifications.success).toHaveBeenCalledWith('Department deleted successfully.'));
    expect(router.route).toHaveBeenCalledWith('/organization/o1/departments');
  });

  it('offers no delete to a member', async () => {
    setup('MEMBER');
    await expect.element(page.getByRole('heading', { level: 1 })).toHaveTextContent('Platform');

    expect(page.getByTestId('department-delete').query()).toBeNull();
  });

  it('offers no edit to a member', async () => {
    setup('MEMBER');
    await expect.element(page.getByRole('heading', { level: 1 })).toHaveTextContent('Platform');

    expect(page.getByTestId('department-edit').query()).toBeNull();
  });
});
