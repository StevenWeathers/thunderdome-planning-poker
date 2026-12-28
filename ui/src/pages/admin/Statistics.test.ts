import { beforeEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';

import Statistics from './Statistics.svelte';
import { user } from '../../stores';
import { AppConfig } from '../../config';

vi.mock('../../config', async importOriginal => {
  const config = await importOriginal<typeof import('../../config')>();
  return {
    ...config,
    AppConfig: {
      ...config.AppConfig,
      OrganizationsEnabled: true,
      FeaturePoker: true,
      FeatureRetro: true,
      FeatureSprintReview: true,
      FeatureStoryboard: false,
      FeatureProject: true,
      FeatureHealthCheck: true,
      ExternalAPIEnabled: false,
    },
  };
});

const areas: Record<string, unknown> = {
  users: { counts: { registeredUserCount: 1234, unregisteredUserCount: 5, apikeyCount: 9 }, breakdowns: {} },
  projects: {
    counts: {
      projectCount: 3,
      attachmentStorageBytes: 5 * 1024 * 1024,
      testCaseCount: 21,
      testPlanCount: 4,
      testRunCount: 8,
      testResultCount: 1500,
      testCaseLast30DaysCount: 6,
    },
    breakdowns: { workItemCountsByType: { bug: 101, story: 202 } },
  },
  integrations: {
    counts: { integrationConnectionCount: 6 },
    breakdowns: { integrationConnectionsByProvider: { jira_cloud: 2 } },
  },
  retros: { counts: { retroCount: 42 }, breakdowns: {} },
  'sprint-reviews': {
    counts: {
      sprintReviewCount: 11,
      activeSprintReviewCount: 2,
      activeSprintReviewUserCount: 4,
      sprintReviewItemCount: 31,
      sprintReviewFeedbackCount: 57,
    },
    breakdowns: {},
  },
  poker: { counts: { liveBattleCount: 12, asyncBattleCount: 3 }, breakdowns: {} },
};

const respond = (data: unknown) => Promise.resolve({ json: () => ({ data }) });

function setup(answer = (area: string) => respond(areas[area])) {
  const xfetch = vi.fn((url: string) => answer(url.replace('/api/admin/stats/', '')));
  render(Statistics, { xfetch, notifications: { danger: vi.fn() }, router: { route: vi.fn() } } as any);

  return { xfetch };
}

const section = (name: string) => page.getByRole('button', { name, exact: true });
const stat = (key: string) => page.getByTestId(`stat-${key}`);

describe('Admin statistics page', () => {
  beforeEach(() => {
    user.create({ id: 'admin-id', name: 'Admin', rank: 'ADMIN' } as any);
  });

  it('starts with only users and access open, and reads only it', async () => {
    const { xfetch } = setup();

    await expect.element(stat('registeredUserCount')).toHaveTextContent(/Registered Users\s*1,234/);
    await expect.element(section('Users and access')).toHaveAttribute('aria-expanded', 'true');
    await expect.element(section('Retrospectives')).toHaveAttribute('aria-expanded', 'false');
    expect(xfetch.mock.calls).toEqual([['/api/admin/stats/users']]);
    // the API is off
    expect(stat('apikeyCount').query()).toBeNull();
    expect(section('Story Mapping').query()).toBeNull();
  });

  it('reads a section the first time it is opened', async () => {
    const { xfetch } = setup();

    await section('Retrospectives').click();
    await expect.element(stat('retroCount')).toHaveTextContent('42');
    await section('Retrospectives').click();
    await expect.element(stat('retroCount')).not.toBeVisible();
    await section('Retrospectives').click();
    await expect.element(stat('retroCount')).toBeVisible();

    expect(xfetch.mock.calls.filter(([url]) => url === '/api/admin/stats/retros')).toHaveLength(1);
  });

  it('shows the Sprint Review counts', async () => {
    setup();

    await section('Sprint Reviews').click();
    await expect.element(stat('sprintReviewCount')).toHaveTextContent(/Sprint Reviews\s*11/);
    await expect.element(stat('activeSprintReviewCount')).toHaveTextContent(/Active Sprint Reviews\s*2/);
    await expect.element(stat('activeSprintReviewUserCount')).toHaveTextContent(/Active Sprint Review Users\s*4/);
    await expect.element(stat('sprintReviewItemCount')).toHaveTextContent(/Sprint Review Items\s*31/);
    await expect.element(stat('sprintReviewFeedbackCount')).toHaveTextContent(/Sprint Review Feedback\s*57/);
  });

  it('has no Sprint Reviews section when they are off', async () => {
    AppConfig.FeatureSprintReview = false;
    setup();

    await expect.element(section('Retrospectives')).toBeVisible();
    expect(section('Sprint Reviews').query()).toBeNull();
    AppConfig.FeatureSprintReview = true;
  });

  it('shows breakdowns and sizes', async () => {
    setup();

    await section('Projects').click();
    await expect.element(stat('workItemCountsByType-bug')).toHaveTextContent(/bug\s*101/);
    await expect.element(stat('workItemCountsByType-story')).toHaveTextContent(/story\s*202/);
    await expect.element(stat('attachmentStorageBytes')).toHaveTextContent('5 MB');
    await expect.element(stat('testCaseCount')).toHaveTextContent(/Test cases\s*21/);
    await expect.element(stat('testPlanCount')).toHaveTextContent(/Test plans\s*4/);
    await expect.element(stat('testRunCount')).toHaveTextContent(/Test runs\s*8/);
    await expect.element(stat('testResultCount')).toHaveTextContent(/Test results\s*1,500/);
    await expect.element(stat('testCaseLast30DaysCount')).toHaveTextContent(/New test cases\s*6/);

    await section('Integrations').click();
    await expect.element(stat('integrationConnectionsByProvider-jira_cloud')).toHaveTextContent(/Jira Cloud\s*2/);
  });

  it('shows how many Planning Poker games there are of each type', async () => {
    setup();

    await section('Planning Poker').click();
    await expect.element(page.getByRole('heading', { name: 'Games by Type' })).toBeVisible();
    await expect.element(stat('liveBattleCount')).toHaveTextContent(/Live\s*12/);
    await expect.element(stat('asyncBattleCount')).toHaveTextContent(/Asynchronous\s*3/);
    await expect.element(stat('affinityBattleCount')).toHaveTextContent(/Affinity Estimation\s*0/);
  });

  it('says when a section fails, which can be tried again, without holding up the others', async () => {
    let fail = true;
    setup(area => (area === 'retros' && fail ? Promise.reject([new Error('nope')]) : respond(areas[area])));

    await section('Retrospectives').click();
    await expect.element(page.getByText('These numbers could not be read.')).toBeVisible();
    await expect.element(stat('registeredUserCount')).toBeVisible();

    fail = false;
    await page.getByRole('button', { name: 'Try again' }).click();
    await expect.element(stat('retroCount')).toHaveTextContent('42');
  });
});
