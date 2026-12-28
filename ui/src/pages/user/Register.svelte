<script lang="ts">
  import { user } from '../../stores';
  import LL from '../../i18n/i18n-svelte';
  import { AppConfig, appRoutes } from '../../config';
  import { saveTargetPage } from '../../components/auth/magicLinkTarget';
  import UserRegisterForm from '../../components/user/UserRegisterForm.svelte';
  import { onMount } from 'svelte';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';
  import type { SessionUser } from '../../types/user';

  interface Props {
    router: any;
    xfetch: ApiClient;
    notifications: NotificationService;
    battleId: any;
    retroId: any;
    reviewId?: string;
    storyboardId: any;
    orgInviteId: any;
    teamInviteId: any;
    deptInviteId?: any;
    projectInviteId?: any;
    subscription?: boolean;
  }

  let {
    router,
    xfetch,
    notifications,
    battleId,
    retroId,
    reviewId,
    storyboardId,
    orgInviteId,
    teamInviteId,
    deptInviteId,
    projectInviteId,
    subscription = false,
  }: Props = $props();

  let userName = $user.name || '';
  // an invite is for an account, a guest could not accept it
  const wasInvited = $derived(!!(orgInviteId || teamInviteId || deptInviteId || projectInviteId));
  // set once an account has to be activated by the link emailed to it
  let linkSentTo = $state('');
  // set when the account has to verify its email before it can sign in
  let verifySentTo = $state('');
  let inviteDetails = $state({
    email: '',
  });

  function targetPage() {
    let tp = appRoutes.dashboard;

    if (teamInviteId) {
      tp = `${appRoutes.invite}/team/${teamInviteId}`;
    }
    if (orgInviteId) {
      tp = `${appRoutes.invite}/organization/${orgInviteId}`;
    }
    if (deptInviteId) {
      tp = `${appRoutes.invite}/department/${deptInviteId}`;
    }
    if (projectInviteId) {
      tp = `${appRoutes.invite}/project/${projectInviteId}`;
    }
    if (subscription) {
      tp = `${appRoutes.subscriptionPricing}`;
    }

    if (battleId) {
      tp = `${appRoutes.game}/${battleId}`;
    }

    if (retroId) {
      tp = `${appRoutes.retro}/${retroId}`;
    }

    if (reviewId) {
      tp = `${appRoutes.sprintReview}/${reviewId}`;
    }

    if (storyboardId) {
      tp = `${appRoutes.storyboard}/${storyboardId}`;
    }

    return tp;
  }

  function createUserGuest(name: string) {
    const body = {
      name,
    };

    xfetch('/api/auth/guest', { body })
      .then(res => res.json())
      .then(function (result) {
        const newWarrior = result.data;
        user.create({
          id: newWarrior.id,
          name: newWarrior.name,
          rank: newWarrior.rank,
          notificationsEnabled: newWarrior.notificationsEnabled,
        } as SessionUser);

        router.route(targetPage(), true);
      })
      .catch(function () {
        notifications.danger($LL.guestRegisterError());
      });
  }

  function createUserRegistered(name: string, email: string, password1: string, password2: string) {
    const body = {
      name,
      email,
      password1,
      password2,
    };

    xfetch('/api/auth/register', { body })
      .then(res => res.json())
      .then(function (result) {
        const newWarrior = result.data;
        if (AppConfig.MagicLinkRequired) {
          saveTargetPage(targetPage());
          linkSentTo = newWarrior.email;
          // a guest who upgraded is no longer logged in
          user.delete();
          return;
        }
        if (AppConfig.RequireVerifiedEmail) {
          // the server issues no session until the email is verified
          verifySentTo = newWarrior.email;
          user.delete();
          return;
        }
        user.create({
          id: newWarrior.id,
          name: newWarrior.name,
          email: newWarrior.email,
          rank: newWarrior.rank,
          verified: newWarrior.verified,
          notificationsEnabled: newWarrior.notificationsEnabled,
          subscribed: false,
        } as SessionUser);

        router.route(targetPage(), true);
      })
      .catch(function () {
        notifications.danger($LL.registerError());
      });
  }

  function getInviteDetails() {
    const [inviteType, inviteId] = Object.entries({
      team: teamInviteId,
      department: deptInviteId,
      project: projectInviteId,
      organization: orgInviteId,
    }).find(([, id]) => id) ?? ['organization', orgInviteId];
    xfetch(`/api/auth/invite/${inviteType}/${inviteId}`)
      .then(res => res.json())
      .then(function (result) {
        inviteDetails = result.data;
      })
      .catch(function () {
        notifications.danger($LL.registerInviteError());
      });
  }

  const loginLinkContextClasses = 'font-rajdhani uppercase text-lg md:text-xl lg:text-2xl md:leading-tight';
  const loginLinkClasses =
    'font-bold underline text-blue-600 dark:text-cyan-300 hover:text-purple-700 dark:hover:text-yellow-thunder transition-colors duration-300';

  onMount(() => {
    if (orgInviteId || teamInviteId || deptInviteId || projectInviteId) {
      getInviteDetails();
    }
  });
