<script lang="ts">
  import { onMount } from 'svelte';

  import { user } from '../../stores';
  import LL from '../../i18n/i18n-svelte';
  import { appRoutes } from '../../config';
  import { validateUserIsRegistered } from '../../validationUtils';
  import { ChevronRight } from '@lucide/svelte';
  import ScopeSettings from '../../components/settings/ScopeSettings.svelte';
  import OrgPageLayout from '../../components/organization/OrgPageLayout.svelte';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';

  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
    organizationId: any;
  }

  let { xfetch, router, notifications, organizationId }: Props = $props();

  const orgPrefix = $derived(`/api/organizations/${organizationId}`);

  let organization = $state({ id: '', name: '', subscribed: false });
  let role = $state('MEMBER');
  const isAdmin = $derived(role === 'ADMIN');

  function getOrganization() {
    xfetch(orgPrefix)
      .then(res => res.json())
      .then(function (result) {
        organization = result.data.organization;
        role = result.data.role;
      })
      .catch(function () {
        notifications.danger($LL.organizationGetError());
      });
  }

  onMount(() => {
    if (!$user.id || !validateUserIsRegistered($user)) {
      router.route(appRoutes.login);
      return;
    }

    getOrganization();
  });
</script>

<svelte:head>
  <title>{$LL.settings()} {organization.name} | {$LL.appName()}</title>
</svelte:head>

<OrgPageLayout activePage="settings" {organizationId}>
  <h1 class="mb-6 text-3xl font-semibold font-rajdhani dark:text-white">
    <span class="uppercase">{$LL.organization()}</span>
    <ChevronRight class="w-8 h-8 inline-block" />
    {organization.name}
    <ChevronRight class="w-8 h-8 inline-block" />
    {$LL.settings()}
  </h1>

  <ScopeSettings
    {xfetch}
    {notifications}
    scope="organization"
    {isAdmin}
    subscribed={organization.subscribed}
    apiPrefix={orgPrefix}
    {organizationId}
  />
</OrgPageLayout>
