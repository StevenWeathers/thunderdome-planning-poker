import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';

import OrgCompanyValues from './OrgCompanyValues.svelte';

function respond(data: unknown) {
  return Promise.resolve({ json: () => Promise.resolve({ data }) } as Response);
}

describe('OrgCompanyValues', () => {
  it('adds, renames and removes values', async () => {
    const xfetch = vi.fn((url: string, options?: { method?: string; body?: unknown }) => {
      if (url.endsWith('/features')) return respond({ hidden: [], inherited: [] });
      return respond(options?.method ? null : [{ id: 'v1', name: 'Care' }]);
    });
    render(OrgCompanyValues, {
      props: { xfetch: xfetch as any, notifications: { danger: vi.fn() } as any, apiPrefix: '/api/organizations/o1' },
    });

    await userEvent.fill(page.getByLabelText('New value'), 'Boldness');
    await userEvent.click(page.getByRole('button', { name: 'Add value' }));
    await userEvent.click(page.getByRole('button', { name: 'Rename Care' }));
    await userEvent.fill(page.getByLabelText('Value name'), 'Kindness');
    await userEvent.click(page.getByRole('button', { name: 'Save' }));
    await userEvent.click(page.getByRole('button', { name: 'Remove Care' }));
    await userEvent.click(page.getByRole('button', { name: 'Remove', exact: true }));

    await vi.waitFor(() =>
      expect(xfetch.mock.calls.filter(([, o]) => o?.method).map(([url, o]) => [o!.method, url, o!.body])).toEqual([
        ['POST', '/api/organizations/o1/company-values', { name: 'Boldness' }],
        ['PUT', '/api/organizations/o1/company-values/v1', { name: 'Kindness' }],
        ['DELETE', '/api/organizations/o1/company-values/v1', undefined],
      ]),
    );
  });
});
