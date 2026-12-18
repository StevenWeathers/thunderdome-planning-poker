import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';

import MemberCredentials from './MemberCredentials.svelte';

const record = {
  id: 'c1',
  kind: 'certification',
  name: 'CKA',
  issuer: 'CNCF',
  earnedDate: '2020-01-02',
  expiryDate: '2023-01-02',
  credentialNumber: 'LF-1',
  url: 'https://example.com/cka',
  skills: [{ id: 's1', name: 'Kubernetes' }],
  expired: true,
  verifiedAt: '2024-01-01T00:00:00Z',
  addedByAdmin: false,
  adminVisible: true,
};

function setup(profile: Record<string, unknown> = {}) {
  const notifications = { success: vi.fn(), danger: vi.fn() };
  const xfetch = vi.fn((url: string, _options?: { method?: string; body?: unknown }) => {
    let data: unknown = {};
    if (url.endsWith('/o1/credentials'))
      data = { credentials: [{ id: 'k1', kind: 'course', name: 'First Aid', issuer: 'Red Cross' }] };
    if (url.endsWith('/o1/skills')) data = { skills: [{ id: 's2', name: 'Safety', status: 'active' }] };
    return Promise.resolve(new Response(JSON.stringify({ data })));
  });
  const handleShow = vi.fn();
  render(MemberCredentials, {
    xfetch,
    notifications: notifications as any,
    orgPrefix: '/api/organizations/o1',
    profile: {
      id: 'u1',
      isSelf: false,
      isAdmin: false,
      showCredentials: true,
      credentials: [record],
      ...profile,
    } as any,
    handleChanged: vi.fn(),
    handleShow,
  });

  return { xfetch, handleShow };
}

const url = '/api/organizations/o1/users/u1/profile/credentials';

describe('MemberCredentials', () => {
  it('shows another member the record with no way to change it', async () => {
    const { xfetch } = setup();

    await expect.element(page.getByText('CKA', { exact: true })).toBeVisible();
    await expect.element(page.getByText('Expired')).toBeVisible();
    await expect.element(page.getByText('Verified', { exact: true })).toBeVisible();
    expect(page.getByTestId('credential-add').query()).toBeNull();
    expect(page.getByRole('button', { name: /CKA/ }).query()).toBeNull();
    expect(xfetch).not.toHaveBeenCalled();
  });

  it('lets people add a listed certification and hide the section', async () => {
    const { xfetch, handleShow } = setup({ isSelf: true, credentials: [] });

    await page.getByRole('checkbox', { name: 'Show my certifications and training' }).click();
    expect(handleShow).toHaveBeenCalledWith(false);

    await userEvent.click(page.getByTestId('credential-add'));
    await expect.element(page.getByRole('option', { name: 'Safety' })).toBeInTheDocument();
    await userEvent.fill(page.getByLabelText('Name', { exact: true }), 'first aid');
    await page.getByLabelText('Related skills').selectOptions('s2');
    await userEvent.click(page.getByTestId('credential-save'));

    expect(xfetch).toHaveBeenCalledWith(url, {
      method: 'POST',
      body: {
        kind: 'course',
        name: 'first aid',
        issuer: 'Red Cross',
        earnedDate: '',
        expiryDate: '',
        credentialNumber: '',
        url: '',
        skillIds: ['s2'],
      },
    });
  });

  it('warns that editing a verified record removes the mark', async () => {
    setup({ isSelf: true });

    await expect.element(page.getByText('Organization admins can see this even while')).toBeVisible();
    await userEvent.click(page.getByRole('button', { name: 'Edit record: CKA' }));
    await expect.element(page.getByText('Saving a change removes the verification')).toBeVisible();
  });

  it('lets an admin verify, and delete only what an admin added', async () => {
    const { xfetch } = setup({ isAdmin: true, credentials: [{ ...record, verifiedAt: null }] });

    expect(page.getByRole('button', { name: 'Delete CKA' }).query()).toBeNull();
    await userEvent.click(page.getByRole('button', { name: 'Verify: CKA' }));

    expect(xfetch).toHaveBeenCalledWith(`${url}/c1/verification`, { method: 'PUT', body: { verified: true } });
  });
});
