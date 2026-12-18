<script lang="ts">
  import { onMount } from 'svelte';
  import { ChevronRight } from '@lucide/svelte';

  import { user } from '../stores';
  import LL from '../i18n/i18n-svelte';
  import { appRoutes } from '../config';
  import { validateUserIsRegistered } from '../validationUtils';
  import PageLayout from '../components/PageLayout.svelte';
  import OrgPageLayout from '../components/organization/OrgPageLayout.svelte';
  import TeamPageLayout from '../components/team/TeamPageLayout.svelte';
  import FeatureHiddenNotice from '../components/settings/FeatureHiddenNotice.svelte';
  import { scopeApiPrefix, useScopeFeatures } from '../components/settings/featureVisibility.svelte';
  import ReviewCycles from '../components/reviewCycle/ReviewCycles.svelte';

  import type { NotificationService } from '../types/notifications';
  import type { ApiClient } from '../types/apiclient';

  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
    organizationId?: string;
    departmentId?: string;
    teamId?: string;
  }

  let { xfetch, router, notifications, organizationId, departmentId, teamId }: Props = $props();

  const prefix = $derived(scopeApiPrefix({ organizationId, departmentId, teamId }));
  const visible = useScopeFeatures(() => prefix);

  let name = $state('');
  let subscribed = $state(false);
  let loaded = $state(false);

  onMount(() => {
    if (!$user.id || !validateUserIsRegistered($user)) {
      router.route(appRoutes.login);
      return;
    }

    xfetch(prefix)
      .then(res => res.json())
      .then(result => {
        const scope = teamId ? result.data.team : departmentId ? result.data.department : result.data.organization;
        name = scope.name;
        subscribed = !!(scope.subscribed || result.data.organization?.subscribed);
        loaded = true;
      })
      .catch(() => {
        notifications.danger($LL.reviewCyclesLoadError());
      });
  });
</script>

<svelte:head>
  <title>{$LL.reviewCycles()} {name} | {$LL.appName()}</title>
</svelte:head>

{#snippet body()}
  <h1 class="mb-2 text-3xl font-semibold font-rajdhani dark:text-white">
    <span class="uppercase">{teamId ? $LL.team() : departmentId ? $LL.department() : $LL.organization()}</span>
    <ChevronRight class="w-8 h-8 inline-block rtl:rotate-180" />
    {name}
    <ChevronRight class="w-8 h-8 inline-block rtl:rotate-180" />
    {$LL.reviewCycles()}
  </h1>

  {#if loaded}
    {#key prefix}
      <ReviewCycles
        {xfetch}
        {notifications}
        apiPrefix={prefix}
        scope={teamId ? 'team' : departmentId ? 'department' : 'organization'}
        {subscribed}
      />
    {/key}
  {/if}
{/snippet}

{#if teamId}
  <TeamPageLayout activePage="ReviewCycles" {teamId} {organizationId} {departmentId}>
    {@render body()}
  </TeamPageLayout>
{:else if departmentId}
  <PageLayout>
    {#if visible.hidden('reviews')}
      <FeatureHiddenNotice />
    {:else}
      {@render body()}
    {/if}
  </PageLayout>
{:else}
  <OrgPageLayout activePage="ReviewCycles" organizationId={organizationId!}>
    {@render body()}
  </OrgPageLayout>
{/if}
