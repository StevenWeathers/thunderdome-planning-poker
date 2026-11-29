<script lang="ts">
  import { untrack } from 'svelte';
  import { user, userNotificationsChanged } from '../../stores';
  import PageLayout from '../../components/PageLayout.svelte';
  import { AppConfig, appRoutes } from '../../config';
  import SolidButton from '../../components/global/SolidButton.svelte';
  import HollowButton from '../../components/global/HollowButton.svelte';
  import LL from '../../i18n/i18n-svelte';
  import { Ban, Check, Mail, TriangleAlert } from '@lucide/svelte';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';
  import type { UserInvite } from '../../types/userNotification';

  interface Props {
    router: any;
    xfetch: ApiClient;
    notifications: NotificationService;
    inviteType: any;
    inviteId: any;
  }

  let { router, xfetch, notifications, inviteType, inviteId }: Props = $props();

  type Status = 'loading' | 'review' | 'accepted' | 'rejected' | 'error';

  let status: Status = $state('loading');
  let invite: UserInvite | undefined = $state();
  let targetPage = $state('');
  let joined = $state({
    id: '',
    name: '',
    role: '',
    organization_id: '',
    department_id: '',
  });
  let inviteErr = $state('');
  let canReject = $state(false);
  let submitting = $state(false);
  // the invite can change without the page being recreated, so late responses are ignored
  let current = 0;

  function getTargetPage() {
    if (inviteType === 'team') {
      if (joined.department_id) {
        return `${appRoutes.organization}/${joined.organization_id}/department/${joined.department_id}/team`;
      }

      if (joined.organization_id) {
        return `${appRoutes.organization}/${joined.organization_id}/team`;
      }

      return appRoutes.team;
    }

    if (inviteType === 'department') {
      return `${appRoutes.organization}/${joined.organization_id}/department`;
    }

    if (inviteType === 'organization') {
      return appRoutes.organization;
    }

    if (inviteType === 'project') {
      return appRoutes.projects;
    }

    return '';
  }

  // each kind needs its own sentence, the noun's grammar differs between languages
  function receivedMessage() {
    switch (inviteType) {
      case 'organization':
        return $LL.inviteReceivedOrganization();
      case 'department':
        return $LL.inviteReceivedDepartment();
      case 'project':
        return $LL.inviteReceivedProject();
      default:
        return $LL.inviteReceivedTeam();
    }
  }

  function joinedMessage() {
    switch (inviteType) {
      case 'organization':
        return $LL.inviteJoinedOrganization();
      case 'department':
        return $LL.inviteJoinedDepartment();
      case 'project':
        return $LL.inviteJoinedProject();
      default:
        return $LL.inviteJoinedTeam();
    }
  }

  function showError(request: number, error: any) {
    const response = Array.isArray(error) ? error[1] : undefined;
    const show = (message: string) => {
      if (request !== current) return;
      inviteErr = message;
      status = 'error';
      // it may have been revoked or expired while it was listed
      userNotificationsChanged.update(n => n + 1);
    };

    if (response?.status === 404) {
      show($LL.inviteNotFound());
    } else if (response) {
      response
        .json()
        .then((result: any) => show(result.error))
        .catch(() => show($LL.inviteInternalError()));
    } else {
      show($LL.inviteInternalError());
    }
  }

  function loadInvite() {
    const request = ++current;
    status = 'loading';
    submitting = false;
    // LDAP and header auth vouch for email addresses, otherwise only verified users may reject
    canReject = AppConfig.LdapEnabled || AppConfig.HeaderAuthEnabled;

    xfetch(`/api/users/${$user.id}/invite/${inviteType}/${inviteId}`)
      .then(res => res.json())
      .then(function (result) {
        if (request !== current) return;
        invite = result.data;
        status = 'review';
      })
      .catch(error => showError(request, error));

    if (!canReject) {
      xfetch(`/api/users/${$user.id}`)
        .then(res => res.json())
        .then(function (result) {
          if (request === current) canReject = !!result.data.verified;
        })
        .catch(() => {});
    }
  }

  function acceptInvite() {
    const request = current;
    submitting = true;

    xfetch(`/api/users/${$user.id}/invite/${inviteType}/${inviteId}`, {
      method: 'POST',
      body: {},
    })
      .then(res => res.json())
      .then(function (result) {
        userNotificationsChanged.update(n => n + 1);
        if (request !== current) return;
        joined = result.data;
        targetPage = getTargetPage();
        status = 'accepted';
      })
      .catch(error => showError(request, error));
  }

  function rejectInvite() {
    const request = current;
    submitting = true;

    xfetch(`/api/users/${$user.id}/invite/${inviteType}/${inviteId}`, { method: 'DELETE' })
      .then(function () {
        userNotificationsChanged.update(n => n + 1);
        if (request === current) status = 'rejected';
      })
      .catch(function () {
        if (request !== current) return;
        submitting = false;
        notifications.danger($LL.inviteRejectError());
      });
  }

  $effect(() => {
    void inviteType;
    void inviteId;
    untrack(() => {
      if ($user.id && $user.rank !== 'GUEST') {
        loadInvite();
      } else {
        router.route(`${appRoutes.login}/${inviteType}/${inviteId}`, true);
      }
    });
  });
