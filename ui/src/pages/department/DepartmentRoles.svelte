<script lang="ts">
  import { onMount } from 'svelte';
  import { ChevronRight } from '@lucide/svelte';

  import { user } from '../../stores';
  import LL from '../../i18n/i18n-svelte';
  import { appRoutes } from '../../config';
  import { validateUserIsAdmin, validateUserIsRegistered } from '../../validationUtils';
  import DepartmentPageLayout from '../../components/organization/DepartmentPageLayout.svelte';
  import OrgRolesList from '../../components/organization/OrgRolesList.svelte';
  import OrgReportingList from '../../components/organization/OrgReportingList.svelte';
  import DepartmentMemberRoles from '../../components/organization/DepartmentMemberRoles.svelte';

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

  let department = $state({ id: '', name: '' });
  let isAdmin = $state(false);
  let isOrgAdmin = $state(false);
  let loaded = $state(false);
  // bumped when roles, or who holds them, change, so the sections reading them load again
  let rolesVersion = $state(0);
  let membersVersion = $state(0);

  onMount(() => {
    if (!$user.id || !validateUserIsRegistered($user)) {
      router.route(appRoutes.login);
      return;
    }

    xfetch(deptPrefix)
      .then(res => res.json())
      .then(function (result) {
        department = result.data.department;
        isOrgAdmin = result.data.organizationRole === 'ADMIN' || validateUserIsAdmin($user);
        isAdmin = isOrgAdmin || result.data.departmentRole === 'ADMIN';
        loaded = true;
      })
      .catch(function () {
        notifications.danger($LL.departmentGetError());
      });
  });
</script>

<svelte:head>
  <title>{$LL.orgRoles()} {department.name} | {$LL.appName()}</title>
</svelte:head>

<DepartmentPageLayout activePage="roles" {organizationId} {departmentId}>
  <h1 class="mb-6 text-3xl font-semibold font-rajdhani dark:text-white">
    <span class="uppercase">{$LL.department()}</span>
    <ChevronRight class="w-8 h-8 inline-block" />
    <a
      class="text-blue-500 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-600"
      href="{appRoutes.organization}/{organizationId}/department/{departmentId}"
    >
      {department.name}
    </a>
    <ChevronRight class="w-8 h-8 inline-block" />
    {$LL.orgRoles()}
  </h1>

  {#if loaded}
    <div class="space-y-8">
      <OrgRolesList
        {xfetch}
        {notifications}
        apiPrefix={deptPrefix}
        {departmentId}
        {isOrgAdmin}
        canManage={isAdmin}
        handleChanged={() => {
          membersVersion++;
          rolesVersion++;
        }}
      />
      <DepartmentMemberRoles
        {xfetch}
        {notifications}
        apiPrefix={deptPrefix}
        {departmentId}
        canManage={isAdmin}
        version={membersVersion}
        handleChanged={() => rolesVersion++}
      />
      {#key rolesVersion}
        <OrgReportingList {xfetch} {notifications} apiPrefix={deptPrefix} {departmentId} canManage={isAdmin} />
      {/key}
    </div>
  {/if}
</DepartmentPageLayout>
