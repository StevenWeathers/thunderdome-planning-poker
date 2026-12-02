import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import OrganizationSettings from './OrganizationSettings.svelte';
import { user } from '../../stores';

function setup(role: string) {
  const xfetch = vi.fn((url: string, config?: any) => {
    if (config?.method === 'PUT') {
      return Promise.resolve({ json: () => Promise.resolve({}) });
    }
    const data =
      url === '/api/organizations/o1' ? { organization: { id: 'o1', name: 'Acme', subscribed: true }, role } : [];

    return Promise.resolve({ json: () => Promise.resolve({ data, meta: { count: 0 } }) } as Response);
  });
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  render(OrganizationSettings, { xfetch, router: { route: vi.fn() }, notifications, organizationId: 'o1' });

  return { xfetch, notifications };
}

describe('OrganizationSettings', () => {
  beforeEach(() => user.create({ id: 'u1', name: 'Sam', rank: 'REGISTERED' } as any));
  afterEach(() => user.delete());

  it('lets an admin rename the organization', async () => {
    const { xfetch, notifications } = setup('ADMIN');
    await expect.element(page.getByRole('heading', { level: 1 })).toHaveTextContent('Acme');

    await page.getByTestId('organization-edit').click();
    const name = page.getByRole('dialog').getByRole('textbox');
    await expect.element(name).toHaveValue('Acme');
    await userEvent.fill(name, 'Globex');
    await userEvent.keyboard('{Enter}');

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/organizations/o1', { method: 'PUT', body: { name: 'Globex' } }),
    );
    await vi.waitFor(() => expect(notifications.success).toHaveBeenCalledWith('Organization updated successfully'));
  });

  it('offers no edit to a member', async () => {
    setup('MEMBER');
    await expect.element(page.getByRole('heading', { level: 1 })).toHaveTextContent('Acme');

    expect(page.getByTestId('organization-edit').query()).toBeNull();
  });
});
