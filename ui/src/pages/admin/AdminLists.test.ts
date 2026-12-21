import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';

import { AppConfig } from '../../config';
import { user } from '../../stores';
import Organizations from './team/Organizations.svelte';
import Teams from './team/Teams.svelte';
import Users from './user/Users.svelte';

const notifications = () =>
  ({ success: vi.fn(), danger: vi.fn(), warning: vi.fn(), info: vi.fn(), show: vi.fn(), removeToast: vi.fn() }) as any;

const apiFor = (data: unknown[] = [], count = data.length) =>
  vi.fn((_endpoint: string) => Promise.resolve(new Response(JSON.stringify({ data, meta: { count } }))));

const person = (name: string) => ({
  id: name,
  name,
  email: `${name}@example.com`,
  rank: 'REGISTERED',
  verified: true,
});

const team = (overrides: Record<string, unknown>) => ({
  createdDate: '2026-01-01T00:00:00Z',
  updatedDate: '2026-01-01T00:00:00Z',
  ...overrides,
});

const visit = (query: string) =>
  window.history.replaceState(window.history.state, '', query || window.location.pathname);
const startPath = window.location.pathname + window.location.search;
const organizationsEnabled = AppConfig.OrganizationsEnabled;
const asked = (xfetch: ReturnType<typeof apiFor>) => xfetch.mock.lastCall?.[0];

beforeEach(() => {
  user.create({ id: 'admin-id', name: 'Admin', rank: 'ADMIN' } as any);
  visit('');
  AppConfig.OrganizationsEnabled = true;
});
afterEach(() => {
  window.history.replaceState(window.history.state, '', startPath);
  AppConfig.OrganizationsEnabled = organizationsEnabled;
  user.delete();
});

describe('Admin users list', () => {
  const show = (xfetch: ReturnType<typeof apiFor>, notes = notifications()) => {
    render(Users, { xfetch, router: { route: vi.fn() }, notifications: notes });
    return notes;
  };

  it('asks for what the address says to', async () => {
    visit('?search=ada&disabled=true&unverified=true&inactive=90&page=3');
    const xfetch = apiFor([person('Ada')], 201);
    show(xfetch);

    await expect.element(page.getByRole('link', { name: 'Ada' })).toBeVisible();
    expect(xfetch.mock.calls.map(c => c[0])).toEqual([
      '/api/admin/users?limit=100&offset=200&search=ada&disabled=true&unverified=true&inactive=90',
    ]);
    await expect.element(page.getByRole('textbox', { name: 'Name or email' })).toHaveValue('ada');
    await expect.element(page.getByRole('checkbox', { name: 'Disabled only' })).toBeChecked();
    await expect.element(page.getByRole('checkbox', { name: 'Unverified only' })).toBeChecked();
    await expect.element(page.getByRole('combobox', { name: 'Inactive for' })).toHaveValue('90');
    expect(window.location.search).toContain('page=3');
  });

  it('returns to page 1 and keeps the filter in the address when one changes', async () => {
    visit('?page=2');
    const xfetch = apiFor([person('Ada')], 150);
    show(xfetch);
    await expect.element(page.getByRole('link', { name: 'Ada' })).toBeVisible();

    await userEvent.selectOptions(page.getByRole('combobox', { name: 'Inactive for' }), '30');

    await vi.waitFor(() => expect(asked(xfetch)).toBe('/api/admin/users?limit=100&offset=0&inactive=30'));
    expect(window.location.search).toBe('?inactive=30');
    await expect.element(page.getByText(/Activity is only accurate/)).toBeVisible();

    await userEvent.click(page.getByText('Disabled only'));

    await vi.waitFor(() => expect(asked(xfetch)).toBe('/api/admin/users?limit=100&offset=0&disabled=true&inactive=30'));
  });

  it('searches by name or email, three characters or more', async () => {
    const xfetch = apiFor([person('Ada')]);
    const notes = show(xfetch);
    const box = page.getByRole('textbox', { name: 'Name or email' });

    await userEvent.fill(box, 'ad');
    await userEvent.keyboard('{Enter}');
    expect(notes.danger).toHaveBeenCalledWith('Search value must be at least 3 characters');
    expect(window.location.search).toBe('');

    await userEvent.fill(box, 'a&b');
    await userEvent.keyboard('{Enter}');

    await vi.waitFor(() => expect(asked(xfetch)).toBe('/api/admin/users?limit=100&offset=0&search=a%26b'));
  });

  it('leaves out a search in the address that is too short to ask for', async () => {
    visit('?search=ab');
    const xfetch = apiFor([person('Ada')]);
    show(xfetch);

    await expect.element(page.getByRole('link', { name: 'Ada' })).toBeVisible();
    expect(asked(xfetch)).toBe('/api/admin/users?limit=100&offset=0');
  });

  it('says when nothing matches and clears the filters', async () => {
    visit('?search=nobody&unverified=true');
    const xfetch = apiFor();
    show(xfetch);

    await expect.element(page.getByText('No users found')).toBeVisible();
    await userEvent.click(page.getByRole('button', { name: 'Clear search and filters' }));

    await vi.waitFor(() => expect(asked(xfetch)).toBe('/api/admin/users?limit=100&offset=0'));
    expect(window.location.search).toBe('');
    await expect.element(page.getByRole('textbox', { name: 'Name or email' })).toHaveValue('');
  });

  it('drops the filters when the address loses them while the list stays shown', async () => {
    visit('?search=ada');
    const xfetch = apiFor([person('Ada')]);
    show(xfetch);
    await expect.element(page.getByRole('link', { name: 'Ada' })).toBeVisible();

    // the router reuses the page when its link in the side navigation is followed
    visit('');
    window.dispatchEvent(new Event('replacestate'));

    await vi.waitFor(() => expect(asked(xfetch)).toBe('/api/admin/users?limit=100&offset=0'));
    await expect.element(page.getByRole('textbox', { name: 'Name or email' })).toHaveValue('');
  });

  it('goes to the last page when the address is past it', async () => {
    visit('?page=9');
    const xfetch = vi.fn((endpoint: string) =>
      Promise.resolve(
        new Response(
          JSON.stringify({ data: endpoint.includes('offset=100') ? [person('Ada')] : [], meta: { count: 101 } }),
        ),
      ),
    );
    show(xfetch);

    await expect.element(page.getByRole('link', { name: 'Ada' })).toBeVisible();
    expect(window.location.search).toBe('?page=2');
  });
});

