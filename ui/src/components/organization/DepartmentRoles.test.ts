import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';

import DepartmentMemberRoles from './DepartmentMemberRoles.svelte';
import OrgRolesList from './OrgRolesList.svelte';
import OrgRoleForm from './OrgRoleForm.svelte';

const role = (id: string, name: string, departmentId = '') => ({
  id,
  name,
  group: '',
  kind: 'reporting',
  canRequestFeedback: false,
  canWriteReviews: false,
  reviewAccess: 'none',
  memberCount: 0,
  departmentId,
  departmentName: departmentId ? 'Eng' : '',
});

const respond = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) });
const notifications = { success: vi.fn(), danger: vi.fn() } as any;

describe('department roles', () => {
  it('offers changes to the department’s own roles only', async () => {
    const xfetch = vi.fn(() => respond([role('o', 'CTO'), role('d', 'Chapter Lead', 'eng')]));
    render(OrgRolesList, {
      props: { xfetch: xfetch as any, notifications, apiPrefix: '/dept', departmentId: 'eng', canManage: true },
    });

    await expect.element(page.getByTestId('org-role-name').first()).toHaveTextContent('Chapter Lead');
    expect(page.getByRole('button', { name: /edit/i }).elements()).toHaveLength(1);
    await expect.element(page.getByTestId('org-role-scope')).toHaveTextContent('Organization');
  });

  it('gives a member department roles only', async () => {
    const xfetch = vi.fn((url: string, _options?: any) => {
      if (url.includes('/user-roles'))
        return respond([{ userId: 'a', roleId: 'o', name: 'CTO', isPrimary: true, departmentId: '' }]);
      if (url.includes('/users?')) return respond([{ id: 'a', name: 'Ada' }]);
      return respond([role('o', 'CTO'), role('d', 'Chapter Lead', 'eng')]);
    });
    render(DepartmentMemberRoles, {
      props: { xfetch: xfetch as any, notifications, apiPrefix: '/dept', departmentId: 'eng', canManage: true },
    });

    await page.getByRole('button', { name: 'Assign roles: Ada' }).click();
    await page.getByRole('checkbox', { name: 'Chapter Lead' }).click();
    await expect.element(page.getByRole('checkbox', { name: 'CTO' })).not.toBeInTheDocument();
    await page.getByTestId('org-member-roles-save').click();

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/dept/users/a/roles', { method: 'PUT', body: { roleIds: ['d'] } }),
    );
  });

  it('offers to merge department roles, showing who gains review access', async () => {
    const xfetch = vi.fn((url: string, _options?: any) => {
      if (url === '/org/roles') {
        return Promise.reject([
          new Error('conflict'),
          { status: 409, json: () => Promise.resolve({ error: 'ORGANIZATION_ROLE_USED_BY_DEPARTMENT' }) },
        ]);
      }
      return respond({
        departments: ['Eng'],
        members: 1,
        gains: [{ userName: 'Ada', departmentName: 'Eng', writeReviews: true, reviewAccess: '' }],
      });
    });
    const handleSaved = vi.fn();
    render(OrgRoleForm, {
      props: { xfetch: xfetch as any, notifications, apiPrefix: '/org', canMerge: true, handleSaved },
    });

    await page.getByRole('textbox', { name: 'Name' }).fill('Chapter Lead');
    await page.getByTestId('org-role-save').click();
    await expect.element(page.getByTestId('org-role-merge-gain')).toHaveTextContent('Ada (Eng)');
    await page.getByTestId('org-role-merge').click();

    await vi.waitFor(() => expect(handleSaved).toHaveBeenCalled());
  });
});
