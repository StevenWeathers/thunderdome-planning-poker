<script lang="ts">
  import { onMount } from 'svelte';
  import { ChevronRight } from '@lucide/svelte';

  import { user } from '../../stores';
  import LL from '../../i18n/i18n-svelte';
  import { appRoutes } from '../../config';
  import { validateUserIsRegistered } from '../../validationUtils';
  import PageLayout from '../../components/PageLayout.svelte';
  import FeatureHiddenNotice from '../../components/settings/FeatureHiddenNotice.svelte';
  import { scopeApiPrefix, useScopeFeatures } from '../../components/settings/featureVisibility.svelte';
  import ShoutoutBoard from '../../components/shoutout/ShoutoutBoard.svelte';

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

  let name = $state('');

  onMount(() => {
    if (!$user.id || !validateUserIsRegistered($user)) {
      router.route(appRoutes.login);
      return;
    }

    xfetch(scopeApiPrefix({ organizationId, departmentId }))
      .then(res => res.json())
      .then(result => {
        name = result.data.department.name;
      })
      .catch(() => {
        notifications.danger($LL.departmentGetError());
      });
  });
</script>

<svelte:head>
  <title>{$LL.shoutouts()} {name} | {$LL.appName()}</title>
</svelte:head>

<PageLayout>
  {#if visible.hidden('shoutouts')}
    <FeatureHiddenNotice />
  {:else}
  <h1 class="mb-2 text-3xl font-semibold font-rajdhani dark:text-white">
    <span class="uppercase">{$LL.department()}</span>
    <ChevronRight class="w-8 h-8 inline-block rtl:rotate-180" />
    {name}
    <ChevronRight class="w-8 h-8 inline-block rtl:rotate-180" />
    {$LL.shoutouts()}
  </h1>

  {#key departmentId}
    <ShoutoutBoard {xfetch} {notifications} audience={{ type: 'department', id: departmentId }} />
  {/key}
  {/if}
</PageLayout>
