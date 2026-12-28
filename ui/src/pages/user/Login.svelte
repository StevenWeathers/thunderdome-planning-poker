<script lang="ts">
  import { AppConfig, appRoutes } from '../../config';
  import LL from '../../i18n/i18n-svelte';
  import LoginForm from '../../components/auth/LoginForm.svelte';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';

  interface Props {
    router: any;
    xfetch: ApiClient;
    notifications: NotificationService;
    battleId: any;
    retroId: any;
    reviewId?: string;
    storyboardId: any;
    healthCheckTeamId?: string;
    healthCheckId?: string;
    subscription?: boolean;
    orgInviteId: any;
    teamInviteId: any;
    deptInviteId?: any;
    projectInviteId?: any;
    feedbackSlug?: string;
    authorizeRequestId?: string;
  }

  let {
    router,
    xfetch,
    notifications,
    battleId,
    retroId,
    reviewId,
    storyboardId,
    healthCheckTeamId,
    healthCheckId,
    subscription = false,
    orgInviteId,
    teamInviteId,
    deptInviteId,
    projectInviteId,
    feedbackSlug,
    authorizeRequestId,
  }: Props = $props();

  const { AllowRegistration } = AppConfig;

  let registerLink = $state(AllowRegistration ? appRoutes.register : '');
  $effect(() => {
    if (!AllowRegistration) {
      registerLink = '';
      return;
    }
    let base = appRoutes.register;
    if (teamInviteId) {
      base = `${base}/team/${teamInviteId}`;
    }
    if (orgInviteId) {
      base = `${base}/organization/${orgInviteId}`;
    }
    if (deptInviteId) {
      base = `${base}/department/${deptInviteId}`;
    }
    if (projectInviteId) {
      base = `${base}/project/${projectInviteId}`;
    }
    if (battleId) {
      base = `${base}/battle/${battleId}`;
    }
    if (retroId) {
      base = `${base}/retro/${retroId}`;
    }
    if (reviewId) {
      base = `${base}/sprint-review/${reviewId}`;
    }
    if (storyboardId) {
      base = `${base}/storyboard/${storyboardId}`;
    }
    if (subscription) {
      base = `${base}/subscription`;
    }
    registerLink = base;
  });

  let targetPage = $state(appRoutes.dashboard);
  $effect(() => {
    let next = appRoutes.dashboard;
    if (teamInviteId) {
      next = `${appRoutes.invite}/team/${teamInviteId}`;
    }
    if (orgInviteId) {
      next = `${appRoutes.invite}/organization/${orgInviteId}`;
    }
    if (deptInviteId) {
      next = `${appRoutes.invite}/department/${deptInviteId}`;
    }
    if (projectInviteId) {
      next = `${appRoutes.invite}/project/${projectInviteId}`;
    }
    if (subscription) {
      next = `${appRoutes.subscriptionPricing}`;
    }
    if (battleId) {
      next = `${appRoutes.game}/${battleId}`;
    }
    if (retroId) {
      next = `${appRoutes.retro}/${retroId}`;
    }
    if (reviewId) {
      next = `${appRoutes.sprintReview}/${reviewId}`;
    }
    if (storyboardId) {
      next = `${appRoutes.storyboard}/${storyboardId}`;
    }
    if (feedbackSlug) {
      next = `${appRoutes.feedbackPortal}/${feedbackSlug}`;
    }
    if (healthCheckTeamId && healthCheckId) {
      next = `${appRoutes.team}/${healthCheckTeamId}/health-checks/${healthCheckId}`;
    }
    if (authorizeRequestId) {
      next = `${appRoutes.authorizeApp}/${authorizeRequestId}`;
    }
    targetPage = next;
  });
</script>

<svelte:head>
  <title>{$LL.login()} | {$LL.appName()}</title>
</svelte:head>

<h1 class="sr-only">
  {$LL.login()}
</h1>
<div
  class="space-y-8 flex items-center justify-center min-h-[80vh] bg-gradient-to-br from-blue-200 via-purple-200 to-indigo-300 dark:from-blue-800 dark:via-purple-800 dark:to-indigo-800"
>
  <div class="p-8 rounded-2xl shadow-2xl backdrop-blur-sm bg-white/70 dark:bg-gray-800/50">
    <LoginForm {xfetch} {notifications} {router} {registerLink} {targetPage} />
  </div>
</div>
