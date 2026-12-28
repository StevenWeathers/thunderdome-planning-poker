<script lang="ts">
  import LL, { locale } from '../../../i18n/i18n-svelte';
  import { AppConfig, appRoutes } from '../../../config';

  import type { Read, StatsOverview } from '../../../types/admin-dashboard';

  interface Props {
    overview: Read<StatsOverview>;
  }

  let { overview }: Props = $props();

  const {
    OrganizationsEnabled,
    SubscriptionsEnabled,
    FeaturePoker,
    FeatureRetro,
    FeatureSprintReview,
    FeatureStoryboard,
    FeatureProject,
    AllowGuests,
  } = AppConfig;

  const format = (count: number) => count.toLocaleString($locale);

  let active = $derived.by(() => {
    const data = overview.data;
    if (!data) return [];

    return [
      { name: $LL.battles(), enabled: FeaturePoker, ...data.active.poker },
      { name: $LL.retros(), enabled: FeatureRetro, ...data.active.retro },
      { name: $LL.sprintReviews(), enabled: FeatureSprintReview, ...data.active.sprintReview },
      { name: $LL.storyboards(), enabled: FeatureStoryboard, ...data.active.storyboard },
    ].filter(feature => feature.enabled);
  });
  let sessions = $derived(active.reduce((total, feature) => total + feature.sessions, 0));
  let people = $derived(active.reduce((total, feature) => total + feature.users, 0));

  let totals = $derived.by(() => {
    const data = overview.data;
    if (!data) return [];

    return [
      {
        key: 'registeredUserCount',
        label: $LL.registeredUsers(),
        href: appRoutes.adminUsers,
        note: AllowGuests ? $LL.dashboardGuests({ count: data.unregisteredUserCount }) : undefined,
        value: data.registeredUserCount,
      },
      {
        key: 'organizationCount',
        label: $LL.organizations(),
        href: appRoutes.adminOrganizations,
        value: data.organizationCount,
        enabled: OrganizationsEnabled,
      },
      { key: 'teamCount', label: $LL.teams(), href: appRoutes.adminTeams, value: data.teamCount },
      {
        key: 'projectCount',
        label: $LL.projects(),
        href: appRoutes.adminProjects,
        value: data.projectCount,
        enabled: FeatureProject,
      },
      {
        key: 'activeSubscriptionCount',
        label: $LL.activeSubscriptions(),
        href: appRoutes.adminSubscriptions,
        value: data.activeSubscriptionCount,
        enabled: SubscriptionsEnabled,
      },
    ].filter(total => total.enabled !== false);
  });

  const card = 'rounded-lg border border-gray-200 bg-white p-4 shadow-sm dark:border-gray-700 dark:bg-gray-800';
  const label = 'text-sm font-medium text-gray-600 dark:text-gray-400';
  const figure = 'text-3xl font-bold text-gray-900 dark:text-white';
</script>

{#if overview.failed}
  <p class="text-red-600 dark:text-red-400" role="alert">{$LL.dashboardOverviewError()}</p>
{:else if !overview.data}
  <p class="text-gray-600 dark:text-gray-400">{$LL.statisticsLoading()}</p>
{:else}
  <div class="grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-3">
    {#if active.length}
      <div class="{card} sm:col-span-2 xl:col-span-3" data-testid="headline-active">
        <h2 class={label}>{$LL.dashboardActiveNow()}</h2>
        <p class={figure}>{$LL.dashboardSessions({ count: sessions })}</p>
        <p class="text-gray-700 dark:text-gray-300">{$LL.dashboardPeople({ count: people })}</p>
        <ul class="mt-2 flex flex-wrap gap-x-6 gap-y-1 text-sm text-gray-600 dark:text-gray-400">
          {#each active as feature (feature.name)}
            <li>
              {$LL.dashboardActiveFeature({ name: feature.name, sessions: feature.sessions, users: feature.users })}
            </li>
          {/each}
        </ul>
      </div>
    {/if}

    {#each totals as total (total.key)}
      <a
        class="{card} block hover:border-blue-500 dark:hover:border-sky-400"
        href={total.href}
        data-testid="headline-{total.key}"
      >
        <span class="block {label}">{total.label}</span>
        <span class="block {figure}">{format(total.value)}</span>
        {#if total.note}
          <span class="block text-sm text-gray-600 dark:text-gray-400">{total.note}</span>
        {/if}
      </a>
    {/each}
  </div>
{/if}
