<script lang="ts">
  import { onMount } from 'svelte';
  import { ChevronRight } from '@lucide/svelte';

  import { user } from '../../stores';
  import LL from '../../i18n/i18n-svelte';
  import { appRoutes } from '../../config';
  import { validateUserIsRegistered } from '../../validationUtils';
  import OrgPageLayout from '../../components/organization/OrgPageLayout.svelte';
  import ShoutoutBoard from '../../components/shoutout/ShoutoutBoard.svelte';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';

  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
    organizationId: string;
  }

  let { xfetch, router, notifications, organizationId }: Props = $props();

  let name = $state('');

  onMount(() => {
    if (!$user.id || !validateUserIsRegistered($user)) {
      router.route(appRoutes.login);
      return;
    }

    xfetch(`/api/organizations/${organizationId}`)
      .then(res => res.json())
      .then(result => {
        name = result.data.organization.name;
      })
      .catch(() => {
        notifications.danger($LL.organizationGetError());
      });
  });
</script>

<svelte:head>
  <title>{$LL.shoutouts()} {name} | {$LL.appName()}</title>
</svelte:head>

<OrgPageLayout activePage="Shoutouts" {organizationId}>
  <h1 class="mb-2 text-3xl font-semibold font-rajdhani dark:text-white">
    <span class="uppercase">{$LL.organization()}</span>
    <ChevronRight class="w-8 h-8 inline-block rtl:rotate-180" />
    {name}
    <ChevronRight class="w-8 h-8 inline-block rtl:rotate-180" />
    {$LL.shoutouts()}
  </h1>

  {#key organizationId}
    <ShoutoutBoard {xfetch} {notifications} audience={{ type: 'organization', id: organizationId }} />
  {/key}
</OrgPageLayout>
