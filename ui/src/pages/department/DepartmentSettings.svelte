<script lang="ts">
  import { onMount } from 'svelte';
  import { ChevronRight } from '@lucide/svelte';
  import { user } from '../../stores';
  import LL from '../../i18n/i18n-svelte';
  import { appRoutes } from '../../config';
  import { validateUserIsRegistered } from '../../validationUtils';
  import DepartmentPageLayout from '../../components/organization/DepartmentPageLayout.svelte';
  import HollowButton from '../../components/global/HollowButton.svelte';
  import DeleteConfirmation from '../../components/global/DeleteConfirmation.svelte';
  import CreateDepartment from '../../components/team/CreateDepartment.svelte';
  import ScopeSettings from '../../components/settings/ScopeSettings.svelte';
  import ScopeFeatures from '../../components/settings/ScopeFeatures.svelte';
  import LogoUpload from '../../components/global/LogoUpload.svelte';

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
  let department = $state({ id: '', name: '', color: 'gray', logoVersion: 0 });
  let isAdmin = $state(false);

  function getDepartment() {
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
  }

  let showDeleteDepartment = $state(false);

  function toggleDeleteDepartment() {
    showDeleteDepartment = !showDeleteDepartment;
  }

  function handleDeleteDepartment() {
    xfetch(deptPrefix, { method: 'DELETE' })
      .then(function () {
        toggleDeleteDepartment();
        notifications.success($LL.departmentDeleteSuccess());
        router.route(`${appRoutes.organization}/${organizationId}/departments`);
      })
      .catch(function () {
        notifications.danger($LL.departmentDeleteError());
      });
  }

  let showDepartmentUpdate = $state(false);

  function toggleUpdateDepartment() {
    showDepartmentUpdate = !showDepartmentUpdate;
  }

  function updateDepartmentHandler(name: string, color: string) {
    xfetch(deptPrefix, { method: 'PUT', body: { name, color } })
      .then(res => res.json())
      .then(function () {
        toggleUpdateDepartment();
        getDepartment();
        notifications.success($LL.deptUpdateSuccess());
      })
      .catch(function () {
        notifications.danger($LL.deptUpdateError());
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
  <title>{$LL.settings()} {department.name} | {$LL.appName()}</title>
</svelte:head>

<DepartmentPageLayout activePage="settings" {organizationId} {departmentId}>
  <div class="flex mb-6 lg:mb-8 dark:text-white">
    <div class="flex-1">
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
    {#if isAdmin}
      <div class="flex-1 text-right">
        <HollowButton onClick={toggleUpdateDepartment} testid="department-edit">{$LL.edit()}</HollowButton>
      </div>
    {/if}
  </div>

  {#if showDepartmentUpdate}
    <CreateDepartment
      departmentName={department.name}
      color={department.color}
      toggleCreate={toggleUpdateDepartment}
      handleCreate={updateDepartmentHandler}
    />
  {/if}

    <LogoUpload
      {xfetch}
      {notifications}
      apiPath={deptPrefix}
      name={department.name}
      color={department.color}
      bind:logoVersion={department.logoVersion}
      canEdit={isAdmin}
      subscribed={organization.subscribed}
    />

  <ScopeFeatures {xfetch} {notifications} apiPrefix={deptPrefix} {isAdmin} />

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

  {#if isAdmin}
    <div class="w-full text-center mt-8">
      <HollowButton onClick={toggleDeleteDepartment} color="red" testid="department-delete">
        {$LL.deleteDepartment()}
      </HollowButton>
    </div>
  {/if}

  {#if showDeleteDepartment}
    <DeleteConfirmation
      toggleDelete={toggleDeleteDepartment}
      handleDelete={handleDeleteDepartment}
      confirmText={$LL.deleteDepartmentConfirmText()}
      confirmBtnText={$LL.deleteDepartment()}
    />
  {/if}
</DepartmentPageLayout>
