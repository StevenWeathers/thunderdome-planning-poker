import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';

import type { ApiClient } from '../../../types/apiclient';
import { AppConfig } from '../../../config';
import { user } from '../../../stores';
import User from './User.svelte';

const details = (overrides: Record<string, unknown> = {}) => ({
  id: 'u2',
  name: 'Loki',
  email: 'loki@example.com',
  rank: 'REGISTERED',
  verified: false,
  createdDate: '2026-01-01T00:00:00Z',
  updatedDate: '2026-01-01T00:00:00Z',
  lastActive: '2026-01-01T00:00:00Z',
  ...overrides,
});
const noMemberships = { organizations: [], departments: [], teams: [], projects: [] };
const notifications = () =>
  ({ success: vi.fn(), danger: vi.fn(), warning: vi.fn(), info: vi.fn(), show: vi.fn(), removeToast: vi.fn() }) as any;
const apiFor = (userDetails: unknown, verify: () => Promise<Response> = () => Promise.resolve(new Response('{}'))) =>
  vi.fn((endpoint: string) => {
    if (endpoint === '/api/admin/users/u2/verify') {
      return verify();
    }
    if (endpoint === '/api/users/u2') {
      return Promise.resolve(new Response(JSON.stringify({ data: userDetails })));
    }
    if (endpoint === '/api/admin/users/u2/memberships') {
      return Promise.resolve(new Response(JSON.stringify({ data: noMemberships })));
    }
    // passkeys and anything else the page lists
    return Promise.resolve(new Response(JSON.stringify({ data: [], meta: { count: 0 } })));
  });

describe('Admin user page email verification', () => {
  beforeEach(() => user.create({ id: 'admin-id', name: 'Admin', rank: 'ADMIN' } as any));
  afterEach(() => user.delete());

  it('lets an admin mark an unverified email as verified', async () => {
    const xfetch = apiFor(details());
    const notes = notifications();
    render(User, { xfetch, router: { route: vi.fn() }, notifications: notes, userId: 'u2' });

    await userEvent.click(page.getByTestId('admin-verify-email'));

    await vi.waitFor(() => expect(notes.success).toHaveBeenCalledWith('Email marked as verified'));
    expect(xfetch).toHaveBeenCalledWith('/api/admin/users/u2/verify', { method: 'PATCH' });
    expect(page.getByTestId('admin-verify-email').query()).toBeNull();
  });

  it('says so when it could not be marked, and keeps the button', async () => {
    const xfetch = apiFor(details(), () => Promise.reject([new Error('boom'), new Response('{}', { status: 500 })]));
    const notes = notifications();
    render(User, { xfetch, router: { route: vi.fn() }, notifications: notes, userId: 'u2' });

    await userEvent.click(page.getByTestId('admin-verify-email'));

    await vi.waitFor(() => expect(notes.danger).toHaveBeenCalledTimes(1));
    expect(notes.success).not.toHaveBeenCalled();
    await expect.element(page.getByTestId('admin-verify-email')).toBeInTheDocument();
  });

  it('says from when last active is accurate', async () => {
    render(User, {
      xfetch: apiFor(details()),
      router: { route: vi.fn() },
      notifications: notifications(),
      userId: 'u2',
    });

    await expect.element(page.getByText(/only accurate from the release/)).toBeInTheDocument();
  });

  it('has no button for an email that is verified', async () => {
    const xfetch = apiFor(details({ verified: true }));
    render(User, { xfetch, router: { route: vi.fn() }, notifications: notifications(), userId: 'u2' });

    await expect.element(page.getByText('loki@example.com')).toBeInTheDocument();
    expect(page.getByTestId('admin-verify-email').query()).toBeNull();
  });

  it('has no button for a guest, who has no email', async () => {
    const xfetch = apiFor(details({ rank: 'GUEST', email: '' }));
    render(User, { xfetch, router: { route: vi.fn() }, notifications: notifications(), userId: 'u2' });

    await expect.element(page.getByText('Loki').first()).toBeInTheDocument();
    expect(page.getByTestId('admin-verify-email').query()).toBeNull();
  });
});

const membership = (overrides: Record<string, unknown>) => ({
  role: 'MEMBER',
  disabled: false,
  organizationId: '',
  organizationName: '',
  departmentId: '',
  departmentName: '',
  teamId: '',
  teamName: '',
  ...overrides,
});
const inAcme = { organizationId: 'o1', organizationName: 'Acme' };
const inResearch = { ...inAcme, departmentId: 'd1', departmentName: 'Research' };
const memberships = {
  organizations: [membership({ id: 'o1', name: 'Acme', role: 'ADMIN' })],
  departments: [membership({ id: 'd1', name: 'Research', disabled: true, ...inAcme })],
  teams: [
    membership({ id: 't1', name: 'Rockets', ...inResearch }),
    membership({ id: 't2', name: 'Anvils', ...inAcme }),
    membership({ id: 't3', name: 'Loners' }),
  ],
  projects: [membership({ id: 'p1', name: 'Tunnel', teamId: 't1', teamName: 'Rockets', ...inResearch })],
};
const tickets = [
  { id: 'k1', createdAt: '2026-02-01T00:00:00Z', assignedTo: 'a1', assignedToName: 'Thor', resolvedAt: null },
];
const supportApi = (
  userDetails: unknown,
  member: unknown = memberships,
  list: unknown[] = tickets,
  count = list.length,
) => {
  const base = apiFor(userDetails);
  return vi.fn((endpoint: string) => {
    if (endpoint === '/api/admin/users/u2/memberships') {
      return Promise.resolve(new Response(JSON.stringify({ data: member })));
    }
    if (endpoint.startsWith('/api/admin/users/u2/support-tickets')) {
      return Promise.resolve(new Response(JSON.stringify({ data: list, meta: { count } })));
    }
    return base(endpoint);
  });
};
const renderUser = (xfetch: ApiClient, notes = notifications()) =>
  render(User, { xfetch, router: { route: vi.fn() }, notifications: notes, userId: 'u2' });
