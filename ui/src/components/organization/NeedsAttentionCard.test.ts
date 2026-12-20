import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import NeedsAttentionCard from './NeedsAttentionCard.svelte';
import { AppConfig } from '../../config';

import type { NotificationService } from '../../types/notifications';
import type { OrganizationAttention } from '../../types/organization';

const nothing: OrganizationAttention = {
  pendingInvites: [],
  expiredInvites: [],
  membersWithoutTeam: [],
  teamsWithoutAdmin: [],
  expiringCredentials: 0,
  onboardings: [],
};
const everything: OrganizationAttention = {
  pendingInvites: [
    { name: 'Northwind', count: 2 },
    { name: 'Eng', departmentId: 'd1', count: 1 },
  ],
  expiredInvites: [{ name: 'Web', departmentId: 'd1', teamId: 't1', count: 4 }],
  membersWithoutTeam: [
    { id: 'u1', name: 'Cy' },
    { id: 'u2', name: 'Dee' },
  ],
  teamsWithoutAdmin: [{ name: 'Ops', teamId: 't2', count: 1 }],
  expiringCredentials: 6,
  onboardings: [{ name: 'Web', departmentId: 'd1', teamId: 't1', count: 7 }],
};

function setup(data: OrganizationAttention, failing = false) {
  const xfetch = vi.fn((_url: string) =>
    failing
      ? Promise.reject([new Error('nope'), { status: 500 }])
      : Promise.resolve({ json: () => Promise.resolve({ data }) } as Response),
  );
  const notifications = { success: vi.fn(), danger: vi.fn() } as unknown as NotificationService;
  render(NeedsAttentionCard, { xfetch, notifications, organizationId: 'o1' });

  return { xfetch, notifications };
}

const card = () => page.getByRole('region', { name: 'Needs attention' });
const entry = (name: string) => card().getByRole('group', { name });
const link = (entryName: string, name: string) => entry(entryName).getByRole('link', { name, exact: true });
const settle = () => new Promise(resolve => setTimeout(resolve, 50));
const org = '/organization/o1';

describe('NeedsAttentionCard', () => {
  const flags = { ...AppConfig };

  beforeEach(() => {
    Object.assign(AppConfig, { FeatureProject: true });
  });
  afterEach(() => {
    Object.assign(AppConfig, flags);
  });

  it('leaves out credentials when the page that lists them is turned off', async () => {
    Object.assign(AppConfig, { FeatureProject: false });
    setup(everything);

    await expect.element(entry('Members on no team')).toBeVisible();
    expect(entry('Expiring credentials').query()).toBeNull();
  });

  it('counts invites and links each to the users page of where they were sent', async () => {
    const { xfetch } = setup(everything);

    await expect.element(entry('Pending invites')).toHaveTextContent('3');
    await expect.element(link('Pending invites', 'Northwind')).toHaveAttribute('href', `${org}/users`);
    await expect.element(link('Pending invites', 'Eng')).toHaveAttribute('href', `${org}/department/d1`);
    await expect.element(entry('Expired invites')).toHaveTextContent('4');
    await expect.element(link('Expired invites', 'Web')).toHaveAttribute('href', `${org}/department/d1/team/t1/users`);
    expect(xfetch).toHaveBeenCalledWith('/api/organizations/o1/needs-attention');
  });

  it('counts the rest and links to where each is resolved', async () => {
    setup(everything);

    await expect.element(link('Members on no team', '2')).toHaveAttribute('href', `${org}/teams`);
    await expect.element(entry('Members on no team')).toHaveTextContent('Cy');
    await expect.element(entry('Members on no team')).toHaveTextContent('Dee');
    await expect.element(link('Expiring credentials', '6')).toHaveAttribute('href', `${org}/skills`);
    await expect.element(entry('Teams with no admin')).toHaveTextContent('1');
    await expect.element(link('Teams with no admin', 'Ops')).toHaveAttribute('href', `${org}/team/t2/users`);
    await expect.element(entry('Onboardings in progress')).toHaveTextContent('7');
    await expect
      .element(link('Onboardings in progress', 'Web'))
      .toHaveAttribute('href', `${org}/department/d1/team/t1/onboarding`);
  });

  it('leaves out entries with nothing to count', async () => {
    setup({ ...nothing, membersWithoutTeam: [{ id: 'u1', name: 'Cy' }] });

    await expect.element(entry('Members on no team')).toBeVisible();
    expect(card().getByRole('group').elements()).toHaveLength(1);
  });

  it('is not shown when nothing awaits', async () => {
    const { xfetch } = setup(nothing);

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalled());
    await settle();
    expect(card().query()).toBeNull();
  });

  it('says when it could not be loaded', async () => {
    const { notifications } = setup(nothing, true);

    await vi.waitFor(() => expect(notifications.danger).toHaveBeenCalledWith('Failed to get what needs attention'));
    expect(card().query()).toBeNull();
  });
});
