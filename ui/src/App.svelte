<script lang="ts">
  import './app.css';
  import './tailwind.css';
  import './fonts.css';
  import './unreset.css';
  import './checklist.css';
  import Navaid from './lib/navaid';
  import { onDestroy } from 'svelte';
  import { get } from 'svelte/store';

  import { AppConfig, appRoutes } from './config';
  import apiclient from './apiclient';
  import type { ApiClient } from './types/apiclient';
  import type { SessionUser } from './types/user';
  import type { NotificationService } from './types/notifications';
  import type { Locales } from './i18n/i18n-types';
  import type { ModuleLoader, Page } from './pageLoader';
  import { dir, newVersion, user } from './stores';
  import { validateUserIsRegistered } from './validationUtils';

  import ItemModalHost from './components/workitem/ItemModalHost.svelte';
  import Notifications from './components/global/Notifications.svelte';
  import GlobalHeader from './components/global/GlobalHeader.svelte';
  import DefinitionOverrideModal from './components/workitem/DefinitionOverrideModal.svelte';
  import GlobalAlerts from './components/alert/GlobalAlerts.svelte';
  import GlobalFooter from './components/global/GlobalFooter.svelte';
  import FullpageLoader from './components/global/FullpageLoader.svelte';
  import SolidButton from './components/global/SolidButton.svelte';
  import NewVersionBanner from './components/global/NewVersionBanner.svelte';  import LL, { setLocale } from './i18n/i18n-svelte';
  import { detectLocale, isLocale } from './i18n/i18n-util';
  import { loadLocaleAsync } from './i18n/i18n-util.async';
  import { createPageLoader, reloadOnce } from './pageLoader';
  import { installLeaveGuard } from './leaveGuard';
  import { takePendingAuthorization } from './components/auth/pendingAuthorization';
  import { guidePath, guides, listedCategories } from './components/guides/guides';
  import { reloadForNewVersion, startVersionCheck } from './versionCheck';

  const {
    FeaturePoker,
    FeatureRetro,
    FeatureSprintReview,
    FeatureStoryboard,
    FeatureProject,
    FeatureHealthCheck,
    SubscriptionsEnabled,
    MagicLinkEnabled,
    OrgSSOEnabled,
    FeatureMCPOAuth,
    DefaultLocale,
    AppVersion,
  } = AppConfig;

  let notifications: NotificationService | undefined = $state();

  const detectedLocale = detectLocale() || DefaultLocale;

  // translations are blank until a locale has loaded, so nothing renders before then
  let localeReady = $state(false);
  let localeRequest = 0;

  async function applyLocale(requested: string) {
    const request = ++localeRequest;
    let locale: Locales = isLocale(requested) ? requested : 'en';

    try {
      try {
        await loadLocaleAsync(locale);
      } catch (error) {
        console.error(error);
        locale = 'en';
        await loadLocaleAsync(locale);
      }
    } catch (error) {
      console.error(error);
      // with no translations at all, reloading is the only way to recover
      if (!localeReady) reloadOnce('localeLoadReloaded');
      return;
    }

    if (request !== localeRequest) return;
    setLocale(locale);
    localeReady = true;
  }

  let activeWarrior: SessionUser | undefined = $state();
  user.subscribe((w: any) => {
    activeWarrior = w;

    applyLocale(w?.locale || detectedLocale);
  });

  $effect(() => {
    if (document.dir !== $dir) {
      document.dir = $dir;
    }
  });

  let currentPage: Page | undefined = $state.raw();
  let pagePending = $state(false);
  let pageFailed = $state(false);
  let pageRequested = false;

  // the first page keeps the title the server sent for its address, and a link within a page keeps the page's own
  let titledPath: string | undefined;

  const loadPage = createPageLoader({
    onPage: page => (currentPage = page),
    onPending: pending => (pagePending = pending),
    onError: failed => (pageFailed = failed),
    // a page that sets no title of its own shouldn't keep the last page's
    onNavigate: () => {
      const path = window.location.pathname;
      if (titledPath !== undefined && path !== titledPath) document.title = $LL.appName();
      titledPath = path;
    },
  });

  function showPage(load: ModuleLoader, params: any, name: string) {
    pageRequested = true;
    // the URL has already changed, so a reload here lands on the requested page
    if (reloadForNewVersion(get(newVersion))) return;
    loadPage(load, params, name);
  }

  function showLanding() {
    showPage(() => import('./pages/Landing.svelte'), {}, 'landing');
  }

  // unmatched URLs show the landing page on first load and otherwise keep the current page
  const router = Navaid('/', () => {
    if (!pageRequested) showLanding();
  });

  router.on(appRoutes.landing, showLanding);

  router.on(appRoutes.dashboard, () => {
    showPage(() => import('./pages/Dashboard.svelte'), {}, 'dashboard');
  });
  router.on(appRoutes.privacyPolicy, () => {
    showPage(() => import('./pages/support/PrivacyPolicy.svelte'), {}, 'privacy');
  });
  router.on(appRoutes.termsConditions, () => {
    showPage(() => import('./pages/support/TermsConditions.svelte'), {}, 'terms-conditions');
  });
  router.on(appRoutes.support, () => {
    showPage(() => import('./pages/support/Support.svelte'), {}, 'support');
  });
  router.on(appRoutes.supportTickets, () => {
    showPage(() => import('./pages/support/SupportTickets.svelte'), {}, 'my-support-tickets');
  });
  router.on(`${appRoutes.supportTickets}/:ticketId`, params => {
    showPage(() => import('./pages/support/SupportTicket.svelte'), params, 'my-support-tickets');
  });
  router.on(appRoutes.openSource, () => {
    showPage(() => import('./pages/support/OpenSource.svelte'), {}, 'open-source');
  });
  if (AppConfig.SubscriptionsEnabled) {
    router.on(appRoutes.selfHosting, () => {
      showPage(() => import('./pages/SelfHostingLanding.svelte'), {}, 'self-hosting');
    });
  }
  router.on(appRoutes.guides, () => {
    showPage(() => import('./pages/guides/GuideIndex.svelte'), {}, 'guides');
  });
  for (const { slug } of listedCategories) {
    router.on(guidePath(slug), () => {
      showPage(() => import('./pages/guides/GuideCategory.svelte'), { slug }, 'guides');
    });
  }
  for (const guide of guides) {
    router.on(guidePath(guide.slug), () => {
      showPage(guide.load, {}, 'guides');
    });
  }
  router.on(`${appRoutes.register}`, params => {
    showPage(() => import('./pages/user/Register.svelte'), params, 'register');
  });
  router.on(`${appRoutes.login}`, params => {
    showPage(() => import('./pages/user/Login.svelte'), params, 'login');
  });
  router.on(`${appRoutes.login}/subscription`, () => {
    showPage(() => import('./pages/user/Login.svelte'), { subscription: true }, 'login');
  });
  router.on(`${appRoutes.login}/team/:teamInviteId`, params => {
    showPage(() => import('./pages/user/Login.svelte'), params, 'login');
  });
  router.on(`${appRoutes.login}/organization/:orgInviteId`, params => {
    showPage(() => import('./pages/user/Login.svelte'), params, 'login');
  });
  router.on(`${appRoutes.login}/department/:deptInviteId`, params => {
    showPage(() => import('./pages/user/Login.svelte'), params, 'login');
  });
  // sends someone who had to sign in to post or vote on a feedback portal back to it
  router.on(`${appRoutes.login}/feedback/:feedbackSlug`, params => {
    showPage(() => import('./pages/user/Login.svelte'), params, 'login');
  });
  router.on(`${appRoutes.resetPwd}/:resetId`, params => {
    showPage(() => import('./pages/user/ResetPassword.svelte'), params, 'reset-password');
  });
  router.on(`${appRoutes.verifyAct}/:verifyId`, params => {
    showPage(() => import('./pages/user/VerifyAccount.svelte'), params, 'verify-account');
  });
  if (MagicLinkEnabled) {
    router.on(`${appRoutes.magicLink}/:token`, params => {
      showPage(() => import('./pages/user/MagicLink.svelte'), params, 'magic-link');
    });
  }
  if (FeatureMCPOAuth) {
    router.on(`${appRoutes.authorizeApp}/:requestId`, params => {
      showPage(() => import('./pages/user/AuthorizeApp.svelte'), params, 'authorize-app');
    });
    router.on(`${appRoutes.login}/authorize-app/:authorizeRequestId`, params => {
      showPage(() => import('./pages/user/Login.svelte'), params, 'login');
    });
  }

  if (OrgSSOEnabled) {
    router.on(`${appRoutes.orgSSOConfirm}/:token`, params => {
      showPage(() => import('./pages/user/OrgSSOConfirm.svelte'), params, 'org-sso-confirm');
    });
  }
  router.on(appRoutes.profile, params => {
    showPage(() => import('./pages/user/UserProfile.svelte'), params, 'profile');
  });
  router.on(`${appRoutes.profile}/change-email/:changeId`, params => {
    showPage(() => import('./pages/user/ChangeEmail.svelte'), params, 'change-email');
  });
  router.on(`${appRoutes.profile}/verify-email/:token`, params => {
    showPage(() => import('./pages/user/VerifyNewEmail.svelte'), params, 'verify-new-email');
  });
  router.on(`${appRoutes.myReviews}/:pairingId`, params => {
    showPage(() => import('./pages/Review.svelte'), params, 'review');
  });
  router.on(`${appRoutes.reviewPeers}/:cycleId`, params => {
    showPage(() => import('./pages/ReviewPeers.svelte'), params, 'review-peers');
  });
  router.on(appRoutes.reviewResults, () => {
    showPage(() => import('./pages/ReviewResultsList.svelte'), {}, 'review-results');
  });
  router.on(`${appRoutes.reviewResults}/:cycleId/:subjectId`, params => {
    showPage(() => import('./pages/ReviewResults.svelte'), params, 'review-results');
  });
  router.on(appRoutes.myGrowth, () => {
    showPage(() => import('./pages/MyGrowth.svelte'), {}, 'my-growth');
  });

  router.on(appRoutes.oneOnOnes, () => {
    showPage(() => import('./pages/OneOnOnes.svelte'), {}, 'one-on-ones');
  });

  router.on(`${appRoutes.oneOnOnes}/:oneOnOneId`, params => {
    showPage(() => import('./pages/OneOnOnes.svelte'), params, 'one-on-ones');
  });

  router.on(appRoutes.competencies, () => {
    showPage(() => import('./pages/Competencies.svelte'), {}, 'competencies');
  });

  router.on(appRoutes.growth, () => {
    showPage(() => import('./pages/Growth.svelte'), {}, 'growth');
  });

  router.on(appRoutes.goals, () => {
    showPage(() => import('./pages/Goals.svelte'), {}, 'goals');
  });

  router.on(appRoutes.privateFeedback, () => {
    showPage(() => import('./pages/PrivateFeedback.svelte'), {}, 'private-feedback');
  });
  router.on(`${appRoutes.organization}/:organizationId/review-cycles`, params => {
    showPage(() => import('./pages/ReviewCycles.svelte'), params, 'review-cycles');
  });
  router.on(`${appRoutes.organization}/:organizationId/department/:departmentId/review-cycles`, params => {
    showPage(() => import('./pages/ReviewCycles.svelte'), params, 'review-cycles');
  });
  router.on(`${appRoutes.organization}/:organizationId/team/:teamId/review-cycles`, params => {
    showPage(() => import('./pages/ReviewCycles.svelte'), params, 'review-cycles');
  });
  router.on(`${appRoutes.organization}/:organizationId/department/:departmentId/team/:teamId/review-cycles`, params => {
    showPage(() => import('./pages/ReviewCycles.svelte'), params, 'review-cycles');
  });
  router.on(`${appRoutes.organization}/:organizationId/review-templates`, params => {
    showPage(() => import('./pages/ReviewTemplates.svelte'), params, 'review-templates');
  });
  router.on(`${appRoutes.organization}/:organizationId/department/:departmentId/review-templates`, params => {
    showPage(() => import('./pages/ReviewTemplates.svelte'), params, 'review-templates');
  });
  router.on(`${appRoutes.team}/:teamId/review-templates`, params => {
    showPage(() => import('./pages/ReviewTemplates.svelte'), params, 'review-templates');
  });
  router.on(`${appRoutes.organization}/:organizationId/team/:teamId/review-templates`, params => {
    showPage(() => import('./pages/ReviewTemplates.svelte'), params, 'review-templates');
  });
  router.on(`${appRoutes.organization}/:organizationId/department/:departmentId/team/:teamId/review-templates`, params => {
    showPage(() => import('./pages/ReviewTemplates.svelte'), params, 'review-templates');
  });
  router.on(appRoutes.shoutouts, () => {
    showPage(() => import('./pages/Shoutouts.svelte'), {}, 'shoutouts');
  });
  router.on(`${appRoutes.team}/:teamId/shoutouts`, params => {
    showPage(() => import('./pages/team/TeamShoutouts.svelte'), params, 'team-shoutouts');
  });
  router.on(`${appRoutes.organization}/:organizationId/team/:teamId/shoutouts`, params => {
    showPage(() => import('./pages/team/TeamShoutouts.svelte'), params, 'team-shoutouts');
  });
  router.on(`${appRoutes.organization}/:organizationId/department/:departmentId/team/:teamId/shoutouts`, params => {
    showPage(() => import('./pages/team/TeamShoutouts.svelte'), params, 'team-shoutouts');
  });
  router.on(`${appRoutes.organization}/:organizationId/shoutouts`, params => {
    showPage(() => import('./pages/organization/OrganizationShoutouts.svelte'), params, 'organization-shoutouts');
  });
  router.on(`${appRoutes.organization}/:organizationId/department/:departmentId/shoutouts`, params => {
    showPage(() => import('./pages/department/DepartmentShoutouts.svelte'), params, 'department-shoutouts');
  });
  router.on(appRoutes.teams, () => {
    showPage(() => import('./pages/team/Teams.svelte'), {}, 'teams');
  });
  router.on(appRoutes.forTeams, () => {
    showPage(() => import('./pages/TeamsLanding.svelte'), {}, 'for-teams');
  });
  router.on(appRoutes.dailyStandup, () => {
    showPage(() => import('./pages/DailyStandupLanding.svelte'), {}, 'daily-standup');
  });
  if (AppConfig.OrganizationsEnabled) {
    router.on(appRoutes.forOrganizations, () => {
      showPage(() => import('./pages/OrganizationsLanding.svelte'), {}, 'for-organizations');
    });
  }
  router.on(appRoutes.subscriptionPricing, () => {
    showPage(() => import('./pages/subscription/Pricing.svelte'), {}, 'pricing');
  });
  router.on(appRoutes.subscriptionConfirmation, () => {
    showPage(() => import('./pages/subscription/Confirmation.svelte'), {}, 'subscription-confirmation');
  });
  router.on(`${appRoutes.register}/subscription`, () => {
    showPage(() => import('./pages/user/Register.svelte'), { subscription: true }, 'register');
  });
  router.on(`${appRoutes.register}/team/:teamInviteId`, params => {
    showPage(() => import('./pages/user/Register.svelte'), params, 'register');
  });
  router.on(`${appRoutes.register}/organization/:orgInviteId`, params => {
    showPage(() => import('./pages/user/Register.svelte'), params, 'register');
  });
  router.on(`${appRoutes.register}/department/:deptInviteId`, params => {
    showPage(() => import('./pages/user/Register.svelte'), params, 'register');
  });
  router.on(`${appRoutes.invite}/organization/:inviteId`, params => {
    showPage(() => import('./pages/team/Invite.svelte'), { inviteType: 'organization', ...params }, 'invite');
  });
  router.on(`${appRoutes.invite}/department/:inviteId`, params => {
    showPage(() => import('./pages/team/Invite.svelte'), { inviteType: 'department', ...params }, 'invite');
  });
  router.on(`${appRoutes.invite}/team/:inviteId`, params => {
    showPage(() => import('./pages/team/Invite.svelte'), { inviteType: 'team', ...params }, 'invite');
  });
  router.on(`${appRoutes.organization}/:organizationId`, params => {
    showPage(() => import('./pages/organization/Organization.svelte'), params, 'organization');
  });
  router.on(`${appRoutes.organization}/:organizationId/directory`, params => {
    showPage(() => import('./pages/organization/OrganizationDirectory.svelte'), params, 'organization-directory');
  });
  router.on(`${appRoutes.organization}/:organizationId/people/:userId`, params => {
    showPage(() => import('./pages/organization/OrganizationPerson.svelte'), params, 'organization-person');
  });
  router.on(`${appRoutes.organization}/:organizationId/users`, params => {
    showPage(() => import('./pages/organization/OrganizationUsers.svelte'), params, 'organization-users');
  });
  router.on(`${appRoutes.organization}/:organizationId/settings`, params => {
    showPage(() => import('./pages/organization/OrganizationSettings.svelte'), params, 'organization-settings');
  });
  router.on(`${appRoutes.organization}/:organizationId/department/:departmentId/settings`, params => {
    showPage(() => import('./pages/department/DepartmentSettings.svelte'), params, 'department-settings');
  });
  router.on(`${appRoutes.organization}/:organizationId/team/:teamId/settings`, params => {
    showPage(() => import('./pages/team/TeamSettings.svelte'), params, 'team-settings');
  });
  router.on(`${appRoutes.organization}/:organizationId/department/:departmentId/team/:teamId/settings`, params => {
    showPage(() => import('./pages/team/TeamSettings.svelte'), params, 'team-settings');
  });
  router.on(`${appRoutes.team}/:teamId/settings`, params => {
    showPage(() => import('./pages/team/TeamSettings.svelte'), params, 'team-settings');
  });
  router.on(`${appRoutes.organization}/:organizationId/teams`, params => {
    showPage(() => import('./pages/organization/OrganizationTeams.svelte'), params, 'organization-teams');
  });
  router.on(`${appRoutes.organization}/:organizationId/team/:teamId`, params => {
    showPage(() => import('./pages/team/Team.svelte'), params, 'team');
  });
  router.on(`${appRoutes.organization}/:organizationId/team/:teamId/directory`, params => {
    showPage(() => import('./pages/team/TeamDirectory.svelte'), params, 'team-directory');
  });
  router.on(`${appRoutes.organization}/:organizationId/team/:teamId/digest`, params => {
    showPage(() => import('./pages/team/TeamDigest.svelte'), params, 'team-digest');
  });
  router.on(`${appRoutes.organization}/:organizationId/department/:departmentId/users`, params => {
    showPage(() => import('./pages/department/DepartmentUsers.svelte'), params, 'department-users');
  });
  router.on(`${appRoutes.organization}/:organizationId/department/:departmentId/roles`, params => {
    showPage(() => import('./pages/department/DepartmentRoles.svelte'), params, 'department-roles');
  });
  router.on(`${appRoutes.organization}/:organizationId/department/:departmentId/directory`, params => {
    showPage(() => import('./pages/department/DepartmentDirectory.svelte'), params, 'department-directory');
  });
  router.on(`${appRoutes.organization}/:organizationId/department/:departmentId/team/:teamId/directory`, params => {
    showPage(() => import('./pages/team/TeamDirectory.svelte'), params, 'team-directory');
  });
  router.on(`${appRoutes.organization}/:organizationId/department/:departmentId/team/:teamId/digest`, params => {
    showPage(() => import('./pages/team/TeamDigest.svelte'), params, 'team-digest');
  });
  router.on(`${appRoutes.organization}/:organizationId/team/:teamId/users`, params => {
    showPage(() => import('./pages/team/TeamUsers.svelte'), params, 'team-users');
  });
  router.on(`${appRoutes.organization}/:organizationId/team/:teamId/agreement`, params => {
    showPage(() => import('./pages/team/TeamAgreement.svelte'), params, 'team-agreement');
  });
  router.on(`${appRoutes.organization}/:organizationId/team/:teamId/checkin`, params => {
    showPage(() => import('./pages/team/TeamCheckin.svelte'), params, 'team-checkin');
  });
  router.on(`${appRoutes.organization}/:organizationId/departments`, params => {
    showPage(() => import('./pages/organization/OrganizationDepartments.svelte'), params, 'organization-departments');
  });
  router.on(`${appRoutes.organization}/:organizationId/department/:departmentId`, params => {
    showPage(() => import('./pages/department/Department.svelte'), params, 'department');
  });
  router.on(`${appRoutes.organization}/:organizationId/department/:departmentId/team/:teamId`, params => {
    showPage(() => import('./pages/team/Team.svelte'), params, 'team');
  });
  router.on(`${appRoutes.organization}/:organizationId/department/:departmentId/team/:teamId/users`, params => {
    showPage(() => import('./pages/team/TeamUsers.svelte'), params, 'team-users');
  });
  router.on(`${appRoutes.organization}/:organizationId/department/:departmentId/team/:teamId/agreement`, params => {
    showPage(() => import('./pages/team/TeamAgreement.svelte'), params, 'team-agreement');
  });
  router.on(`${appRoutes.organization}/:organizationId/department/:departmentId/team/:teamId/checkin`, params => {
    showPage(() => import('./pages/team/TeamCheckin.svelte'), params, 'team-checkin');
  });
  if (FeatureProject) {
    router.on(`${appRoutes.organization}/:organizationId/department/:departmentId/team/:teamId/projects`, params => {
      showPage(() => import('./pages/team/TeamProjects.svelte'), params, 'team-projects');
    });
    router.on(`${appRoutes.organization}/:organizationId/team/:teamId/projects`, params => {
      showPage(() => import('./pages/team/TeamProjects.svelte'), params, 'team-projects');
    });
    router.on(`${appRoutes.organization}/:organizationId/department/:departmentId/team/:teamId/workload`, params => {
      showPage(() => import('./pages/team/TeamWorkload.svelte'), params, 'team-workload');
    });
    router.on(`${appRoutes.organization}/:organizationId/team/:teamId/workload`, params => {
      showPage(() => import('./pages/team/TeamWorkload.svelte'), params, 'team-workload');
    });
    router.on(`${appRoutes.organization}/:organizationId/department/:departmentId/team/:teamId/availability`, params => {
      showPage(() => import('./pages/team/TeamAvailability.svelte'), params, 'team-availability');
    });
    router.on(`${appRoutes.organization}/:organizationId/team/:teamId/availability`, params => {
      showPage(() => import('./pages/team/TeamAvailability.svelte'), params, 'team-availability');
    });
  }
  router.on(`${appRoutes.team}/:teamId`, params => {
    showPage(() => import('./pages/team/Team.svelte'), params, 'team');
  });
  router.on(`${appRoutes.team}/:teamId/directory`, params => {
    showPage(() => import('./pages/team/TeamDirectory.svelte'), params, 'team-directory');
  });
  router.on(`${appRoutes.team}/:teamId/digest`, params => {
    showPage(() => import('./pages/team/TeamDigest.svelte'), params, 'team-digest');
  });
  router.on(`${appRoutes.team}/:teamId/users`, params => {
    showPage(() => import('./pages/team/TeamUsers.svelte'), params, 'team-users');
  });
  if (FeatureProject) {
    router.on(`${appRoutes.team}/:teamId/projects`, params => {
      showPage(() => import('./pages/team/TeamProjects.svelte'), params, 'team-projects');
    });
    router.on(`${appRoutes.team}/:teamId/workload`, params => {
      showPage(() => import('./pages/team/TeamWorkload.svelte'), params, 'team-workload');
    });
    router.on(`${appRoutes.team}/:teamId/availability`, params => {
      showPage(() => import('./pages/team/TeamAvailability.svelte'), params, 'team-availability');
    });
  }
  // full lists of a team's games, retros and storyboards
  if (FeaturePoker) {
    router.on(`${appRoutes.team}/:teamId/games`, params => {
      showPage(() => import('./pages/team/TeamGames.svelte'), { ...params, kind: 'battles' }, 'team-games');
    });
    router.on(`${appRoutes.organization}/:organizationId/team/:teamId/games`, params => {
      showPage(() => import('./pages/team/TeamGames.svelte'), { ...params, kind: 'battles' }, 'team-games');
    });
    router.on(`${appRoutes.organization}/:organizationId/department/:departmentId/team/:teamId/games`, params => {
      showPage(() => import('./pages/team/TeamGames.svelte'), { ...params, kind: 'battles' }, 'team-games');
    });
  }
  router.on(appRoutes.myWork, () => {
    showPage(() => import('./pages/MyWork.svelte'), {}, 'my-work');
  });

  if (FeatureRetro) {
    router.on(`${appRoutes.team}/:teamId/retros`, params => {
      showPage(() => import('./pages/team/TeamGames.svelte'), { ...params, kind: 'retros' }, 'team-retros');
    });
    router.on(`${appRoutes.organization}/:organizationId/team/:teamId/retros`, params => {
      showPage(() => import('./pages/team/TeamGames.svelte'), { ...params, kind: 'retros' }, 'team-retros');
    });
    router.on(`${appRoutes.organization}/:organizationId/department/:departmentId/team/:teamId/retros`, params => {
      showPage(() => import('./pages/team/TeamGames.svelte'), { ...params, kind: 'retros' }, 'team-retros');
    });
  }
  if (FeatureStoryboard) {
    router.on(`${appRoutes.team}/:teamId/storyboards`, params => {
      showPage(() => import('./pages/team/TeamGames.svelte'), { ...params, kind: 'storyboards' }, 'team-storyboards');
    });
    router.on(`${appRoutes.organization}/:organizationId/team/:teamId/storyboards`, params => {
      showPage(() => import('./pages/team/TeamGames.svelte'), { ...params, kind: 'storyboards' }, 'team-storyboards');
    });
    router.on(`${appRoutes.organization}/:organizationId/department/:departmentId/team/:teamId/storyboards`, params => {
      showPage(() => import('./pages/team/TeamGames.svelte'), { ...params, kind: 'storyboards' }, 'team-storyboards');
    });
  }
  // onboarding checklists of a team (on each of its paths), a department and an organization
  for (const owner of [
    `${appRoutes.team}/:teamId`,
    `${appRoutes.organization}/:organizationId/team/:teamId`,
    `${appRoutes.organization}/:organizationId/department/:departmentId/team/:teamId`,
    `${appRoutes.organization}/:organizationId/department/:departmentId`,
    `${appRoutes.organization}/:organizationId`,
  ]) {
    router.on(`${owner}/onboarding`, params => {
      showPage(() => import('./pages/onboarding/Onboarding.svelte'), params, 'onboarding');
    });
  }
  router.on(`${appRoutes.team}/:teamId/agreement`, params => {
    showPage(() => import('./pages/team/TeamAgreement.svelte'), params, 'team-agreement');
  });
  router.on(`${appRoutes.team}/:teamId/checkin`, params => {
    showPage(() => import('./pages/team/TeamCheckin.svelte'), params, 'team-checkin');
  });
  router.on(appRoutes.admin, () => {
    showPage(() => import('./pages/admin/Admin.svelte'), {}, 'admin');
  });
  router.on(appRoutes.adminStatistics, () => {
    showPage(() => import('./pages/admin/Statistics.svelte'), {}, 'statistics');
  });
  router.on(appRoutes.adminTrends, () => {
    showPage(() => import('./pages/admin/Trends.svelte'), {}, 'admin-trends');
  });
  router.on(appRoutes.adminDelivery, () => {
    showPage(() => import('./pages/admin/Delivery.svelte'), {}, 'delivery');
  });
  router.on(appRoutes.adminSystem, () => {
    showPage(() => import('./pages/admin/System.svelte'), {}, 'system');
  });
  router.on(appRoutes.adminMaintenance, () => {
    showPage(() => import('./pages/admin/Maintenance.svelte'), {}, 'maintenance');
  });
  router.on(appRoutes.adminStorage, () => {
    showPage(() => import('./pages/admin/Storage.svelte'), {}, 'admin-storage');
  });
  router.on(appRoutes.adminSupportTickets, () => {
    showPage(() => import('./pages/admin/support/ListTickets.svelte'), {}, 'support-tickets');
  });
  router.on(appRoutes.adminPublicLinks, () => {
    showPage(() => import('./pages/admin/PublicLinks.svelte'), {}, 'admin-public-links');
  });
  router.on(`${appRoutes.adminSupportTickets}/:ticketId`, params => {
    showPage(() => import('./pages/admin/support/TicketDetails.svelte'), params, 'support-tickets');
  });
  router.on(`${appRoutes.adminUsers}/:userId`, params => {
    showPage(() => import('./pages/admin/user/User.svelte'), params, 'admin-user');
  });
  router.on(`${appRoutes.adminUsers}`, () => {
    showPage(() => import('./pages/admin/user/Users.svelte'), {}, 'admin-users');
  });
  router.on(`${appRoutes.adminOrganizationSSO}`, () => {
    showPage(() => import('./pages/admin/team/OrganizationSSO.svelte'), {}, 'admin-organization-sso');
  });
  router.on(`${appRoutes.adminOrganizations}`, () => {
    showPage(() => import('./pages/admin/team/Organizations.svelte'), {}, 'admin-organizations');
  });
  router.on(`${appRoutes.adminOrganizations}/:organizationId`, params => {
    showPage(() => import('./pages/admin/team/Organization.svelte'), params, 'admin-organization');
  });
  router.on(`${appRoutes.adminOrganizations}/:organizationId/team/:teamId`, params => {
    showPage(() => import('./pages/admin/team/Team.svelte'), params, 'admin-team');
  });
  router.on(`${appRoutes.adminOrganizations}/:organizationId/department/:departmentId`, params => {
    showPage(() => import('./pages/admin/team/Department.svelte'), params, 'admin-department');
  });
  router.on(`${appRoutes.adminOrganizations}/:organizationId/department/:departmentId/team/:teamId`, params => {
    showPage(() => import('./pages/admin/team/Team.svelte'), params, 'admin-team');
  });
  router.on(`${appRoutes.adminTeams}`, () => {
    showPage(() => import('./pages/admin/team/Teams.svelte'), {}, 'admin-teams');
  });
  router.on(`${appRoutes.adminTeams}/:teamId`, params => {
    showPage(() => import('./pages/admin/team/Team.svelte'), params, 'admin-team');
  });
  router.on(`${appRoutes.adminApiKeys}`, () => {
    showPage(() => import('./pages/admin/user/ApiKeys.svelte'), {}, 'admin-apikeys');
  });
  router.on(`${appRoutes.adminAlerts}`, () => {
    showPage(() => import('./pages/admin/Alerts.svelte'), {}, 'admin-alerts');
  });

  if (FeaturePoker) {
    router.on(appRoutes.battles, () => {
      router.route(appRoutes.games);
    });
    router.on(`${appRoutes.battle}/:battleId`, params => {
      router.route(`${appRoutes.game}/${params!.battleId}`);
    });
    router.on(appRoutes.games, () => {
      showPage(
        $user.id
          ? () => import('./pages/poker/PokerGames.svelte')
          : () => import('./pages/poker/PokerLanding.svelte'),
        {},
        'battles',
      );
    });
    router.on(`${appRoutes.game}/:battleId`, params => {
      showPage(() => import('./pages/poker/PokerGame.svelte'), params, 'battle');
    });
    router.on(`${appRoutes.adminPokerGames}`, () => {
      showPage(() => import('./pages/admin/poker/PokerGames.svelte'), {}, 'admin-games');
    });
    router.on(`${appRoutes.adminPokerGames}/:battleId`, params => {
      showPage(() => import('./pages/admin/poker/PokerGame.svelte'), params, 'admin-poker');
    });
    router.on(`${appRoutes.register}/battle/:battleId`, params => {
      router.route(`${appRoutes.register}/game/${params!.battleId}`);
    });
    router.on(`${appRoutes.login}/battle/:battleId`, params => {
      router.route(`${appRoutes.login}/game/${params!.battleId}`);
    });
    router.on(`${appRoutes.register}/game/:battleId`, params => {
      showPage(() => import('./pages/user/Register.svelte'), params, 'register');
    });
    router.on(`${appRoutes.login}/game/:battleId`, params => {
      showPage(() => import('./pages/user/Login.svelte'), params, 'login');
    });
    router.on(`${appRoutes.adminEstimationScales}`, () => {
      showPage(() => import('./pages/admin/poker/EstimationScales.svelte'), {}, 'admin-estimation-scales');
    });
  }

  if (FeatureSprintReview) {
    router.on(appRoutes.sprintReviews, () => {
      showPage(
        $user.id
          ? () => import('./pages/sprintreview/SprintReviews.svelte')
          : () => import('./pages/sprintreview/SprintReviewLanding.svelte'),
        {},
        'sprint-reviews',
      );
    });
    router.on(`${appRoutes.sprintReview}/:reviewId`, params => {
      showPage(() => import('./pages/sprintreview/SprintReview.svelte'), params, 'sprint-review');
    });
    router.on(`${appRoutes.register}/sprint-review/:reviewId`, params => {
      showPage(() => import('./pages/user/Register.svelte'), params, 'register');
    });
    router.on(`${appRoutes.login}/sprint-review/:reviewId`, params => {
      showPage(() => import('./pages/user/Login.svelte'), params, 'login');
    });
    for (const teamPath of [
      `${appRoutes.team}/:teamId`,
      `${appRoutes.organization}/:organizationId/team/:teamId`,
      `${appRoutes.organization}/:organizationId/department/:departmentId/team/:teamId`,
    ]) {
      router.on(`${teamPath}/sprint-reviews`, params => {
        showPage(() => import('./pages/team/TeamSprintReviews.svelte'), params, 'team-sprint-reviews');
      });
    }
    if (FeatureProject) {
      router.on(`${appRoutes.projects}/:projectId/sprint-reviews`, params => {
        showPage(() => import('./pages/project/ProjectSprintReviews.svelte'), params, 'project-sprint-reviews');
      });
    }
  }

  if (FeatureRetro) {
    router.on(appRoutes.retros, () => {
      showPage(
        $user.id
          ? () => import('./pages/retro/Retros.svelte')
          : () => import('./pages/retro/RetroLanding.svelte'),
        {},
        'retros',
      );
    });
    router.on(`${appRoutes.retro}/:retroId`, params => {
      showPage(() => import('./pages/retro/Retro.svelte'), params, 'retro');
    });
    router.on(`${appRoutes.adminRetros}`, () => {
      showPage(() => import('./pages/admin/retro/Retros.svelte'), {}, 'admin-retros');
    });
    router.on(`${appRoutes.adminRetros}/:retroId`, params => {
      showPage(() => import('./pages/admin/retro/Retro.svelte'), params, 'admin-retro');
    });
    router.on(`${appRoutes.adminPersonaTemplates}`, () => {
      showPage(() => import('./pages/admin/storyboard/PersonaTemplates.svelte'), {}, 'admin-persona-templates');
    });
    router.on(`${appRoutes.adminStoryboardTemplates}`, () => {
      showPage(() => import('./pages/admin/storyboard/StoryboardTemplates.svelte'), {}, 'admin-storyboard-templates');
    });
    router.on(`${appRoutes.adminRetroTags}`, () => {
      showPage(() => import('./pages/admin/retro/RetroTags.svelte'), {}, 'admin-retro-tags');
    });
    router.on(`${appRoutes.adminRetroTemplates}`, () => {
      showPage(() => import('./pages/admin/retro/RetroTemplates.svelte'), {}, 'admin-retro-templates');
    });
    router.on(`${appRoutes.register}/retro/:retroId`, params => {
      showPage(() => import('./pages/user/Register.svelte'), params, 'register');
    });
    router.on(`${appRoutes.login}/retro/:retroId`, params => {
      showPage(() => import('./pages/user/Login.svelte'), params, 'login');
    });
  }

  if (FeatureStoryboard) {
    router.on(appRoutes.storyboards, () => {
      showPage(
        $user.id
          ? () => import('./pages/storyboard/Storyboards.svelte')
          : () => import('./pages/storyboard/StoryboardLanding.svelte'),
        {},
        'storyboards',
      );
    });
    router.on(`${appRoutes.storyboard}/:storyboardId`, params => {
      showPage(() => import('./pages/storyboard/Storyboard.svelte'), params, 'storyboard');
    });
    router.on(`${appRoutes.adminStoryboards}`, () => {
      showPage(() => import('./pages/admin/storyboard/Storyboards.svelte'), {}, 'admin-storyboards');
    });
    router.on(`${appRoutes.adminStoryboards}/:storyboardId`, params => {
      showPage(() => import('./pages/admin/storyboard/Storyboard.svelte'), params, 'admin-storyboard');
    });
    router.on(`${appRoutes.register}/storyboard/:storyboardId`, params => {
      showPage(() => import('./pages/user/Register.svelte'), params, 'register');
    });
    router.on(`${appRoutes.login}/storyboard/:storyboardId`, params => {
      showPage(() => import('./pages/user/Login.svelte'), params, 'login');
    });
  }

  if (FeatureProject) {
    router.on(`${appRoutes.adminProjects}`, () => {
      showPage(() => import('./pages/admin/project/Projects.svelte'), {}, 'admin-projects');
    });
    router.on(`${appRoutes.organization}/:organizationId/projects`, params => {
      showPage(() => import('./pages/organization/OrganizationProjects.svelte'), params, 'organization-projects');
    });
    router.on(`${appRoutes.organization}/:organizationId/workload`, params => {
      showPage(() => import('./pages/organization/OrganizationWorkload.svelte'), params, 'organization-workload');
    });
    router.on(`${appRoutes.organization}/:organizationId/reporting`, params => {
      showPage(() => import('./pages/organization/OrganizationReporting.svelte'), params, 'organization-reporting');
    });
    router.on(`${appRoutes.organization}/:organizationId/skills`, params => {
      showPage(() => import('./pages/organization/OrganizationSkills.svelte'), params, 'organization-skills');
    });
    router.on(`${appRoutes.organization}/:organizationId/skills/:skillId`, params => {
      showPage(() => import('./pages/organization/OrganizationSkill.svelte'), params, 'organization-skill');
    });

    router.on(`${appRoutes.organization}/:organizationId/roles`, params => {
      showPage(() => import('./pages/organization/OrganizationRoles.svelte'), params, 'organization-roles');
    });
    router.on(`${appRoutes.organization}/:organizationId/holidays`, params => {
      showPage(() => import('./pages/organization/OrganizationHolidays.svelte'), params, 'organization-holidays');
    });
    router.on(`${appRoutes.projects}`, () => {
      showPage(
        $user.id && validateUserIsRegistered($user)
          ? () => import('./pages/project/Projects.svelte')
          : () => import('./pages/project/ProjectsLanding.svelte'),
        {},
        'projects',
      );
    });
    router.on(`${appRoutes.projects}/:projectId`, params => {
      showPage(() => import('./pages/project/Project.svelte'), params, 'project');
    });
    const sessionPages = [
      ['poker', FeaturePoker],
      ['retros', FeatureRetro],
      ['storyboards', FeatureStoryboard],
    ] as const;
    for (const [kind, enabled] of sessionPages) {
      if (enabled) {
        router.on(`${appRoutes.projects}/:projectId/${kind}`, params => {
          showPage(() => import('./pages/project/ProjectSessions.svelte'), { ...params, kind }, `project-${kind}`);
        });
      }
    }
    router.on(`${appRoutes.projects}/:projectId/board`, params => {
      showPage(() => import('./pages/project/ProjectBoard.svelte'), params, 'project-board');
    });
    router.on(`${appRoutes.projects}/:projectId/items`, params => {
      showPage(() => import('./pages/project/ProjectItems.svelte'), params, 'project-items');
    });
    router.on(`${appRoutes.projects}/:projectId/items/:itemId`, params => {
      showPage(() => import('./pages/project/ProjectItem.svelte'), params, 'project-item');
    });
    router.on(`${appRoutes.projects}/:projectId/backlog`, params => {
      showPage(() => import('./pages/project/ProjectBacklog.svelte'), params, 'project-backlog');
    });
    router.on(`${appRoutes.projects}/:projectId/sprints`, params => {
      showPage(() => import('./pages/project/ProjectBacklog.svelte'), params, 'project-sprints');
    });
    router.on(`${appRoutes.projects}/:projectId/sprints/:sprintId`, params => {
      showPage(() => import('./pages/project/ProjectSprint.svelte'), params, 'project-sprint');
    });
    router.on(`${appRoutes.projects}/:projectId/reports`, params => {
      showPage(() => import('./pages/project/ProjectReports.svelte'), params, 'project-reports');
    });
    router.on(`${appRoutes.projects}/:projectId/traceability`, params => {
      showPage(() => import('./pages/project/ProjectTraceability.svelte'), params, 'project-traceability');
    });
    router.on(`${appRoutes.projects}/:projectId/tests`, params => {
      showPage(() => import('./pages/project/ProjectTests.svelte'), params, 'project-tests');
    });
    router.on(`${appRoutes.projects}/:projectId/tests/plans`, params => {
      showPage(() => import('./pages/project/ProjectTestPlans.svelte'), params, 'project-test-plans');
    });
    router.on(`${appRoutes.projects}/:projectId/tests/plans/:planId`, params => {
      showPage(() => import('./pages/project/ProjectTestPlan.svelte'), params, 'project-test-plan');
    });
    router.on(`${appRoutes.projects}/:projectId/tests/runs/:runId`, params => {
      showPage(() => import('./pages/project/ProjectTestRun.svelte'), params, 'project-test-run');
    });
    router.on(`${appRoutes.projects}/:projectId/tests/runs/:runId/cases/:caseId`, params => {
      showPage(() => import('./pages/project/ProjectTestRunCase.svelte'), params, 'project-test-run-case');
    });
    router.on(`${appRoutes.projects}/:projectId/tests/:caseId`, params => {
      showPage(() => import('./pages/project/ProjectTestCase.svelte'), params, 'project-test-case');
    });
    router.on(`${appRoutes.projects}/:projectId/incidents`, params => {
      showPage(() => import('./pages/project/ProjectIncidents.svelte'), params, 'project-incidents');
    });

    router.on(`${appRoutes.projects}/:projectId/pitches`, params => {
      showPage(() => import('./pages/project/ProjectPitches.svelte'), params, 'project-pitches');
    });

    router.on(`${appRoutes.projects}/:projectId/pitches/betting`, params => {
      showPage(() => import('./pages/project/ProjectBetting.svelte'), params, 'project-betting');
    });
    router.on(`${appRoutes.projects}/:projectId/timesheet`, params => {
      showPage(() => import('./pages/project/ProjectTimesheet.svelte'), params, 'project-timesheet');
    });
    router.on(`${appRoutes.projects}/:projectId/time`, params => {
      showPage(() => import('./pages/project/ProjectTime.svelte'), params, 'project-time');
    });
    router.on(`${appRoutes.projects}/:projectId/timeline`, params => {
      showPage(() => import('./pages/project/ProjectTimeline.svelte'), params, 'project-timeline');
    });
    router.on(`${appRoutes.projects}/:projectId/dependencies`, params => {
      showPage(() => import('./pages/project/ProjectDependencies.svelte'), params, 'project-dependencies');
    });
    if (AppConfig.FeatureWiki) {
      router.on(`${appRoutes.projects}/:projectId/wiki`, params => {
        showPage(() => import('./pages/project/ProjectWiki.svelte'), params, 'project-wiki');
      });
      router.on(`${appRoutes.projects}/:projectId/wiki/:pageId`, params => {
        showPage(() => import('./pages/project/ProjectWiki.svelte'), params, 'project-wiki');
      });
    }
    router.on(`${appRoutes.projects}/:projectId/peer-reviews`, params => {
      showPage(() => import('./pages/project/ProjectPeerReviews.svelte'), params, 'project-peer-reviews');
    });
    router.on(`${appRoutes.projects}/:projectId/releases`, params => {
      showPage(() => import('./pages/project/ProjectReleases.svelte'), params, 'project-releases');
    });
    router.on(`${appRoutes.projects}/:projectId/releases/:releaseId`, params => {
      showPage(() => import('./pages/project/ProjectRelease.svelte'), params, 'project-release');
    });
    // a wiki page shared by link, which anyone with the link can read
    router.on(`${appRoutes.sharedWikiPage}/:token`, params => {
      showPage(() => import('./pages/wiki/SharedWikiPage.svelte'), params, 'shared-wiki');
    });
    // a page below the one that link shares
    router.on(`${appRoutes.sharedWikiPage}/:token/:pageId`, params => {
      showPage(() => import('./pages/wiki/SharedWikiPage.svelte'), params, 'shared-wiki');
    });
    // a storyboard shared by its view only link, which anyone with the link can read
    if (FeatureStoryboard) {
      router.on(`${appRoutes.sharedStoryboard}/:token`, params => {
        showPage(() => import('./pages/storyboard/SharedStoryboard.svelte'), params, 'shared-storyboard');
      });
    }

    // a diagram shared by its view only link, which anyone with the link can read
    if (AppConfig.FeatureDiagramPublicLinks) {
      router.on(`${appRoutes.sharedDiagram}/:token`, params => {
        showPage(() => import('./pages/project/SharedDiagram.svelte'), params, 'shared-diagram');
      });
    }

    if (AppConfig.FeatureSketchboardPublicLinks) {
      router.on(`${appRoutes.sharedSketchboard}/:token`, params => {
        showPage(() => import('./pages/sketchboard/SharedSketchboard.svelte'), params, 'shared-sketchboard');
      });
    }
    // a link to a diagram by its ID alone, which goes to wherever the diagram now is
    if (AppConfig.FeatureDiagram) {
      router.on(`${appRoutes.diagram}/:diagramId`, params => {
        showPage(() => import('./pages/diagram/DiagramRedirect.svelte'), params, 'diagram-redirect');
      });
    }

    // a link to a board by its ID alone, which goes to wherever the board now is
    if (AppConfig.FeatureSketchboard) {
      router.on(`${appRoutes.sketchboard}/:sketchboardId`, params => {
        showPage(() => import('./pages/sketchboard/SketchboardRedirect.svelte'), params, 'sketchboard-redirect');
      });
    }

    // a roadmap shared by link, which anyone with the link can read
    router.on(`${appRoutes.sharedRoadmap}/:token`, params => {
      showPage(() => import('./pages/roadmap/SharedRoadmap.svelte'), params, 'shared-roadmap');
    });
    // the public feedback portal of a project, and the link in its emails that stops them
    if (AppConfig.FeatureFeedbackPortal) {
      router.on(`${appRoutes.feedbackUnsubscribe}/:token`, params => {
        showPage(() => import('./pages/feedback/FeedbackUnsubscribe.svelte'), params, 'feedback-unsubscribe');
      });
      router.on(`${appRoutes.feedbackPortal}/:slug/whats-new`, params => {
        showPage(() => import('./pages/feedback/FeedbackWhatsNew.svelte'), params, 'feedback-whats-new');
      });
      router.on(`${appRoutes.feedbackPortal}/:slug/whats-new/:releaseId`, params => {
        showPage(() => import('./pages/feedback/FeedbackWhatsNew.svelte'), params, 'feedback-release-notes');
      });
      router.on(`${appRoutes.feedbackPortal}/:slug`, params => {
        showPage(() => import('./pages/feedback/FeedbackPortal.svelte'), params, 'feedback-portal');
      });
      router.on(`${appRoutes.projects}/:projectId/feedback`, params => {
        showPage(() => import('./pages/project/ProjectFeedback.svelte'), params, 'project-feedback');
      });
    }
    // roadmaps of a project, a team (on each of its paths), a department and an organization, the list and one roadmap
    for (const owner of [
      `${appRoutes.projects}/:projectId`,
      `${appRoutes.team}/:teamId`,
      `${appRoutes.organization}/:organizationId/team/:teamId`,
      `${appRoutes.organization}/:organizationId/department/:departmentId/team/:teamId`,
      `${appRoutes.organization}/:organizationId/department/:departmentId`,
      `${appRoutes.organization}/:organizationId`,
    ]) {
      router.on(`${owner}/roadmaps`, params => {
        showPage(() => import('./pages/roadmap/Roadmaps.svelte'), params, 'roadmaps');
      });
      router.on(`${owner}/roadmaps/:roadmapId`, params => {
        showPage(() => import('./pages/roadmap/Roadmaps.svelte'), params, 'roadmap');
      });
    }
    // diagrams of a project, a team (on each of its paths), a department and an organization, the list and one diagram
    if (AppConfig.FeatureDiagram) {
      for (const owner of [
        ...(FeatureProject ? [`${appRoutes.projects}/:projectId`] : []),
        `${appRoutes.team}/:teamId`,
        `${appRoutes.organization}/:organizationId/team/:teamId`,
        `${appRoutes.organization}/:organizationId/department/:departmentId/team/:teamId`,
        `${appRoutes.organization}/:organizationId/department/:departmentId`,
        `${appRoutes.organization}/:organizationId`,
      ]) {
        router.on(`${owner}/diagrams`, params => {
          showPage(() => import('./pages/diagram/Diagrams.svelte'), params, 'diagrams');
        });
        router.on(`${owner}/diagrams/:diagramId`, params => {
          showPage(() => import('./pages/diagram/Diagrams.svelte'), params, 'diagram');
        });
      }
    }
    // sketchboards of a project, a team (on each of its paths), a department and an organization, the list and one board
    if (AppConfig.FeatureSketchboard) {
      for (const owner of [
        ...(FeatureProject ? [`${appRoutes.projects}/:projectId`] : []),
        `${appRoutes.team}/:teamId`,
        `${appRoutes.organization}/:organizationId/team/:teamId`,
        `${appRoutes.organization}/:organizationId/department/:departmentId/team/:teamId`,
        `${appRoutes.organization}/:organizationId/department/:departmentId`,
        `${appRoutes.organization}/:organizationId`,
      ]) {
        router.on(`${owner}/sketchboards`, params => {
          showPage(() => import('./pages/sketchboard/Sketchboards.svelte'), params, 'sketchboards');
        });
        router.on(`${owner}/sketchboards/:sketchboardId`, params => {
          showPage(() => import('./pages/sketchboard/Sketchboards.svelte'), params, 'sketchboard');
        });
      }
    }
    // the risk registers of a project, a team (on each of its paths), a department and an organization
    if (AppConfig.FeatureRisks) {
      for (const owner of [
        ...(FeatureProject ? [`${appRoutes.projects}/:projectId`] : []),
        `${appRoutes.team}/:teamId`,
        `${appRoutes.organization}/:organizationId/team/:teamId`,
        `${appRoutes.organization}/:organizationId/department/:departmentId/team/:teamId`,
        `${appRoutes.organization}/:organizationId/department/:departmentId`,
        `${appRoutes.organization}/:organizationId`,
      ]) {
        router.on(`${owner}/risks`, params => {
          showPage(() => import('./pages/risk/Risks.svelte'), params, 'risks');
        });
        router.on(`${owner}/risks/:riskId`, params => {
          showPage(() => import('./pages/risk/Risks.svelte'), params, 'risk');
        });
      }
    }
    // the service catalog of a team (on each of its paths), a department and an organization, and the services of a project
    for (const owner of [
      `${appRoutes.team}/:teamId`,
      `${appRoutes.organization}/:organizationId/team/:teamId`,
      `${appRoutes.organization}/:organizationId/department/:departmentId/team/:teamId`,
      `${appRoutes.organization}/:organizationId/department/:departmentId`,
      `${appRoutes.organization}/:organizationId`,
    ]) {
      router.on(`${owner}/services`, params => {
        showPage(() => import('./pages/catalog/Services.svelte'), params, 'services');
      });
      router.on(`${owner}/services/:serviceId`, params => {
        showPage(() => import('./pages/catalog/Services.svelte'), params, 'service');
      });
    }
    // the objectives of a team (on each of its paths), a department and an organization
    for (const owner of [
      `${appRoutes.team}/:teamId`,
      `${appRoutes.organization}/:organizationId/team/:teamId`,
      `${appRoutes.organization}/:organizationId/department/:departmentId/team/:teamId`,
      `${appRoutes.organization}/:organizationId/department/:departmentId`,
      `${appRoutes.organization}/:organizationId`,
    ]) {
      router.on(`${owner}/objectives`, params => {
        showPage(() => import('./pages/objective/Objectives.svelte'), params, 'objectives');
      });
      router.on(`${owner}/objectives/:objectiveId`, params => {
        showPage(() => import('./pages/objective/Objectives.svelte'), params, 'objective');
      });
    }
    // the initiatives of a team (on each of its paths), a department and an organization
    for (const owner of [
      `${appRoutes.team}/:teamId`,
      `${appRoutes.organization}/:organizationId/team/:teamId`,
      `${appRoutes.organization}/:organizationId/department/:departmentId/team/:teamId`,
      `${appRoutes.organization}/:organizationId/department/:departmentId`,
      `${appRoutes.organization}/:organizationId`,
    ]) {
      router.on(`${owner}/initiatives`, params => {
        showPage(() => import('./pages/initiative/Initiatives.svelte'), params, 'initiatives');
      });
      router.on(`${owner}/initiatives/:initiativeId`, params => {
        showPage(() => import('./pages/initiative/Initiatives.svelte'), params, 'initiative');
      });
    }
    router.on(`${appRoutes.projects}/:projectId/services`, params => {
      showPage(() => import('./pages/catalog/Services.svelte'), params, 'project-services');
    });
    router.on(`${appRoutes.projects}/:projectId/settings`, params => {
      showPage(() => import('./pages/project/ProjectSettings.svelte'), params, 'project-settings');
    });
    router.on(`${appRoutes.projects}/:projectId/forms/:templateId`, params => {
      showPage(() => import('./pages/project/ProjectIntakeForm.svelte'), params, 'project-intake-form');
    });
    router.on(`${appRoutes.projects}/:projectId/import`, params => {
      showPage(() => import('./pages/project/ProjectImport.svelte'), params, 'project-import');
    });
    router.on(`${appRoutes.projects}/:projectId/users`, params => {
      showPage(() => import('./pages/project/ProjectUsers.svelte'), params, 'project-users');
    });
    router.on(`${appRoutes.organization}/:organizationId/department/:departmentId/projects`, params => {
      showPage(() => import('./pages/department/DepartmentProjects.svelte'), params, 'department-projects');
    });
    router.on(`${appRoutes.organization}/:organizationId/department/:departmentId/workload`, params => {
      showPage(() => import('./pages/department/DepartmentWorkload.svelte'), params, 'department-workload');
    });
    router.on(`${appRoutes.organization}/:organizationId/department/:departmentId/holidays`, params => {
      showPage(() => import('./pages/department/DepartmentHolidays.svelte'), params, 'department-holidays');
    });
    router.on(`${appRoutes.login}/project/:projectInviteId`, params => {
      showPage(() => import('./pages/user/Login.svelte'), params, 'login');
    });
    router.on(`${appRoutes.register}/project/:projectInviteId`, params => {
      showPage(() => import('./pages/user/Register.svelte'), params, 'register');
    });
    router.on(`${appRoutes.invite}/project/:inviteId`, params => {
      showPage(() => import('./pages/team/Invite.svelte'), { inviteType: 'project', ...params }, 'invite');
    });
  }

  // the wikis of a team (on each of its paths), a department and an organization, which don't need projects
  if (AppConfig.FeatureWiki) {
    for (const owner of [
      `${appRoutes.team}/:teamId`,
      `${appRoutes.organization}/:organizationId/team/:teamId`,
      `${appRoutes.organization}/:organizationId/department/:departmentId/team/:teamId`,
      `${appRoutes.organization}/:organizationId/department/:departmentId`,
      `${appRoutes.organization}/:organizationId`,
    ]) {
      router.on(`${owner}/wiki`, params => {
        showPage(() => import('./pages/wiki/OwnerWiki.svelte'), params, 'owner-wiki');
      });
      router.on(`${owner}/wiki/:pageId`, params => {
        showPage(() => import('./pages/wiki/OwnerWiki.svelte'), params, 'owner-wiki');
      });
    }
  }

  if (FeatureHealthCheck) {
    const teamRoutes = [
      `${appRoutes.team}/:teamId`,
      `${appRoutes.organization}/:organizationId/team/:teamId`,
      `${appRoutes.organization}/:organizationId/department/:departmentId/team/:teamId`,
    ];
    teamRoutes.forEach(teamRoute => {
      router.on(`${teamRoute}/health-checks`, params => {
        showPage(() => import('./pages/team/TeamHealthChecks.svelte'), params, 'team-health-checks');
      });
      router.on(`${teamRoute}/health-checks/:healthCheckId`, params => {
        showPage(() => import('./pages/team/TeamHealthCheck.svelte'), params, 'team-health-check');
      });
    });
    router.on(`${appRoutes.login}/health-check/:healthCheckTeamId/:healthCheckId`, params => {
      showPage(() => import('./pages/user/Login.svelte'), params, 'login');
    });
    router.on(appRoutes.adminHealthCheckTemplates, () => {
      showPage(
        () => import('./pages/admin/healthcheck/HealthCheckTemplates.svelte'),
        {},
        'admin-health-check-templates',
      );
    });
  }

  if (SubscriptionsEnabled) {
    router.on(`${appRoutes.adminSubscriptions}`, () => {
      showPage(() => import('./pages/admin/Subscriptions.svelte'), {}, 'admin-subscriptions');
    });
    router.on(`${appRoutes.adminSubscriptions}/:subscriptionId`, params => {
      showPage(() => import('./pages/admin/Subscription.svelte'), params, 'admin-subscription');
    });
  }

  const uninstallLeaveGuard = installLeaveGuard(() => router.listen());

  // a sign in that left the app comes back to the landing page, not to the app that was being connected
  if (FeatureMCPOAuth && window.location.pathname === appRoutes.landing) {
    const signedIn = get(user);
    if (signedIn.id && validateUserIsRegistered(signedIn)) {
      const requestId = takePendingAuthorization();
      if (requestId) router.route(`${appRoutes.authorizeApp}/${requestId}`, true);
    }
  }

  const xfetch: ApiClient = apiclient(handle401);

  function handle401(skipRedirect: boolean = false) {
    user.delete();
    localStorage.removeItem('theme');
    (window as any).setTheme();
    if (!skipRedirect) {
      router.route(appRoutes.login);
    }
  }

  const stopVersionCheck = startVersionCheck({
    xfetch,
    currentVersion: AppVersion,
    onNewVersion: version => newVersion.set(version),
  });

  onDestroy(() => {
    stopVersionCheck();
    uninstallLeaveGuard();
    if (router.unlisten) {
      router.unlisten();
    }
  });
