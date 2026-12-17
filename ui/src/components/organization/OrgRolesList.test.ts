import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';

import OrgRolesList from './OrgRolesList.svelte';

const roles = [
  {
    id: 'r1',
    organizationId: 'o1',
    name: 'CTO',
    group: 'Executive',
    kind: 'reporting',
    position: 1,
    canRequestFeedback: true,
    canWriteReviews: true,
    reviewAccess: 'direct',
  },
  {
    id: 'r2',
    organizationId: 'o1',
    name: 'Mentor',
    group: 'Support',
    kind: 'support',
    position: 2,
    canRequestFeedback: true,
    canWriteReviews: false,
    reviewAccess: 'none',
  },
];

function renderList(canManage: boolean) {
  const xfetch = vi.fn((_url: string, _options?: any) =>
    Promise.resolve({ json: () => Promise.resolve({ data: roles }) }),
  );
  const notifications = { success: vi.fn(), danger: vi.fn() };
  render(OrgRolesList, {
    props: {
      xfetch: xfetch as any,
      notifications: notifications as any,
      apiPrefix: '/api/organizations/o1',
      canManage,
    },
  });

  return { xfetch, notifications };
}

describe('OrgRolesList', () => {
  it('lists roles without controls for members', async () => {
    renderList(false);

    await expect.element(page.getByText('Mentor')).toBeVisible();
    await expect.element(page.getByTestId('org-role-add')).not.toBeInTheDocument();
    await expect.element(page.getByRole('button', { name: 'Move down: CTO' })).not.toBeInTheDocument();
  });

  it('sends the new order when a role is moved', async () => {
    const { xfetch } = renderList(true);

    await expect.element(page.getByRole('button', { name: 'Move up: CTO' })).toBeDisabled();
    await page.getByRole('button', { name: 'Move down: CTO' }).click();

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/organizations/o1/roles/order', {
        method: 'PUT',
        body: { roleIds: ['r2', 'r1'] },
      }),
    );
  });

  it('adds a role, without everyone below for support roles', async () => {
    const { xfetch } = renderList(true);

    await page.getByTestId('org-role-add').click();
    await page.getByRole('textbox', { name: 'Role name' }).fill('Coach');
    await page.getByRole('combobox', { name: 'Sees released reviews' }).selectOptions('all');
    await page.getByRole('combobox', { name: 'Kind' }).selectOptions('support');
    await expect.element(page.getByRole('combobox', { name: 'Sees released reviews' })).toHaveValue('direct');
    await expect.element(page.getByRole('option', { name: 'Everyone below' })).not.toBeInTheDocument();
    await page.getByTestId('org-role-save').click();

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/organizations/o1/roles', {
        method: 'POST',
        body: {
          name: 'Coach',
          group: '',
          kind: 'support',
          canRequestFeedback: false,
          canWriteReviews: false,
          reviewAccess: 'direct',
        },
      }),
    );
  });
});
