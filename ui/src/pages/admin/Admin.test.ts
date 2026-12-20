import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';

import Admin from './Admin.svelte';
import { user } from '../../stores';

vi.mock('../../config', async importOriginal => {
  const config = await importOriginal<typeof import('../../config')>();
  return {
    ...config,
    AppConfig: {
      ...config.AppConfig,
      FeatureHealthCheck: true,
      OrganizationsEnabled: true,
      FeatureRetro: true,
      FeatureStoryboard: true,
      FeatureProject: true,
      FeatureProjectWebhooks: true,
    },
  };
});

describe('Admin dashboard', () => {
  it('shows the health check, template and activity tallies', async () => {
    user.create({ id: 'admin-id', name: 'Admin', rank: 'ADMIN' } as any);
    const stats = {
      unregisteredUserCount: 0,
      registeredUserCount: 0,
      apikeyCount: 0,
      battleCount: 0,
      activeBattleCount: 0,
      activeBattleUserCount: 0,
      planCount: 0,
      organizationCount: 0,
      orgSSOConfiguredCount: 7,
      orgSSOActiveCount: 5,
      orgSSORequiredCount: 3,
      departmentCount: 0,
      teamCount: 0,
      teamCheckinsCount: 0,
      retroCount: 0,
      activeRetroCount: 0,
      activeRetroUserCount: 0,
      retroItemCount: 0,
      retroActionCount: 0,
      storyboardCount: 0,
      activeStoryboardCount: 0,
      activeStoryboardUserCount: 0,
      storyboardGoalCount: 0,
      storyboardColumnCount: 0,
      storyboardStoryCount: 0,
      storyboardPersonaCount: 0,
      estimationScaleCount: 0,
      publicEstimationScaleCount: 0,
      organizationEstimationScaleCount: 0,
      teamEstimationScaleCount: 0,
      userSubscriptionActiveCount: 0,
      teamSubscriptionActiveCount: 0,
      orgSubscriptionActiveCount: 0,
      retroTemplateCount: 0,
      organizationRetroTemplateCount: 0,
      teamRetroTemplateCount: 0,
      publicRetroTemplateCount: 0,
      colorLegendTemplateCount: 0,
      publicColorLegendTemplateCount: 13,
      organizationColorLegendTemplateCount: 0,
      teamColorLegendTemplateCount: 0,
      personaTemplateCount: 0,
      publicPersonaTemplateCount: 0,
      organizationPersonaTemplateCount: 0,
      teamPersonaTemplateCount: 17,
      retroGroupCount: 19,
      retroTagCount: 0,
      retroItemCommentCount: 0,
      retroActionCommentCount: 0,
      storyboardStoryCommentCount: 23,
      healthCheckTemplateCount: 0,
      publicHealthCheckTemplateCount: 0,
      organizationHealthCheckTemplateCount: 0,
      teamHealthCheckTemplateCount: 29,
      projectCount: 0,
      openSupportTicketCount: 0,
      teamHealthChecksCount: 42,
    };
    const xfetch = vi.fn().mockResolvedValue({ json: () => Promise.resolve({ data: stats }) });

    render(Admin, { xfetch, router: { route: vi.fn() }, notifications: { danger: vi.fn() } as any });

    await expect.element(page.getByText('42', { exact: true })).toBeInTheDocument();
    const labelFor = (count: string) =>
      page.getByText(count, { exact: true }).element().previousElementSibling?.textContent?.trim();
    expect(labelFor('42')).toBe('Health Checks');
    expect(labelFor('13')).toBe('Public Color Legend Templates');
    expect(labelFor('17')).toBe('Team Persona Templates');
    expect(labelFor('19')).toBe('Retro Item Groups');
    expect(labelFor('23')).toBe('Storyboard Story Comments');
    expect(labelFor('29')).toBe('Team Health Check Templates');
    expect(labelFor('7')).toBe('Configured SSO');
    expect(labelFor('5')).toBe('Active SSO');
    expect(labelFor('3')).toBe('Required SSO');
  });

  it('shows the project, wiki, planning and integration counts', async () => {
    user.create({ id: 'admin-id', name: 'Admin', rank: 'ADMIN' } as any);
    const stats = {
      workItemCount: 311,
      workItemCountsByType: { bug: 101, story: 202 },
      customItemTypeCount: 21,
      customTypeWorkItemCount: 58,
      sprintCount: 12,
      attachmentCount: 14,
      attachmentStorageBytes: 5 * 1024 * 1024,
      wikiPageCount: 77,
      roadmapCount: 8,
      incidentCount: 9,
      integrationConnectionCount: 6,
      integrationConnectionsByProvider: { linear: 4, jira_cloud: 2 },
      projectWebhookCount: 15,
      assignedOrganizationRoleCount: 401,
      reportingLineCount: 402,
      skillCount: 403,
      memberSkillCount: 404,
      credentialRecordCount: 405,
      disabledMemberCount: 406,
      reviewCycleCount: 407,
      submittedReviewCount: 408,
      oneOnOneMeetingCount: 409,
      personalGoalCount: 410,
      competencyCount: 411,
      shoutoutCount: 412,
      privateFeedbackCount: 413,
      organizationWebhookCount: 414,
      workItemLast30DaysCount: 33,
    };
    const xfetch = vi.fn().mockResolvedValue({ json: () => Promise.resolve({ data: stats }) });

    render(Admin, { xfetch, router: { route: vi.fn() }, notifications: { danger: vi.fn() } as any });

    await expect.element(page.getByText('311', { exact: true })).toBeInTheDocument();
    const labelFor = (count: string) =>
      page.getByText(count, { exact: true }).element().previousElementSibling?.textContent?.trim();
    expect(labelFor('311')).toBe('Work Items');
    expect(labelFor('101')).toBe('bug');
    expect(labelFor('202')).toBe('story');
    expect(labelFor('21')).toBe('Custom Types');
    expect(labelFor('58')).toBe('Work Items with Custom Types');
    expect(labelFor('12')).toBe('Sprints');
    expect(labelFor('5.0 MB')).toBe('Storage Used');
    expect(labelFor('77')).toBe('Wiki Pages');
    expect(labelFor('8')).toBe('Roadmaps');
    expect(labelFor('9')).toBe('Incidents');
    expect(labelFor('4')).toBe('Linear');
    expect(labelFor('15')).toBe('Project Webhooks');
    expect(labelFor('33')).toBe('New Work Items');
    expect(labelFor('401')).toBe('Assigned Roles');
    expect(labelFor('402')).toBe('Reporting Lines');
    expect(labelFor('403')).toBe('Skills');
    expect(labelFor('404')).toBe('Skills on Profiles');
    expect(labelFor('405')).toBe('Certification Records');
    expect(labelFor('406')).toBe('Disabled Members');
    expect(labelFor('407')).toBe('Review Cycles');
    expect(labelFor('408')).toBe('Reviews Submitted');
    expect(labelFor('409')).toBe('1:1 Meetings Held');
    expect(labelFor('410')).toBe('Personal Goals');
    expect(labelFor('411')).toBe('Competencies');
    expect(labelFor('412')).toBe('Shoutouts');
    expect(labelFor('413')).toBe('Private Feedback');
    expect(labelFor('414')).toBe('Organization Webhooks');
  });
});
