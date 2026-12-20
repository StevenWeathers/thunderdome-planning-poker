<script lang="ts">
  import { onMount } from 'svelte';

  import { user } from '../../stores';
  import LL from '../../i18n/i18n-svelte';
  import EntityTile from '../../components/global/EntityTile.svelte';
  import { logoSrc } from '../../components/global/entityColor';
  import { appRoutes } from '../../config';
  import { validateUserIsRegistered } from '../../validationUtils';
  import {
    CheckSquare,
    ChevronRight,
    LayoutDashboard,
    Network,
    Package,
    RefreshCcw,
    User,
    Users,
    Vote,
  } from '@lucide/svelte';
  import ExportPeopleButton from '../../components/organization/ExportPeopleButton.svelte';
  import DirectionCard from '../../components/organization/DirectionCard.svelte';
  import DeliveryHealthCard from '../../components/organization/DeliveryHealthCard.svelte';
  import NeedsAttentionCard from '../../components/organization/NeedsAttentionCard.svelte';
  import SetupChecklistCard from '../../components/organization/SetupChecklistCard.svelte';
  import ThisWeekCard from '../../components/organization/ThisWeekCard.svelte';
  import YourPlaceCard from '../../components/organization/YourPlaceCard.svelte';
  import MetricsDisplay, { type MetricItem } from '../../components/global/MetricsDisplay.svelte';
  import { scopeApiPrefix, useScopeFeatures } from '../../components/settings/featureVisibility.svelte';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';
  import type { OrganizationMetrics } from '../../types/organization';
  import OrgPageLayout from '../../components/organization/OrgPageLayout.svelte';

  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
    organizationId: any;
  }

  let { xfetch, router, notifications, organizationId }: Props = $props();

  const orgPrefix = $derived(`/api/organizations/${organizationId}`);

  let organization = $state({
    id: '',
    name: '',
    createdDate: '',
    updateDate: '',
    subscribed: false,
  });
  let role = $state('MEMBER');
  let metrics: OrganizationMetrics | undefined = $state();

  const visible = useScopeFeatures(() => scopeApiPrefix({ organizationId }));

  $effect(() => {
    organization.id = organizationId;
  });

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

  function getMetrics() {
    xfetch(`${orgPrefix}/metrics`)
      .then(res => res.json())
      .then(function (result) {
        metrics = result.data;
      })
      .catch(function () {
        notifications.danger($LL.organizationMetricsError());
      });
  }

  // a metric is left out when its feature is disabled for the instance or hidden by the organization
  function shownMetrics(items: (Omit<MetricItem, 'key' | 'value'> & { key: keyof OrganizationMetrics; shown?: boolean })[]): MetricItem[] {
    return items
      .filter(({ shown = true }) => shown)
      .map(({ key, name, icon }) => ({ key, name, icon, value: metrics?.[key] ?? 0 }));
  }

  let totals = $derived(
    shownMetrics([
      { key: 'user_count', name: $LL.organizationMetricsPeople(), icon: User },
      { key: 'department_count', name: $LL.departments(), icon: Network },
      { key: 'team_count', name: $LL.teams(), icon: Users },
      { key: 'project_count', name: $LL.projects(), icon: Package, shown: visible('projects') },
    ]),
  );

  let recentActivity = $derived(
    shownMetrics([
      {
        key: 'recent_poker_count',
        name: $LL.organizationMetricsPokerGames(),
        icon: Vote,
        shown: visible('poker'),
      },
      {
        key: 'recent_retro_count',
        name: $LL.retros(),
        icon: RefreshCcw,
        shown: visible('retro'),
      },
      {
        key: 'recent_storyboard_count',
        name: $LL.storyboardsCount(),
        icon: LayoutDashboard,
        shown: visible('storyboard'),
      },
      { key: 'recent_team_checkin_count', name: $LL.teamCheckins(), icon: CheckSquare, shown: visible('checkin') },
    ]),
  );

  onMount(() => {
    if (!$user.id || !validateUserIsRegistered($user)) {
      router.route(appRoutes.login);
      return;
    }

    getOrganization();
    getMetrics();
  });
</script>

<svelte:head>
  <title>{$LL.organization()} {organization.name} | {$LL.appName()}</title>
</svelte:head>

<OrgPageLayout activePage="organization" {organizationId}>
  <div class="mb-4 flex flex-wrap items-center justify-between gap-4">
    <h1 class="text-3xl font-semibold font-rajdhani dark:text-white">
      <span class="uppercase">{$LL.organization()}</span>
      <ChevronRight class="w-8 h-8 inline-block" />
      <EntityTile name={organization.name} color={organization.color} logo={logoSrc(`/api/organizations/${organization.id}`, organization.logoVersion)} size="2xl" class="align-middle me-2" />{organization.name}
    </h1>
    {#if role === 'ADMIN'}
      <ExportPeopleButton {xfetch} {notifications} {organizationId} />
    {/if}
  </div>

  {#if role === 'ADMIN'}
    <SetupChecklistCard {xfetch} {notifications} {organizationId} subscribed={organization.subscribed} />
    <NeedsAttentionCard {xfetch} {notifications} {organizationId} />
  {/if}
  <YourPlaceCard {xfetch} {notifications} {organizationId} />
  <ThisWeekCard {xfetch} {notifications} {organizationId} />
  <DirectionCard {xfetch} {notifications} {organizationId} />
  <DeliveryHealthCard {xfetch} {notifications} {organizationId} />

  {#if metrics}
    <section class="mb-8" aria-labelledby="organization-totals">
      <h2 id="organization-totals" class="mb-3 text-xl font-semibold font-rajdhani uppercase dark:text-white">
        {$LL.organizationMetricsTotals()}
      </h2>
      <MetricsDisplay metrics={totals} />
    </section>

    {#if recentActivity.length}
      <section class="mb-8" aria-labelledby="organization-recent-activity">
        <h2 id="organization-recent-activity" class="mb-3 text-xl font-semibold font-rajdhani uppercase dark:text-white">
          {$LL.organizationMetricsLast30Days()}
        </h2>
        <MetricsDisplay metrics={recentActivity} />
      </section>
    {/if}
  {/if}
</OrgPageLayout>
