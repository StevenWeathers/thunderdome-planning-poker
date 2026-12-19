import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import OrganizationSettings from './OrganizationSettings.svelte';
import { user } from '../../stores';
import { AppConfig } from '../../config';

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
  const router = { route: vi.fn() };
  render(OrganizationSettings, { xfetch, router, notifications, organizationId: 'o1' });

  return { xfetch, notifications, router };
}

describe('OrganizationSettings', () => {
  beforeEach(() => {
    AppConfig.FeatureProjectWebhooks = true;
    user.create({ id: 'u1', name: 'Sam', rank: 'REGISTERED' } as any);
  });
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
      expect(xfetch).toHaveBeenCalledWith('/api/organizations/o1', {
        method: 'PUT',
        body: { name: 'Globex', color: 'gray' },
      }),
    );
    await vi.waitFor(() => expect(notifications.success).toHaveBeenCalledWith('Organization updated successfully'));
  });

  it('lets an admin delete the organization after confirming', async () => {
    const { xfetch, notifications, router } = setup('ADMIN');

    await page.getByTestId('organization-delete').click();
    await page.getByTestId('confirm-confirm').click();

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledWith('/api/organizations/o1', { method: 'DELETE' }));
    await vi.waitFor(() => expect(notifications.success).toHaveBeenCalledWith('Organization deleted successfully.'));
    expect(router.route).toHaveBeenCalledWith('/teams');
  });

  it('lets an admin add a webhook for changes to people', async () => {
    const { xfetch } = setup('ADMIN');
    await page.getByTestId('webhook-add').click();
    await userEvent.fill(page.getByTestId('webhook-url'), 'https://example.com/hook');
    await expect.element(page.getByRole('checkbox', { name: 'Member reporting line changed' })).not.toBeChecked();
    await page.getByTestId('webhook-save').click();

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/organizations/o1/outbound-webhooks', {
        method: 'POST',
        body: { url: 'https://example.com/hook', events: ['member.joined', 'member.left'] },
      }),
    );
  });

  it('offers no webhooks to a member', async () => {
    setup('MEMBER');
    await expect.element(page.getByRole('heading', { level: 1 })).toHaveTextContent('Acme');

    expect(page.getByTestId('project-webhooks').query()).toBeNull();
  });

  it('offers no delete to a member', async () => {
    setup('MEMBER');
    await expect.element(page.getByRole('heading', { level: 1 })).toHaveTextContent('Acme');

    expect(page.getByTestId('organization-delete').query()).toBeNull();
  });

  it('offers no edit to a member', async () => {
    setup('MEMBER');
    await expect.element(page.getByRole('heading', { level: 1 })).toHaveTextContent('Acme');

    expect(page.getByTestId('organization-edit').query()).toBeNull();
  });
});
