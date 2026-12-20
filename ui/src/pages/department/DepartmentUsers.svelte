<script lang="ts">
  import { onMount } from 'svelte';
  import { ChevronRight } from '@lucide/svelte';

  import { user } from '../../stores';
  import LL from '../../i18n/i18n-svelte';
  import { appRoutes } from '../../config';
  import { validateUserIsRegistered } from '../../validationUtils';
  import DepartmentPageLayout from '../../components/organization/DepartmentPageLayout.svelte';
  import UsersList from '../../components/team/UsersList.svelte';
  import InvitesList from '../../components/team/InvitesList.svelte';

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

  const usersPageLimit = 1000;
  const deptPrefix = $derived(`/api/organizations/${organizationId}/departments/${departmentId}`);

  let invitesList = $state<any>(undefined);
  let organization = $state({ id: '', name: '' });
  let department = $state({ id: '', name: '' });
  let isAdmin = $state(false);
  let users = $state<any[]>([]);

  function getDepartment() {
    xfetch(deptPrefix)
      .then(res => res.json())
      .then(function (result) {
        organization = result.data.organization;
        department = result.data.department;
        isAdmin = result.data.organizationRole === 'ADMIN' || result.data.departmentRole === 'ADMIN';
        getUsers();
      })
      .catch(function () {
        notifications.danger($LL.departmentGetError());
      });
  }

  function getUsers() {
    xfetch(`${deptPrefix}/users?limit=${usersPageLimit}&offset=0`)
      .then(res => res.json())
      .then(function (result) {
        users = result.data;
      })
      .catch(function () {
        notifications.danger($LL.teamGetUsersError());
      });
  }

  onMount(() => {
    if (!$user.id || !validateUserIsRegistered($user)) {
      router.route(appRoutes.login);
      return;
    }

    getDepartment();
  });
</script>

<svelte:head>
  <title>{$LL.users()} {department.name} | {$LL.appName()}</title>
</svelte:head>

<DepartmentPageLayout activePage="users" {organizationId} {departmentId}>
  <div class="mb-6 lg:mb-8 dark:text-white">
    <h1 class="text-3xl font-semibold font-rajdhani">
      <span class="uppercase">{$LL.department()}</span>
      <ChevronRight class="w-8 h-8 inline-block rtl:rotate-180" />
      {department.name}
      <ChevronRight class="w-8 h-8 inline-block rtl:rotate-180" />
      {$LL.users()}
    </h1>
    <div class="text-xl font-semibold font-rajdhani">
      <span class="uppercase">{$LL.organization()}</span>
      <ChevronRight class="inline-block rtl:rotate-180" />
      <a
        class="text-blue-500 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-600"
        href="{appRoutes.organization}/{organizationId}"
      >
        {organization.name}
      </a>
    </div>
  </div>

  {#if isAdmin}
    <div class="w-full mb-6 lg:mb-8">
      <InvitesList
        {xfetch}
        {router}
        {notifications}
        pageType="department"
        teamPrefix={deptPrefix}
        bind:this={invitesList}
      />
    </div>
  {/if}

  <UsersList
    {users}
    {getUsers}
    {xfetch}
    {notifications}
    {isAdmin}
    pageType="department"
    orgId={organizationId}
    deptId={departmentId}
    teamPrefix={deptPrefix}
    on:user-invited={() => {
      invitesList.f('user-invited');
    }}
  />
</DepartmentPageLayout>
