<script lang="ts">
  import { onMount } from 'svelte';
  import { ChevronRight } from '@lucide/svelte';

  import { user } from '../../stores';
  import LL from '../../i18n/i18n-svelte';
  import { appRoutes, AppConfig } from '../../config';
  import { validateUserIsAdmin, validateUserIsRegistered } from '../../validationUtils';
  import OrgPageLayout from '../../components/organization/OrgPageLayout.svelte';
  import HolidaysList from '../../components/team/HolidaysList.svelte';
  import FeatureSubscribeBanner from '../../components/global/FeatureSubscribeBanner.svelte';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';

  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
    organizationId: string;
  }

  let { xfetch, router, notifications, organizationId }: Props = $props();

  const orgPrefix = $derived(`/api/organizations/${organizationId}`);

  let organization = $state({ id: '', name: '', subscribed: false });
  let isAdmin = $state(false);
  let loaded = $state(false);
  const locked = $derived(AppConfig.SubscriptionsEnabled && !organization.subscribed && !validateUserIsAdmin($user));

  onMount(() => {
    if (!$user.id || !validateUserIsRegistered($user)) {
      router.route(appRoutes.login);
      return;
    }

    xfetch(orgPrefix)
      .then(res => res.json())
      .then(function (result) {
        isAdmin = result.data.role === 'ADMIN' || validateUserIsAdmin($user);
        organization = result.data.organization;
        loaded = true;
      })
      .catch(function () {
        notifications.danger($LL.organizationGetError());
      });
  });
</script>

<svelte:head>
  <title>{$LL.holidays()} {organization.name} | {$LL.appName()}</title>
</svelte:head>

<OrgPageLayout activePage="Holidays" {organizationId}>
  <h1 class="mb-6 text-3xl font-semibold font-rajdhani dark:text-white">
    <span class="uppercase">{$LL.organization()}</span>
    <ChevronRight class="w-8 h-8 inline-block" />
    {organization.name}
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
      apiPrefix={orgPrefix}
      ownScope="organization"
      canManage={isAdmin && !locked}
    />
  {/if}
</OrgPageLayout>
