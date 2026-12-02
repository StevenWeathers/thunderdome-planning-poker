<script lang="ts">
  import { onMount } from 'svelte';
  import { ChevronRight } from '@lucide/svelte';
  import { user } from '../../stores';
  import LL from '../../i18n/i18n-svelte';
  import { appRoutes } from '../../config';
  import { validateUserIsRegistered } from '../../validationUtils';
  import PageLayout from '../../components/PageLayout.svelte';
  import ScopeSettings from '../../components/settings/ScopeSettings.svelte';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';

  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
    organizationId: string;
    departmentId: string;
  }

  let { xfetch, router, notifications, organizationId, departmentId }: Props = $props();

  const deptPrefix = $derived(`/api/organizations/${organizationId}/departments/${departmentId}`);

  let organization = $state({ id: '', name: '', subscribed: false });
  let department = $state({ id: '', name: '' });
  let isAdmin = $state(false);

  onMount(() => {
    if (!$user.id || !validateUserIsRegistered($user)) {
      router.route(appRoutes.login);
      return;
    }

    xfetch(deptPrefix)
      .then(res => res.json())
      .then(function (result) {
        organization = result.data.organization;
        department = result.data.department;
        isAdmin = result.data.organizationRole === 'ADMIN' || result.data.departmentRole === 'ADMIN';
      })
      .catch(function () {
        notifications.danger($LL.departmentGetError());
      });
  });
</script>

<svelte:head>
  <title>{$LL.settings()} {department.name} | {$LL.appName()}</title>
</svelte:head>

<PageLayout>
  <div class="mb-6 lg:mb-8 dark:text-white">
    <h1 class="text-3xl font-semibold font-rajdhani">
      <span class="uppercase">{$LL.department()}</span>
      <ChevronRight class="w-8 h-8 inline-block" />
      <a
        class="text-blue-500 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-600"
        href="{appRoutes.organization}/{organizationId}/department/{departmentId}"
      >
        {department.name}
      </a>
      <ChevronRight class="w-8 h-8 inline-block" />
      {$LL.settings()}
    </h1>
    <div class="text-xl font-semibold font-rajdhani">
      <span class="uppercase">{$LL.organization()}</span>
      <ChevronRight class="inline-block" />
      <a
        class="text-blue-500 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-600"
        href="{appRoutes.organization}/{organizationId}"
      >
        {organization.name}
      </a>
    </div>
  </div>

  <ScopeSettings
    {xfetch}
    {notifications}
    scope="department"
    {isAdmin}
    subscribed={organization.subscribed}
    apiPrefix={deptPrefix}
    {organizationId}
    {departmentId}
  />
</PageLayout>