</script>

<PageLayout>
  <div class="flex justify-center">
    <div
      class="w-full max-w-lg relative p-4 lg:p-8 text-center bg-white rounded-lg shadow dark:bg-gray-800 sm:p-5 text-center mt-8 lg:mt-12"
    >
      {#if status === 'review' && invite}
        <div
          class="w-12 h-12 rounded-full bg-indigo-100 dark:bg-indigo-900 p-2 flex items-center justify-center mx-auto mb-3.5"
        >
          <Mail class="w-8 h-8 text-indigo-600 dark:text-indigo-300" aria-hidden="true" />
        </div>
        <h1 class="text-lg text-gray-700 dark:text-gray-300">{receivedMessage()}</h1>
        <p class="mb-4 text-2xl font-semibold text-gray-900 dark:text-white break-words">{invite.name}</p>
        <dl class="mb-6 text-sm text-gray-600 dark:text-gray-400">
          <div>
            <dt class="inline">{$LL.role()}:</dt>
            <dd class="inline font-semibold">{invite.role}</dd>
          </div>
          <div>
            <dt class="inline">{$LL.expireDate()}:</dt>
            <dd class="inline font-semibold">{new Date(invite.expireDate).toLocaleString()}</dd>
          </div>
        </dl>
        <div class="flex justify-center gap-3">
          {#if canReject}
            <HollowButton onClick={rejectInvite} disabled={submitting} color="red" testid="invite-reject">
              {$LL.rejectInvite()}
            </HollowButton>
          {/if}
          <SolidButton onClick={acceptInvite} disabled={submitting} testid="invite-accept">
            {$LL.acceptInvite()}
          </SolidButton>
        </div>
      {:else if status === 'error'}
        <div
          class="w-12 h-12 rounded-full bg-red-100 dark:bg-red-900 p-2 flex items-center justify-center mx-auto mb-3.5"
        >
          <TriangleAlert class="w-8 h-8 text-red-500 dark:text-red-400" />
          <span class="sr-only">{$LL.inviteFailure()}</span>
        </div>
        <div class="text-lg font-semibold text-gray-900 dark:text-white">
          {$LL.inviteProcessError()}<br />
          <span class="text-red-500 dark:text-red-400">{inviteErr}</span>
        </div>
      {:else if status === 'rejected'}
        <div
          class="w-12 h-12 rounded-full bg-gray-100 dark:bg-gray-700 p-2 flex items-center justify-center mx-auto mb-3.5"
        >
          <Ban class="w-8 h-8 text-gray-500 dark:text-gray-300" aria-hidden="true" />
        </div>
        <div class="mb-4 text-lg font-semibold text-gray-900 dark:text-white">{$LL.inviteRejected()}</div>
        <SolidButton color="blue" href={appRoutes.dashboard}>{$LL.inviteGoToDashboard()}</SolidButton>
      {:else if status === 'accepted'}
        <div
          class="w-12 h-12 rounded-full bg-green-100 dark:bg-green-900 p-2 flex items-center justify-center mx-auto mb-3.5"
        >
          <Check class="inline-block w-8 h-8 text-green-500 dark:text-green-400" />
          <span class="sr-only">{$LL.inviteSuccess()}</span>
        </div>
        <div class="mb-4 text-lg font-semibold text-gray-900 dark:text-white">
          {joinedMessage()}<br />
          {joined.name}
        </div>
        <div>
          <SolidButton color="blue" href="{targetPage}/{joined.id}">{$LL.inviteContinue()}</SolidButton>
        </div>
      {/if}
    </div>
  </div>
</PageLayout>