describe('Admin organizations list', () => {
  it('searches by name and counts what matches', async () => {
    const xfetch = apiFor([team({ id: 'o1', name: 'Acme' })]);
    render(Organizations, { xfetch, router: { route: vi.fn() }, notifications: notifications() });
    await expect.element(page.getByRole('link', { name: 'Acme' })).toBeVisible();

    await userEvent.fill(page.getByRole('textbox', { name: 'Name' }), 'acm');
    await userEvent.keyboard('{Enter}');

    await vi.waitFor(() => expect(asked(xfetch)).toBe('/api/admin/organizations?limit=100&offset=0&search=acm'));
    expect(window.location.search).toBe('?search=acm');
  });

  it('says when there are none', async () => {
    render(Organizations, { xfetch: apiFor(), router: { route: vi.fn() }, notifications: notifications() });

    await expect.element(page.getByText('No organizations found')).toBeVisible();
    expect(page.getByRole('button', { name: 'Clear search and filters' }).query()).toBeNull();
  });
});

describe('Admin teams list', () => {
  it('can include organization and department teams, named with their parents', async () => {
    const xfetch = apiFor([
      team({
        id: 't1',
        name: 'Rockets',
        organization_id: 'o1',
        organizationName: 'Acme',
        department_id: 'd1',
        departmentName: 'Research',
      }),
      team({ id: 't2', name: 'Anvils', organization_id: 'o1', organizationName: 'Acme' }),
    ]);
    render(Teams, { xfetch, router: { route: vi.fn() }, notifications: notifications() });
    await vi.waitFor(() => expect(asked(xfetch)).toBe('/api/admin/teams?limit=100&offset=0'));

    await userEvent.click(page.getByText('Include organization and department teams'));

    await vi.waitFor(() => expect(asked(xfetch)).toBe('/api/admin/teams?limit=100&offset=0&scope=all'));
    expect(window.location.search).toBe('?scope=all');
    await expect.element(page.getByRole('cell', { name: 'Research' })).toBeVisible();
    await expect
      .element(page.getByRole('link', { name: 'Rockets' }))
      .toHaveAttribute('href', '/admin/organizations/o1/department/d1/team/t1');
    await expect
      .element(page.getByRole('link', { name: 'Anvils' }))
      .toHaveAttribute('href', '/admin/organizations/o1/team/t2');
  });
});