const linkTo = (name: string) => page.getByRole('link', { name, exact: true }).first();

describe('Admin user page support view', () => {
  const { OrganizationsEnabled, FeatureProject } = AppConfig;

  beforeEach(() => {
    user.create({ id: 'admin-id', name: 'Admin', rank: 'ADMIN' } as any);
    AppConfig.OrganizationsEnabled = true;
    AppConfig.FeatureProject = true;
  });
  afterEach(() => {
    user.delete();
    AppConfig.OrganizationsEnabled = OrganizationsEnabled;
    AppConfig.FeatureProject = FeatureProject;
  });

  it('links each membership to its admin page', async () => {
    renderUser(supportApi(details()));

    await expect.element(linkTo('Acme')).toHaveAttribute('href', '/admin/organizations/o1');
    await expect.element(linkTo('Research')).toHaveAttribute('href', '/admin/organizations/o1/department/d1');
    await expect.element(linkTo('Rockets')).toHaveAttribute('href', '/admin/organizations/o1/department/d1/team/t1');
    await expect.element(linkTo('Anvils')).toHaveAttribute('href', '/admin/organizations/o1/team/t2');
    await expect.element(linkTo('Loners')).toHaveAttribute('href', '/admin/teams/t3');
    // projects have no admin page
    await expect.element(page.getByText('Tunnel')).toBeInTheDocument();
    expect(page.getByRole('link', { name: 'Tunnel' }).query()).toBeNull();
  });

  it('shows the role, parents and whether each membership is disabled', async () => {
    renderUser(supportApi(details()));

    const departments = page.getByTestId('admin-user-departments');
    await expect.element(departments.getByText('MEMBER')).toBeInTheDocument();
    await expect.element(departments.getByText('Acme')).toBeInTheDocument();
    await expect.element(departments.getByText('Disabled')).toBeInTheDocument();
    await expect.element(page.getByTestId('admin-user-projects').getByText('Acme / Research / Rockets')).toBeVisible();
  });

  it('lists support tickets with who they are assigned to', async () => {
    renderUser(supportApi(details()));

    await expect.element(linkTo('k1')).toHaveAttribute('href', '/admin/support-tickets/k1');
    const section = page.getByTestId('admin-user-support-tickets');
    await expect.element(section.getByText('Thor')).toBeInTheDocument();
    await expect.element(section.getByText('Open')).toBeInTheDocument();
  });

  it('gets the next page of support tickets', async () => {
    const xfetch = supportApi(details(), memberships, tickets, 30);
    renderUser(xfetch);

    const section = page.getByTestId('admin-user-support-tickets');
    await userEvent.click(section.getByRole('button', { name: 'Next' }));

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/admin/users/u2/support-tickets?limit=20&offset=20'),
    );
  });

  it('says when there is nothing to show', async () => {
    renderUser(supportApi(details(), noMemberships, []));

    for (const text of ['organizations', 'departments', 'teams', 'projects', 'support tickets']) {
      await expect.element(page.getByText(`This user has no ${text}.`)).toBeInTheDocument();
    }
  });

  it('hides the sections of features that are turned off', async () => {
    AppConfig.OrganizationsEnabled = false;
    AppConfig.FeatureProject = false;
    renderUser(supportApi(details()));

    await expect.element(page.getByTestId('admin-user-teams')).toBeInTheDocument();
    expect(page.getByTestId('admin-user-organizations').query()).toBeNull();
    expect(page.getByTestId('admin-user-departments').query()).toBeNull();
    expect(page.getByTestId('admin-user-projects').query()).toBeNull();
  });

  it('links teams to their own page and names no organization while organizations are off', async () => {
    AppConfig.OrganizationsEnabled = false;
    renderUser(supportApi(details()));

    await expect.element(linkTo('Rockets')).toHaveAttribute('href', '/admin/teams/t1');
    await expect.element(page.getByTestId('admin-user-projects').getByText('Rockets')).toBeVisible();
    expect(page.getByText('Acme').query()).toBeNull();
  });

  it('shows the account facts in the header', async () => {
    renderUser(supportApi(details({ disabled: true, mfaEnabled: true })));

    const facts = page.getByTestId('admin-user-facts');
    await expect.element(facts.getByText('Disabled')).toBeInTheDocument();
    await expect.element(facts.getByText('Not verified')).toBeInTheDocument();
    await expect.element(facts.getByText('2FA on')).toBeInTheDocument();
  });

  it('shows none of the warnings for a verified account without them', async () => {
    renderUser(supportApi(details({ verified: true, disabled: false, mfaEnabled: false })));

    const facts = page.getByTestId('admin-user-facts');
    await expect.element(facts.getByText('Verified')).toBeInTheDocument();
    expect(facts.getByText('Disabled').query()).toBeNull();
    expect(facts.getByText('2FA on').query()).toBeNull();
  });

  it('says so when they could not be loaded', async () => {
    const base = apiFor(details());
    const notes = notifications();
    renderUser(
      vi.fn((endpoint: string) =>
        endpoint.startsWith('/api/admin/users/u2/')
          ? Promise.reject([new Error('boom'), new Response('{}', { status: 500 })])
          : base(endpoint),
      ),
      notes,
    );

    await vi.waitFor(() => expect(notes.danger).toHaveBeenCalledWith("Couldn't load the user's memberships."));
    expect(notes.danger).toHaveBeenCalledWith("Couldn't load the user's support tickets.");
    expect(page.getByText('This user has no teams.').query()).toBeNull();
  });
});
