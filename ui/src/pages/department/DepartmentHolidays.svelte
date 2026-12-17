<script lang="ts">
  import { onMount } from 'svelte';
  import { ChevronRight } from '@lucide/svelte';

  import { user } from '../../stores';
  import FeatureHiddenNotice from '../../components/settings/FeatureHiddenNotice.svelte';
  import { scopeApiPrefix, useScopeFeatures } from '../../components/settings/featureVisibility.svelte';
  import LL from '../../i18n/i18n-svelte';
  import { appRoutes, AppConfig } from '../../config';
  import { validateUserIsAdmin, validateUserIsRegistered } from '../../validationUtils';
  import PageLayout from '../../components/PageLayout.svelte';
  import HolidaysList from '../../components/team/HolidaysList.svelte';
  import FeatureSubscribeBanner from '../../components/global/FeatureSubscribeBanner.svelte';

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

  let organization = $state({ id: '', name: '', subscribed: false });
  let department = $state({ id: '', name: '' });
  let isAdmin = $state(false);
  let loaded = $state(false);
  const locked = $derived(AppConfig.SubscriptionsEnabled && !organization.subscribed && !validateUserIsAdmin($user));

  onMount(() => {
    if (!$user.id || !validateUserIsRegistered($user)) {
      router.route(appRoutes.login);
      return;
    }

    xfetch(deptPrefix)
      .then(res => res.json())
      .then(function (result) {
        isAdmin =
          result.data.organizationRole === 'ADMIN' || result.data.departmentRole === 'ADMIN' || validateUserIsAdmin($user);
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
  <title>{$LL.holidays()} {department.name} | {$LL.appName()}</title>
</svelte:head>

<PageLayout>
  {#if visible.hidden('availability')}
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
    {$LL.holidays()}
  </h1>

  {#if loaded}
    {#if locked && isAdmin}
      <FeatureSubscribeBanner salesPitch={$LL.availabilitySubscribe()} />
    {/if}
    <HolidaysList
      {xfetch}
      {notifications}
      apiPrefix={deptPrefix}
      ownScope="department"
      canManage={isAdmin && !locked}
    />
  {/if}
  {/if}
</PageLayout>