</script>

<svelte:head>
  <title>{$LL.register()} | {$LL.appName()}</title>
</svelte:head>

<div
  class="min-h-[80vh] py-10 space-y-8 bg-gradient-to-br from-blue-200 via-purple-200 to-indigo-300 dark:from-blue-800 dark:via-purple-800 dark:to-indigo-800"
>
  <div class="w-full text-center text-gray-700 dark:text-white">
    <h1
      class="font-rajdhani leading-tight uppercase text-4xl md:text-5xl font-semibold dark:drop-shadow-[0_2px_2px_rgba(0,0,0,0.8)]"
    >
      {$LL.register()}
    </h1>
    {#if teamInviteId != null}
      <div class={loginLinkContextClasses}>{$LL.registerJoinTeam()}</div>
    {/if}
    {#if orgInviteId != null}
      <div class={loginLinkContextClasses}>{$LL.registerJoinOrganization()}</div>
    {/if}
    {#if deptInviteId != null}
      <div class={loginLinkContextClasses}>{$LL.registerJoinDepartment()}</div>
    {/if}
    {#if projectInviteId != null}
      <div class={loginLinkContextClasses}>{$LL.registerJoinProject()}</div>
    {/if}
    {#if battleId}
      <div class={loginLinkContextClasses}>
        {@html $LL.loginForBattle({
          loginOpen: `<a href="${appRoutes.login}/battle/${battleId}" class="${loginLinkClasses}">`,
          loginClose: `</a>`,
        })}
      </div>
    {/if}
    {#if retroId}
      <div class={loginLinkContextClasses}>
        {@html $LL.loginForRetro({
          loginOpen: `<a href="${appRoutes.login}/retro/${retroId}" class="${loginLinkClasses}">`,
          loginClose: `</a>`,
        })}
      </div>
    {/if}
    {#if reviewId}
      <div class={loginLinkContextClasses}>
        <a href="{appRoutes.login}/sprint-review/{reviewId}" class={loginLinkClasses}>{$LL.sprintReviewSignIn()}</a>
      </div>
    {/if}
    {#if storyboardId}
      <div class={loginLinkContextClasses}>
        {@html $LL.loginForStoryboard({
          loginOpen: `<a href="${appRoutes.login}/storyboard/${storyboardId}" class="${loginLinkClasses}">`,
          loginClose: `</a>`,
        })}
      </div>
    {/if}
  </div>

  <div class="w-full flex flex-wrap justify-center">
    <div
      class="w-full md:max-w-lg p-8 space-y-8 rounded-2xl shadow-2xl backdrop-blur-sm bg-white/70 dark:bg-gray-800/50"
    >
      {#if linkSentTo}
        <p class="text-center text-lg text-gray-700 dark:text-gray-300" role="status">
          {$LL.registerCheckEmail({ email: linkSentTo })}
        </p>
        <div class="text-center">
          <a class="font-semibold text-indigo-600 dark:text-indigo-300" href={appRoutes.login}>
            {$LL.returnToLogin()}
          </a>
        </div>
      {:else if verifySentTo}
        <p class="text-center text-lg text-gray-700 dark:text-gray-300" role="status" data-testid="verify-email-sent">
          {$LL.registerVerifyEmail({ email: verifySentTo })}
        </p>
        <div class="text-center">
          <a class="font-semibold text-indigo-600 dark:text-indigo-300" href={appRoutes.login}>
            {$LL.returnToLogin()}
          </a>
        </div>
      {:else}
        <UserRegisterForm
          {userName}
          handleFullAccountRegistration={createUserRegistered}
          handleGuestRegistration={createUserGuest}
          {notifications}
          email={wasInvited ? inviteDetails.email : ''}
          {wasInvited}
          fullOnly={wasInvited}
        />
      {/if}
    </div>
  </div>
</div>
