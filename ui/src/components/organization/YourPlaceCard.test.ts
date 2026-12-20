import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import YourPlaceCard from './YourPlaceCard.svelte';
import { rememberOrgProfiles } from './orgProfiles.svelte';
import { rememberScopeFeatures } from '../settings/featureVisibility.svelte';

const nothing = { departments: [], teams: [], managers: [], reports: [] };
const everything = {
  departments: [{ id: 'd1', name: 'Engineering', color: 'gray', logoVersion: 0 }],
  teams: [
    { id: 't1', name: 'Alpha', color: 'gray', logoVersion: 0 },
    { id: 't2', name: 'Beta', color: 'gray', logoVersion: 0, departmentId: 'd1' },
  ],
  managers: [{ id: 'u2', name: 'Morgan', roleName: 'Engineering Manager', roleKind: 'reporting', isPrimary: true }],
  reports: [{ id: 'u3', name: 'Riley', roleName: 'Tech Lead', roleKind: 'reporting' }],
};

// each test has an organization of its own, as whether it uses profiles is remembered
function setup(organizationId: string, data: object, { failing = false, profiles = true } = {}) {
  rememberOrgProfiles(`/api/organizations/${organizationId}`, { enabled: profiles } as any);
  const xfetch = vi.fn(() =>
    failing
      ? Promise.reject([new Error('nope'), { status: 500 }])
      : Promise.resolve({ json: () => Promise.resolve({ data }) } as Response),
  );
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  render(YourPlaceCard, { xfetch, notifications, organizationId });

  return { xfetch, notifications };
}

const card = () => page.getByRole('region', { name: 'Your place' });
const link = (name: string) => page.getByRole('link', { name });

describe('YourPlaceCard', () => {
  it('links your departments, teams, manager and direct reports', async () => {
    const { xfetch } = setup('o1', everything);

    await expect.element(link('Engineering')).toHaveAttribute('href', '/organization/o1/department/d1');
    await expect.element(link('Alpha')).toHaveAttribute('href', '/organization/o1/team/t1');
    await expect.element(link('Beta')).toHaveAttribute('href', '/organization/o1/department/d1/team/t2');
    await expect.element(link('Morgan')).toHaveAttribute('href', '/organization/o1/people/u2');
    await expect.element(link('Riley')).toHaveAttribute('href', '/organization/o1/people/u3');
    await expect.element(card()).toHaveTextContent(/Reports to.*Morgan\s*Engineering Manager/);
    await expect.element(card()).toHaveTextContent(/Direct reports.*Riley\s*Tech Lead/);
    expect(xfetch).toHaveBeenCalledWith('/api/organizations/o1/your-place');
  });

  it('names people without linking them when there are no profiles to open', async () => {
    setup('o2', everything, { profiles: false });

    await expect.element(card()).toHaveTextContent('Morgan');
    expect(link('Morgan').query()).toBeNull();
    expect(link('Riley').query()).toBeNull();
  });

  it('does not link people to a directory the organization has hidden', async () => {
    rememberScopeFeatures('/api/organizations/o6', { hidden: ['directory'], inherited: [] });
    setup('o6', everything);

    await expect.element(card()).toHaveTextContent('Morgan');
    expect(link('Morgan').query()).toBeNull();
  });

  it('shows someone who leads you twice over through roles of the same name', async () => {
    setup('o7', { ...nothing, managers: [everything.managers[0], everything.managers[0]] });

    await expect.element(card()).toHaveTextContent(/Morgan.*Morgan/s);
  });

  it('leaves out what it has nothing for', async () => {
    setup('o3', { ...nothing, teams: everything.teams });

    await expect.element(card()).toHaveTextContent('Teams');
    await expect.element(card()).not.toHaveTextContent(/Departments|Reports to|Direct reports/);
  });

  it('is not shown when there is nothing to show', async () => {
    const { xfetch } = setup('o4', nothing);

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalled());
    await new Promise(resolve => setTimeout(resolve, 50));
    expect(card().query()).toBeNull();
  });

  it('says when it cannot be loaded', async () => {
    const { notifications } = setup('o5', nothing, { failing: true });

    await vi.waitFor(() => expect(notifications.danger).toHaveBeenCalledWith('Failed to get your place'));
    expect(card().query()).toBeNull();
  });
});
