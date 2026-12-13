import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';

import OrgSSOLinks from './OrgSSOLinks.svelte';

const notifications = () =>
  ({ success: vi.fn(), danger: vi.fn(), warning: vi.fn(), info: vi.fn(), show: vi.fn(), removeToast: vi.fn() }) as any;
const respond = (data: any) => Promise.resolve(new Response(JSON.stringify({ data })));

describe('OrgSSOLinks', () => {
  it('links the account through the organization identity provider', async () => {
    const xfetch = vi.fn((url: string) =>
      url === '/api/users/u1/sso'
        ? respond([
            { organizationId: 'o1', organizationName: 'Acme', linked: false },
            { organizationId: 'o2', organizationName: 'Globex', linked: true },
          ])
        : respond({ authorizeUrl: 'https://idp.example.org/auth' }),
    );
    const navigate = vi.fn();
    render(OrgSSOLinks, { xfetch, notifications: notifications(), userId: 'u1', navigate });

    await expect.element(page.getByText('Globex')).toBeInTheDocument();
    expect(page.getByTestId('org-sso-link-o2').query()).toBeNull();

    await userEvent.click(page.getByTestId('org-sso-link-o1'));

    await vi.waitFor(() => expect(navigate).toHaveBeenCalledWith('https://idp.example.org/auth'));
    expect(xfetch).toHaveBeenCalledWith('/api/users/u1/sso/o1/link', { method: 'POST' });
  });

  it('shows nothing when no organization SSO applies', async () => {
    const xfetch = vi.fn(() => respond([]));
    render(OrgSSOLinks, { xfetch, notifications: notifications(), userId: 'u1' });

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalled());
    expect(page.getByTestId('org-sso-links').query()).toBeNull();
  });
});
