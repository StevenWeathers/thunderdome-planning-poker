import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';

import OrgCredentialRecords from './OrgCredentialRecords.svelte';

const url = '/api/organizations/o1/certification-records/expiring?limit=20';

const record = (id: string, name: string, expired: boolean) => ({
  id,
  userId: 'u1',
  userName: 'Amy',
  name,
  issuer: '',
  expiryDate: '2026-01-02',
  expired,
  verified: false,
});

describe('OrgCredentialRecords', () => {
  it('lists, pages and filters what expires', async () => {
    const xfetch = vi.fn((requested: string) =>
      Promise.resolve(
        new Response(
          JSON.stringify({
            data: requested.includes('offset=1') ? [record('2', 'CKAD', false)] : [record('1', 'CKA', true)],
            meta: { count: 2 },
          }),
        ),
      ),
    );
    render(OrgCredentialRecords, { xfetch, notifications: {} as any, apiPrefix: '/api/organizations/o1' });

    await expect.element(page.getByTestId('credential-expiring')).toHaveTextContent('Expired');
    await userEvent.click(page.getByTestId('credential-expiring-more'));
    await vi.waitFor(() => expect(page.getByTestId('credential-expiring').elements()).toHaveLength(2));
    expect(xfetch).toHaveBeenLastCalledWith(`${url}&offset=1`);

    await userEvent.selectOptions(page.getByLabelText('Filter by expiry'), 'expired');
    expect(xfetch).toHaveBeenLastCalledWith(`${url}&offset=0&status=expired`);
  });
});
