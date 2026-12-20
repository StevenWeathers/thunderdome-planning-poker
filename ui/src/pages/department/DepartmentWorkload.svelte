<script lang="ts">
  import { onMount } from 'svelte';
  import { ChevronRight } from '@lucide/svelte';

  import { user } from '../../stores';
  import LL from '../../i18n/i18n-svelte';
  import { appRoutes } from '../../config';
  import { validateUserIsAdmin, validateUserIsRegistered } from '../../validationUtils';
  import DepartmentPageLayout from '../../components/organization/DepartmentPageLayout.svelte';
  import Workload from '../../components/project/Workload.svelte';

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
  let loaded = $state(false);

  onMount(() => {
    if (!$user.id || !validateUserIsRegistered($user)) {
      router.route(appRoutes.login);
      return;
    }

    xfetch(deptPrefix)
      .then(res => res.json())
      .then(function (result) {
        const isAdmin = result.data.organizationRole === 'ADMIN' || result.data.departmentRole === 'ADMIN';
        if (!isAdmin && !validateUserIsAdmin($user)) {
          router.route(`${appRoutes.organization}/${organizationId}/department/${departmentId}/projects`);
          return;
        }
        organization = result.data.organization;
        department = result.data.department;
        loaded = true;
      })
      .catch(function () {
        notifications.danger($LL.departmentGetError());
      });
  });
</script>

<svelte:head>
  <title>{$LL.workload()} {department.name} | {$LL.appName()}</title>
</svelte:head>

<DepartmentPageLayout activePage="projects" {organizationId} {departmentId}>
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
    {$LL.workload()}
  </h1>

  {#if loaded}
    <Workload {xfetch} {notifications} apiPrefix={deptPrefix} subscribed={organization.subscribed} />
  {/if}
</DepartmentPageLayout>
