import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';

import OrgCredentialCatalog from './OrgCredentialCatalog.svelte';

const url = '/api/organizations/o1/credentials';

function setup(isAdmin: boolean) {
  const notifications = { success: vi.fn(), danger: vi.fn() };
  const known = { data: { isAdmin, credentials: [{ id: 'k1', kind: 'course', name: 'CKA', issuer: '' }] } };
  const xfetch = vi.fn((requested: string, _options?: { method?: string; body?: unknown }) =>
    Promise.resolve(
      new Response(JSON.stringify(requested.includes('/expiring') ? { data: [], meta: { count: 0 } } : known)),
    ),
  );
  render(OrgCredentialCatalog, { xfetch, notifications: notifications as any, apiPrefix: '/api/organizations/o1' });

  return { xfetch };
}

describe('OrgCredentialCatalog', () => {
  it('is only for admins', async () => {
    const { xfetch } = setup(false);

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledWith(url));
    expect(page.getByTestId('credential-catalog').query()).toBeNull();
  });

  it('adds and removes known certifications', async () => {
    const { xfetch } = setup(true);

    await userEvent.click(page.getByTestId('credential-known-add'));
    await userEvent.fill(page.getByLabelText('Name', { exact: true }), 'CKAD');
    await userEvent.click(page.getByTestId('credential-known-save'));
    expect(xfetch).toHaveBeenCalledWith(url, {
      method: 'POST',
      body: { kind: 'certification', name: 'CKAD', issuer: '' },
    });

    await userEvent.click(page.getByRole('button', { name: 'Delete CKA' }));
    await userEvent.click(page.getByRole('dialog').getByRole('button', { name: 'Remove' }));
    expect(xfetch).toHaveBeenCalledWith(`${url}/k1`, { method: 'DELETE', body: undefined });
  });
});
