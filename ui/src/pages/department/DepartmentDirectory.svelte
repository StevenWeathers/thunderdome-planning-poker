<script lang="ts">
  import { onMount } from 'svelte';
  import { ChevronRight } from '@lucide/svelte';

  import { user } from '../../stores';
  import FeatureHiddenNotice from '../../components/settings/FeatureHiddenNotice.svelte';
  import { scopeApiPrefix, useScopeFeatures } from '../../components/settings/featureVisibility.svelte';
  import LL from '../../i18n/i18n-svelte';
  import { appRoutes } from '../../config';
  import { validateUserIsRegistered } from '../../validationUtils';
  import PageLayout from '../../components/PageLayout.svelte';
  import Directory from '../../components/team/Directory.svelte';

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
  const visible = useScopeFeatures(() => scopeApiPrefix({ organizationId, departmentId }));

  const deptPrefix = $derived(`/api/organizations/${organizationId}/departments/${departmentId}`);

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
        department = result.data.department;
        loaded = true;
      })
      .catch(function () {
        notifications.danger($LL.departmentGetError());
      });
  });
</script>

<svelte:head>
  <title>{$LL.directory()} {department.name} | {$LL.appName()}</title>
</svelte:head>

<PageLayout>
  {#if visible.hidden('directory')}
    <FeatureHiddenNotice />
  {:else}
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
    {$LL.directory()}
  </h1>

  {#if loaded}
    <Directory
      {xfetch}
      {notifications}
      apiPrefix={deptPrefix}
      teamRoutePrefix="{appRoutes.organization}/{organizationId}/department/{departmentId}"
      showTeamFilter
    />
  {/if}
  {/if}
</PageLayout>
