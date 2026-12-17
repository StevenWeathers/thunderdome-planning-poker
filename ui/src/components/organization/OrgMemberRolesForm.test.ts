import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';

import OrgMemberRolesForm from './OrgMemberRolesForm.svelte';
import OrgRoleDelete from './OrgRoleDelete.svelte';

const roles = [
  { id: 'r1', name: 'Tech Lead', group: 'Delivery', memberCount: 2 },
  { id: 'r2', name: 'Mentor', group: 'Support', memberCount: 0 },
];

function renderForm(title: string) {
  const xfetch = vi.fn((_url: string, _options?: any) =>
    Promise.resolve({ json: () => Promise.resolve({ data: roles }) }),
  );
  render(OrgMemberRolesForm, {
    props: {
      xfetch: xfetch as any,
      notifications: { success: vi.fn(), danger: vi.fn() } as any,
      apiPrefix: '/api/organizations/o1',
      member: { id: 'u1', name: 'Ada', title },
    },
  });

  return xfetch;
}

describe('OrgMemberRolesForm', () => {
  it('saves several roles with the chosen primary and fills an empty title', async () => {
    const xfetch = renderForm('');

    await page.getByRole('checkbox', { name: 'Tech Lead' }).click();
    await page.getByRole('checkbox', { name: 'Mentor' }).click();
    await expect.element(page.getByRole('radio', { name: 'Tech Lead' })).toBeChecked();
    await page.getByRole('radio', { name: 'Mentor' }).click();
    await page.getByRole('checkbox', { name: 'Use the primary role as their title' }).click();
    await page.getByTestId('org-member-roles-save').click();

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/organizations/o1/users/u1/roles', {
        method: 'PUT',
        body: { roleIds: ['r1', 'r2'], primaryRoleId: 'r2', fillTitle: true },
      }),
    );
  });

  it('does not offer to replace a title', async () => {
    renderForm('Founder');

    await page.getByRole('checkbox', { name: 'Tech Lead' }).click();
    await expect.element(page.getByRole('radio', { name: 'Tech Lead' })).toBeChecked();
    await expect.element(page.getByText('Use the primary role as their title')).not.toBeInTheDocument();
  });
});

describe('OrgRoleDelete', () => {
  it('offers a replacement for a role members hold', async () => {
    const handleDelete = vi.fn();
    render(OrgRoleDelete, {
      props: { role: roles[0] as any, roles: roles as any, toggleClose: vi.fn(), handleDelete },
    });

    await expect.element(page.getByText('Members holding this role: 2')).toBeVisible();
    await page.getByRole('combobox', { name: 'Give them this role instead' }).selectOptions('r2');
    await page.getByTestId('org-role-delete-confirm').click();

    expect(handleDelete).toHaveBeenCalledWith('r2');
  });
});
