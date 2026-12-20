import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import TeamGames from './TeamGames.svelte';
import { user } from '../../stores';
import { AppConfig } from '../../config';
import { rememberScopeFeatures } from '../../components/settings/featureVisibility.svelte';

function setup(kind: 'battles' | 'retros' | 'storyboards', organizationId?: string, departmentId?: string) {
  const xfetch = vi.fn((url: string) => {
    let data: any = [];
    if (/\/teams\/t1$/.test(url)) {
      data = {
        team: { id: 't1', name: 'Rockets' },
        organization: { id: 'o1', name: 'Org' },
        department: { id: 'd1', name: 'Dept' },
        teamRole: 'MEMBER',
      };
    } else if (url.includes(`/${kind}?`)) {
      data = [{ id: 'i1', name: 'Sprint review', users: [], facilitators: [], plans: [] }];
    }

    return Promise.resolve({ json: () => Promise.resolve({ data, meta: { count: 30 } }) } as Response);
  });
  render(TeamGames, {
    xfetch,
    router: { route: vi.fn() },
    notifications: { success: vi.fn(), danger: vi.fn() } as any,
    organizationId,
    departmentId,
    teamId: 't1',
    kind,
  });

  return xfetch;
}

describe('TeamGames', () => {
  beforeEach(() => {
    user.create({ id: 'u1', name: 'Sam', rank: 'REGISTERED' } as any);
  });

  afterEach(() => {
    user.delete();
  });

  it.each(['battles', 'retros', 'storyboards'] as const)('pages the %s of the team', async kind => {
    const xfetch = setup(kind);

    await expect.element(page.getByText('Sprint review')).toBeVisible();
    expect(xfetch).toHaveBeenCalledWith(`/api/teams/t1/${kind}?limit=12&offset=0`);
  });

  it('asks for the next page of the list', async () => {
    const xfetch = setup('retros');

    await expect.element(page.getByText('Sprint review')).toBeVisible();
    await page.getByRole('button', { name: '2', exact: true }).click();

    expect(xfetch).toHaveBeenCalledWith('/api/teams/t1/retros?limit=12&offset=12');
  });

  it('reads the list of a department team through its organization', async () => {
    const xfetch = setup('storyboards', 'o1', 'd1');

    await expect.element(page.getByText('Sprint review')).toBeVisible();
    expect(xfetch).toHaveBeenCalledWith('/api/organizations/o1/departments/d1/teams/t1/storyboards?limit=12&offset=0');
  });

  it('is listed in the team navigation and marked as the current page', async () => {
    const retroEnabled = AppConfig.FeatureRetro;
    AppConfig.FeatureRetro = true;
    setup('retros');

    const link = page.getByRole('link', { name: 'Retrospectives' });
    await expect.element(link).toHaveAttribute('href', '/team/t1/retros');
    await expect.element(link).toHaveClass(/bg-indigo-500/);
    AppConfig.FeatureRetro = retroEnabled;
  });

  it('says the feature is hidden, and leaves out its nav entry, when the team hides it', async () => {
    const retroEnabled = AppConfig.FeatureRetro;
    AppConfig.FeatureRetro = true;
    rememberScopeFeatures('/api/teams/t1', { hidden: ['retro'], inherited: [] });
    setup('retros');

    await expect.element(page.getByTestId('feature-hidden')).toBeVisible();
    expect(page.getByTestId('team-games-list').query()).toBeNull();
    expect(page.getByRole('link', { name: 'Retrospectives' }).query()).toBeNull();

    rememberScopeFeatures('/api/teams/t1', { hidden: [], inherited: [] });
    AppConfig.FeatureRetro = retroEnabled;
  });
});
