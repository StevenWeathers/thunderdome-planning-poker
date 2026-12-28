import type { TranslationFunctions } from '../../../i18n/i18n-types';
import type { Stat, StatGroup, StatSection } from '../../../types/admin-stats';
import type { AppConfig } from '../../../config';

const integrationNames: Record<string, string> = {
  jira_cloud: 'Jira Cloud',
  jira_data_center: 'Jira Data Center',
  linear: 'Linear',
  gitlab: 'GitLab',
  forgejo: 'Forgejo',
};

/** what the Statistics page shows, by the areas of the API */
export function statisticSections(LL: TranslationFunctions, config: typeof AppConfig): StatSection[] {
  const orgs = config.OrganizationsEnabled;
  const subscriptions = (key: string): Stat => ({
    key,
    label: LL.activeSubscriptions(),
    enabled: config.SubscriptionsEnabled,
  });
  // the counts of one kind of template, and of those everyone, organizations and teams have
  const templates = (title: string, name: string, labels: (() => string)[], enabled = true): StatGroup => {
    const capital = name[0].toUpperCase() + name.slice(1);
    const keys = [name, `public${capital}`, `organization${capital}`, `team${capital}`];

    return { title, enabled, stats: keys.map((key, i) => ({ key: `${key}Count`, label: labels[i]() })) };
  };

  return [
    {
      area: 'users',
      title: LL.statisticsUsersAccess(),
      enabled: true,
      groups: [
        {
          stats: [
            { key: 'registeredUserCount', label: LL.registeredUsers() },
            { key: 'unregisteredUserCount', label: LL.guestUsers() },
            { key: 'apikeyCount', label: LL.apiKeys(), enabled: config.ExternalAPIEnabled },
            subscriptions('userSubscriptionActiveCount'),
          ],
        },
        {
          title: LL.adminStatsGroupLast30Days(),
          stats: [{ key: 'registeredUserLast30DaysCount', label: LL.adminStatNewUsers() }],
        },
      ],
    },
    {
      area: 'organizations',
      title: orgs ? LL.statisticsOrganizationsTeams() : LL.teams(),
      enabled: true,
      groups: [
        {
          title: LL.organizations(),
          enabled: orgs,
          stats: [
            { key: 'organizationCount', label: LL.organizations() },
            { key: 'departmentCount', label: LL.departments() },
            subscriptions('orgSubscriptionActiveCount'),
            { key: 'orgSSOConfiguredCount', label: LL.ssoConfigured() },
            { key: 'orgSSOActiveCount', label: LL.ssoActive() },
            { key: 'orgSSORequiredCount', label: LL.ssoRequired() },
          ],
        },
        {
          title: LL.teams(),
          stats: [
            { key: 'teamCount', label: LL.teams() },
            { key: 'teamCheckinsCount', label: LL.teamCheckins() },
            { key: 'teamHealthChecksCount', label: LL.healthChecks(), enabled: config.FeatureHealthCheck },
            { key: 'shoutoutCount', label: LL.adminStatShoutouts() },
            { key: 'sketchboardCount', label: LL.sketchboards(), enabled: config.FeatureSketchboard },
            {
              key: 'sketchboardLast30DaysCount',
              label: LL.adminStatNewSketchboards(),
              enabled: config.FeatureSketchboard,
            },
            { key: 'privateFeedbackCount', label: LL.adminStatPrivateFeedback() },
            { key: 'disabledMemberCount', label: LL.adminStatDisabledMembers() },
            subscriptions('teamSubscriptionActiveCount'),
          ],
        },
        {
          title: LL.adminStatsGroupPeople(),
          enabled: orgs,
          stats: [
            { key: 'assignedOrganizationRoleCount', label: LL.adminStatAssignedRoles() },
            { key: 'reportingLineCount', label: LL.adminStatReportingLines() },
            { key: 'skillCount', label: LL.adminStatSkills() },
            { key: 'memberSkillCount', label: LL.adminStatMemberSkills() },
            { key: 'credentialRecordCount', label: LL.adminStatCertificationRecords() },
          ],
        },
        {
          title: LL.adminStatsGroupReviewsGrowth(),
          enabled: orgs,
          stats: [
            { key: 'reviewCycleCount', label: LL.adminStatReviewCycles() },
            { key: 'submittedReviewCount', label: LL.adminStatSubmittedReviews() },
            { key: 'oneOnOneMeetingCount', label: LL.adminStatOneOnOneMeetings() },
            { key: 'personalGoalCount', label: LL.adminStatPersonalGoals() },
            { key: 'competencyCount', label: LL.adminStatCompetencies() },
          ],
        },
        templates(
          LL.healthCheckTemplates(),
          'healthCheckTemplate',
          [
            LL.healthCheckTemplates,
            LL.publicHealthCheckTemplates,
            LL.organizationHealthCheckTemplates,
            LL.teamHealthCheckTemplates,
          ],
          config.FeatureHealthCheck,
        ),
      ],
    },
    {
      area: 'poker',
      title: LL.battles(),
      enabled: config.FeaturePoker,
      groups: [
        {
          stats: [
            { key: 'battleCount', label: LL.battles() },
            { key: 'planCount', label: LL.plans() },
            { key: 'activeBattleCount', label: LL.battlesActive() },
            { key: 'activeBattleUserCount', label: LL.battlesActiveUsers() },
          ],
        },
        {
          title: LL.adminStatsGroupGameTypes(),
          stats: [
            { key: 'liveBattleCount', label: LL.votingModeSync() },
            { key: 'asyncBattleCount', label: LL.votingModeAsync() },
            { key: 'affinityBattleCount', label: LL.votingModeAffinity() },
          ],
        },
        {
          title: LL.estimationScales(),
          stats: [
            { key: 'estimationScaleCount', label: LL.estimationScales() },
            { key: 'publicEstimationScaleCount', label: LL.publicEstimationScales() },
            { key: 'organizationEstimationScaleCount', label: LL.organizationEstimationScales() },
            { key: 'teamEstimationScaleCount', label: LL.teamEstimationScales() },
          ],
        },
      ],
    },
    {
      area: 'retros',
      title: LL.retros(),
      enabled: config.FeatureRetro,
      groups: [
        {
          stats: [
            { key: 'retroCount', label: LL.retros() },
            { key: 'retroItemCount', label: LL.retroItems() },
            { key: 'retroActionCount', label: LL.retroActionItems() },
            { key: 'activeRetroCount', label: LL.activeRetros() },
            { key: 'activeRetroUserCount', label: LL.activeRetroUsers() },
            { key: 'retroGroupCount', label: LL.retroGroups() },
            { key: 'retroTagCount', label: LL.retroTags() },
            { key: 'retroItemCommentCount', label: LL.retroItemComments() },
            { key: 'retroActionCommentCount', label: LL.retroActionItemComments() },
          ],
        },
        templates(LL.retroTemplates(), 'retroTemplate', [
          LL.retroTemplates,
          LL.publicRetroTemplates,
          LL.organizationRetroTemplates,
          LL.teamRetroTemplates,
        ]),
      ],
    },
    {
      area: 'sprint-reviews',
      title: LL.sprintReviews(),
      enabled: config.FeatureSprintReview,
      groups: [
        {
          stats: [
            { key: 'sprintReviewCount', label: LL.sprintReviews() },
            { key: 'sprintReviewItemCount', label: LL.adminStatSprintReviewItems() },
            { key: 'sprintReviewFeedbackCount', label: LL.adminStatSprintReviewFeedback() },
            { key: 'activeSprintReviewCount', label: LL.activeSprintReviews() },
            { key: 'activeSprintReviewUserCount', label: LL.activeSprintReviewUsers() },
          ],
        },
      ],
    },
    {
      area: 'storyboards',
      title: LL.storyboards(),
      enabled: config.FeatureStoryboard,
      groups: [
        {
          stats: [
            { key: 'storyboardCount', label: LL.storyboardsCount() },
            { key: 'storyboardGoalCount', label: LL.storyboardGoals() },
            { key: 'storyboardColumnCount', label: LL.storyboardColumns() },
            { key: 'storyboardStoryCount', label: LL.storyboardStories() },
            { key: 'storyboardPersonaCount', label: LL.storyboardPersonas() },
            { key: 'activeStoryboardCount', label: LL.activeStoryboards() },
            { key: 'activeStoryboardUserCount', label: LL.activeStoryboardUsers() },
            { key: 'storyboardStoryCommentCount', label: LL.storyboardStoryComments() },
          ],
        },
        templates(LL.colorLegendTemplates(), 'colorLegendTemplate', [
          LL.colorLegendTemplates,
          LL.publicColorLegendTemplates,
          LL.organizationColorLegendTemplates,
          LL.teamColorLegendTemplates,
        ]),
        templates(LL.personaTemplates(), 'personaTemplate', [
          LL.personaTemplates,
          LL.publicPersonaTemplates,
          LL.organizationPersonaTemplates,
          LL.teamPersonaTemplates,
        ]),
      ],
    },
    {
      area: 'projects',
      title: LL.projects(),
      enabled: config.FeatureProject,
      groups: [
        {
          stats: [
            { key: 'projectCount', label: LL.projects() },
            { key: 'workItemCount', label: LL.adminStatWorkItems() },
            { key: 'sprintCount', label: LL.adminStatSprints() },
            { key: 'releaseCount', label: LL.adminStatReleases() },
            { key: 'customFieldCount', label: LL.adminStatCustomFields() },
            { key: 'savedViewCount', label: LL.adminStatSavedViews() },
            { key: 'projectTemplateCount', label: LL.adminStatProjectTemplates() },
            { key: 'workItemTemplateCount', label: LL.adminStatWorkItemTemplates() },
            { key: 'formSubmissionCount', label: LL.adminStatFormSubmissions() },
          ],
        },
        {
          title: LL.adminStatsGroupWorkItemTypes(),
          breakdown: { key: 'workItemCountsByType' },
          stats: [
            { key: 'customItemTypeCount', label: LL.adminStatCustomTypes() },
            { key: 'customTypeWorkItemCount', label: LL.adminStatCustomTypeWorkItems() },
          ],
        },
        {
          title: LL.adminStatsGroupTests(),
          stats: [
            { key: 'testCaseCount', label: LL.adminStatTestCases() },
            { key: 'testPlanCount', label: LL.adminStatTestPlans() },
            { key: 'testRunCount', label: LL.adminStatTestRuns() },
            { key: 'testResultCount', label: LL.adminStatTestResults() },
          ],
        },
        {
          title: LL.adminStatsGroupAttachments(),
          stats: [
            { key: 'attachmentCount', label: LL.adminStatAttachments() },
            { key: 'attachmentStorageBytes', label: LL.adminStatStorageUsed(), bytes: true },
          ],
        },
        {
          title: LL.adminStatsGroupKnowledge(),
          stats: [
            { key: 'wikiSpaceCount', label: LL.adminStatWikiSpaces() },
            { key: 'wikiPageCount', label: LL.adminStatWikiPages() },
            { key: 'diagramCount', label: LL.adminStatDiagrams() },
          ],
        },
        {
          title: LL.adminStatsGroupPlanning(),
          stats: [
            { key: 'roadmapCount', label: LL.adminStatRoadmaps() },
            { key: 'serviceCount', label: LL.adminStatServices() },
            { key: 'initiativeCount', label: LL.adminStatInitiatives() },
            { key: 'objectiveCount', label: LL.adminStatObjectives() },
            { key: 'workingAgreementCount', label: LL.adminStatWorkingAgreements() },
            { key: 'availabilityEntryCount', label: LL.adminStatAvailabilityEntries() },
          ],
        },
        {
          title: LL.adminStatsGroupFeedbackIncidents(),
          stats: [
            { key: 'feedbackPostCount', label: LL.adminStatFeedbackPosts() },
            { key: 'incidentCount', label: LL.adminStatIncidents() },
          ],
        },
        {
          title: LL.adminStatsGroupLast30Days(),
          stats: [
            { key: 'projectLast30DaysCount', label: LL.adminStatNewProjects() },
            { key: 'workItemLast30DaysCount', label: LL.adminStatNewWorkItems() },
            { key: 'testCaseLast30DaysCount', label: LL.adminStatNewTestCases() },
            { key: 'wikiPageLast30DaysCount', label: LL.adminStatNewWikiPages() },
            { key: 'diagramLast30DaysCount', label: LL.adminStatNewDiagrams() },
          ],
        },
      ],
    },
    {
      area: 'integrations',
      title: LL.adminStatsGroupIntegrations(),
      enabled: true,
      groups: [
        {
          breakdown: { key: 'integrationConnectionsByProvider', names: integrationNames },
          stats: [
            { key: 'integrationConnectionCount', label: LL.adminStatIntegrationConnections() },
            {
              key: 'organizationWebhookCount',
              label: LL.adminStatOrganizationWebhooks(),
              enabled: orgs && config.FeatureProjectWebhooks,
            },
            { key: 'projectWebhookCount', label: LL.adminStatProjectWebhooks(), enabled: config.FeatureProject },
            { key: 'codeWebhookCount', label: LL.adminStatCodeWebhooks(), enabled: config.FeatureProject },
          ],
        },
      ],
    },
  ];
}