</script>

{#if localeReady}
  <Notifications bind:this={notifications} />

  <header class="w-full print:hidden">
    <NewVersionBanner />

    <GlobalAlerts registered={!!activeWarrior?.name || false} />
    <GlobalHeader {router} {xfetch} {notifications} currentPage={currentPage?.name ?? ''} />
  </header>

  <main class="flex-grow flex flex-wrap flex-col">
    {#if pageFailed}
      <div class="w-full text-center p-8 text-gray-800 dark:text-gray-200" role="alert">
        <p class="mb-4">{$LL.pageLoadError()}</p>
        <SolidButton onClick={() => window.location.reload()}>{$LL.pageLoadReload()}</SolidButton>
      </div>
    {:else if currentPage}
      <!-- a page reached by a link to another of its kind, such as the next retro, starts over with what it was given -->
      {#key JSON.stringify(currentPage.params)}
        <currentPage.route {...currentPage.params} {notifications} {router} {xfetch} />
      {/key}
    {/if}
  </main>

  <GlobalFooter />

  <!-- last, so that its dialog covers the header as well -->
  {#if AppConfig.FeatureProject && notifications}
    <ItemModalHost {xfetch} {notifications} />
    <DefinitionOverrideModal />
  {/if}
{/if}

{#if !localeReady || pagePending || (!currentPage && !pageFailed)}
  <FullpageLoader />
{/if}
