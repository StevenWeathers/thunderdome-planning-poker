import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import Organization from './Organization.svelte';
import { rememberScopeFeatures } from '../../components/settings/featureVisibility.svelte';
import { AppConfig } from '../../config';
import { user } from '../../stores';

const metrics = {
  user_count: 41,
  department_count: 3,
  team_count: 7,
  project_count: 5,
  poker_count: 900,
  retro_count: 800,
  storyboard_count: 700,
  team_checkin_count: 600,
  estimation_scale_count: 2,
  retro_template_count: 4,
  recent_poker_count: 12,
  recent_retro_count: 8,
  recent_storyboard_count: 2,
  recent_team_checkin_count: 130,
};

const attention = {
  pendingInvites: [],
  expiredInvites: [],
  membersWithoutTeam: [],
  teamsWithoutAdmin: [],
  expiringCredentials: 0,
  onboardings: [],
};

// each test has an organization of its own, as what one hides is remembered
function setup(id: string, { failing = false, role = 'MEMBER' } = {}) {
  const xfetch = vi.fn((url: string) => {
    if (failing && url.endsWith('/metrics')) {
      return Promise.reject([new Error('nope'), { status: 500 }]);
    }
    const data = url.endsWith('/metrics')
      ? metrics
      : url.endsWith('/needs-attention')
        ? attention
        : url.endsWith('/setup-checklist')
          ? { dismissed: true }
          : url === `/api/organizations/${id}`
            ? { organization: { id, name: 'Acme' }, role }
            : [];

    return Promise.resolve({ json: () => Promise.resolve({ data, meta: { count: 0 } }) } as Response);
  });
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  render(Organization, { xfetch, router: { route: vi.fn() }, notifications, organizationId: id });

  return { xfetch, notifications };
}

const totals = () => page.getByRole('region', { name: 'Totals' });
const recent = () => page.getByRole('region', { name: 'Last 30 days' });

describe('Organization', () => {
  const flags = { ...AppConfig };
  const asked = (xfetch: ReturnType<typeof setup>['xfetch'], path: string) =>
    xfetch.mock.calls.some(([url]) => url.endsWith(path));

  beforeEach(() => {
    user.create({ id: 'u1', name: 'Sam', rank: 'REGISTERED' } as any);
    Object.assign(AppConfig, { FeaturePoker: true, FeatureRetro: true, FeatureStoryboard: true, FeatureProject: true });
  });
  afterEach(() => {
    user.delete();
    Object.assign(AppConfig, flags);
  });

  it('shows the totals apart from the last 30 days of activity', async () => {
    setup('o1');

    await expect.element(totals()).toHaveTextContent(/People\s*41\s*Departments\s*3\s*Teams\s*7\s*Projects\s*5/);
    await expect
      .element(recent())
      .toHaveTextContent(/Planning Poker games\s*12\s*Retrospectives\s*8\s*Story Mapping\s*2\s*Team Checkins\s*130/);
    await expect.element(page.getByText('900')).not.toBeInTheDocument();
    await expect.element(page.getByText('Retro Templates')).not.toBeInTheDocument();
    await expect.element(page.getByText('Custom Estimation Scales')).not.toBeInTheDocument();
  });

  it('offers admins alone an export of the people', async () => {
    setup('export-member');
    await expect.element(totals()).toBeInTheDocument();
    expect(page.getByRole('button', { name: 'Export people' }).query()).toBeNull();

    setup('export-admin', { role: 'ADMIN' });
    await expect.element(page.getByRole('button', { name: 'Export people' })).toBeInTheDocument();
  });

  it('leaves out the counts of features that are disabled or hidden', async () => {
    Object.assign(AppConfig, { FeaturePoker: false, FeatureProject: false });
    rememberScopeFeatures('/api/organizations/o2', { hidden: ['retro', 'checkin'], inherited: [] });
    setup('o2');

    await expect.element(recent()).toHaveTextContent(/Story Mapping\s*2/);
    await expect.element(recent()).not.toHaveTextContent(/Poker|Retros|Checkins/);
    await expect.element(totals()).not.toHaveTextContent('Projects');
  });

  it('leaves out recent activity when none of it can be shown', async () => {
    Object.assign(AppConfig, { FeaturePoker: false, FeatureRetro: false, FeatureStoryboard: false });
    rememberScopeFeatures('/api/organizations/o3', { hidden: ['checkin'], inherited: [] });
    setup('o3');

    await expect.element(totals()).toHaveTextContent(/Teams\s*7/);
    await expect.element(recent()).not.toBeInTheDocument();
  });

  it('says when the metrics cannot be loaded', async () => {
    const { notifications } = setup('o4', { failing: true });

    await vi.waitFor(() => expect(notifications.danger).toHaveBeenCalledWith('Failed to get organization metrics'));
  });

  it('asks what needs attention and how set up the organization is for admins only', async () => {
    const member = setup('org-member');
    await expect.element(totals()).toBeVisible();
    expect(asked(member.xfetch, '/needs-attention')).toBe(false);
    expect(asked(member.xfetch, '/setup-checklist')).toBe(false);

    const admin = setup('org-admin', { role: 'ADMIN' });
    await vi.waitFor(() => expect(asked(admin.xfetch, '/needs-attention')).toBe(true));
    expect(asked(admin.xfetch, '/setup-checklist')).toBe(true);
  });
});
