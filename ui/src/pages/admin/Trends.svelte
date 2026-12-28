<script lang="ts">
  import { onMount } from 'svelte';

  import AdminPageLayout from '../../components/admin/AdminPageLayout.svelte';
  import TrendChart from '../../components/admin/trends/TrendChart.svelte';
  import { daysThrough, trendSeries } from '../../components/admin/trends/series';
  import { user } from '../../stores';
  import LL from '../../i18n/i18n-svelte';
  import { AppConfig, appRoutes } from '../../config';
  import { validateUserIsAdmin } from '../../validationUtils';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';
  import type { DailyStat } from '../../types/admin-trends';

  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
  }

  let { xfetch, router, notifications }: Props = $props();

  const {
    AllowGuests,
    OrganizationsEnabled,
    FeaturePoker,
    FeatureRetro,
    FeatureSprintReview,
    FeatureStoryboard,
    FeatureProject,
    FeatureWiki,
  } = AppConfig;
  const ranges = [30, 90, 365];
  // fewer days than this with anything known of them make no trend
  const fewestDays = 2;
  // read from this much before the range too: days from before recording began only have rows for what was made, so
  // it takes an earlier one to tell that quiet days at the start of the range are estimated zeros
  const lookback = 90;

  let range = $state(30);
  /** what was last read, for the days it was asked for */
  let loaded = $state<{ days: string[]; stats: DailyStat[] } | null>(null);
  let request = 0;

  let charts = $derived(
    [
      {
        id: 'signups',
        title: $LL.adminTrendsSignups(),
        series: [
          { metric: 'users_registered_new', label: $LL.adminTrendsRegistered() },
          ...(AllowGuests ? [{ metric: 'users_guest_new', label: $LL.adminTrendsGuests() }] : []),
        ],
      },
      {
        id: 'active-users',
        title: $LL.adminTrendsActiveUsers(),
        series: [
          { metric: 'active_users_1d', label: $LL.adminTrendsActive1Day() },
          { metric: 'active_users_7d', label: $LL.adminTrendsActive7Days() },
          { metric: 'active_users_30d', label: $LL.adminTrendsActive30Days() },
        ],
      },
      ...[
        { metric: 'organizations_new', title: $LL.adminTrendsNewOrganizations(), enabled: OrganizationsEnabled },
        { metric: 'teams_new', title: $LL.adminTrendsNewTeams(), enabled: true },
        { metric: 'projects_new', title: $LL.adminTrendsNewProjects(), enabled: FeatureProject },
        { metric: 'work_items_new', title: $LL.adminTrendsNewWorkItems(), enabled: FeatureProject },
        { metric: 'games_new', title: $LL.adminTrendsNewGames(), enabled: FeaturePoker },
        { metric: 'retros_new', title: $LL.adminTrendsNewRetros(), enabled: FeatureRetro },
        { metric: 'sprint_reviews_new', title: $LL.adminTrendsNewSprintReviews(), enabled: FeatureSprintReview },
        { metric: 'diagrams_new', title: $LL.adminTrendsNewDiagrams(), enabled: FeatureProject },
        { metric: 'diagrams_total', title: $LL.adminTrendsTotalDiagrams(), enabled: FeatureProject },
        { metric: 'sketchboards_new', title: $LL.adminTrendsNewSketchboards(), enabled: AppConfig.FeatureSketchboard },
        { metric: 'sketchboards_total', title: $LL.adminTrendsTotalSketchboards(), enabled: AppConfig.FeatureSketchboard },
        { metric: 'storyboards_new', title: $LL.adminTrendsNewStoryboards(), enabled: FeatureStoryboard },
        { metric: 'wiki_pages_new', title: $LL.adminTrendsNewWikiPages(), enabled: FeatureWiki },
      ]
        .filter(item => item.enabled)
        .map(({ metric, title }) => ({ id: metric, title, series: [{ metric, label: title }] })),
    ],
  );

  let points = $derived(loaded && trendSeries(loaded.days, loaded.stats));
  let tooLittle = $derived.by(() => {
    if (!loaded || !points) return false;
    const series = charts.flatMap(chart => chart.series.map(s => points!(s.metric)));

    return loaded.days.filter((_, day) => series.some(s => s[day])).length < fewestDays;
  });

  function getTrends() {
    // only the answer to the latest request is shown, as they can arrive out of order
    const asked = ++request;
    const now = new Date();
    const days = daysThrough(now, range);
    const from = daysThrough(now, range + lookback)[0];
    const metrics = charts.flatMap(chart => chart.series.map(s => s.metric));
    xfetch(`/api/admin/stats/trends?from=${from}&to=${days[days.length - 1]}&metrics=${metrics.join(',')}`)
      .then(res => res.json())
      .then(result => {
        if (asked !== request) return;
        loaded = { days, stats: result.data };
      })
      .catch(() => {
        if (asked !== request) return;
        loaded = null;
        notifications.danger($LL.adminTrendsError());
      });
  }

  function showRange(days: number) {
    range = days;
    getTrends();
  }

  onMount(() => {
    if (!$user.id) {
      router.route(appRoutes.login);
      return;
    }
    if (!validateUserIsAdmin($user)) {
      router.route(appRoutes.landing);
      return;
    }

    getTrends();
  });
</script>

<svelte:head>
  <title>{$LL.adminPageTrends()} {$LL.admin()} | {$LL.appName()}</title>
</svelte:head>

<AdminPageLayout activePage="trends">
  <div class="mb-4 flex flex-wrap items-center justify-between gap-3">
    <h1 class="font-rajdhani text-3xl font-semibold uppercase dark:text-white">{$LL.adminPageTrends()}</h1>
    <div class="flex gap-2" role="group" aria-label={$LL.adminTrendsRange()}>
      {#each ranges as days (days)}
        <button
          type="button"
          class="rounded-lg border px-3 py-1.5 text-sm font-medium {range === days
            ? 'border-blue-700 bg-blue-700 text-white dark:border-blue-600 dark:bg-blue-600'
            : 'border-gray-300 text-gray-700 hover:bg-gray-100 dark:border-gray-600 dark:text-gray-300 dark:hover:bg-gray-700'}"
          aria-pressed={range === days}
          onclick={() => showRange(days)}>{$LL.adminTrendsDays({ days })}</button
        >
      {/each}
    </div>
  </div>
  <p class="mb-4 text-sm text-gray-600 dark:text-gray-400">{$LL.adminTrendsHelp()}</p>

  {#if tooLittle}
    <p class="text-gray-600 dark:text-gray-400" data-testid="trends-empty">{$LL.adminTrendsEmpty()}</p>
  {:else if loaded && points}
    <div class="grid grid-cols-1 gap-4 xl:grid-cols-2">
      {#each charts as chart (chart.id)}
        <TrendChart
          title={chart.title}
          days={loaded.days}
          series={chart.series.map(s => ({ label: s.label, points: points!(s.metric) }))}
          testid="trend-{chart.id}"
        />
      {/each}
    </div>
  {/if}
</AdminPageLayout>
