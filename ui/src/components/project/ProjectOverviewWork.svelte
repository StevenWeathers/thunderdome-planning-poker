<script lang="ts">
  import { useProjectFeatures } from './projectFeatures';
  import { onMount } from 'svelte';
  import ItemList from '../workitem/ItemList.svelte';
  import ProgressBar from '../workitem/ProgressBar.svelte';
  import { emptyLookups } from '../workitem/projectItems';
  import { formatReleaseDate } from '../release/releases';
  import { onItemsChanged } from '../workitem/itemModal';
  import { user } from '../../stores';
  import { appRoutes } from '../../config';
  import LL from '../../i18n/i18n-svelte';
  import { PL } from './projectWords';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { Sprint } from '../../types/sprint';
  import type { ItemLookups, ItemProgress, WorkItem } from '../../types/workitem';

  interface Props {
    projectId: string;
    xfetch: ApiClient;
    notifications: NotificationService;
  }

  let { projectId, xfetch, notifications }: Props = $props();

  const LIMIT = 5;
  const projectPrefix = $derived(`/api/projects/${projectId}`);

  let lookups = $state<ItemLookups>(emptyLookups());
  let summary = $state<ItemProgress | null>(null);
  let sprint = $state<Sprint | null>(null);
  let mine = $state<WorkItem[]>([]);
  let mineCount = $state(0);
  let recent = $state<WorkItem[]>([]);
  let ready = $state(false);

  // a slower, older response must not replace a newer one
  let request = 0;

  function load() {
    const current = ++request;
    const data = (path: string) => xfetch(`${projectPrefix}${path}`).then(res => res.json());
    const items = (query: Record<string, string>) =>
      data(`/items?${new URLSearchParams({ ...query, limit: String(LIMIT) })}`);

    Promise.all([
      data('/item-options'),
      data('/work-summary'),
      data('/sprints'),
      items({ assigneeId: $user.id, open: 'true' }),
      items({ sort: 'updated' }),
    ])
      .then(([options, work, sprints, assigned, changed]) => {
        if (current !== request) {
          return;
        }
        lookups = options.data;
        summary = work.data;
        sprint = sprints.data.find((entry: Sprint) => entry.state === 'active') ?? null;
        mine = assigned.data;
        mineCount = assigned.meta.count;
        recent = changed.data;
        ready = true;
      })
      .catch(() => {
        notifications.danger($LL.projectOverviewError());
      });
  }

  // work items changed in the dialog over this page
  onItemsChanged(() => {
    if (ready) {
      load();
    }
  });

  onMount(load);

  const cardClass = 'rounded-lg bg-white p-4 shadow dark:bg-gray-800';
  const headingClass = 'font-rajdhani text-2xl font-semibold uppercase dark:text-white';
  const linkClass = 'font-semibold text-blue-600 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-600';
  const emptyClass = 'py-4 text-gray-600 dark:text-gray-400';

  const featureOn = useProjectFeatures();
</script>

{#snippet changed(item: WorkItem)}
  <time class="shrink-0 text-sm text-gray-500 dark:text-gray-400" datetime={item.updatedAt}>
    {new Date(item.updatedAt).toLocaleDateString()}
  </time>
{/snippet}

{#if ready}
  <div class="mb-6 mt-4 space-y-6 text-gray-800 lg:mb-8 dark:text-gray-200">
    <div class="grid gap-6 lg:grid-cols-2">
      <section class={cardClass} aria-labelledby="overview-work" data-testid="overview-work">
        <div class="mb-3 flex flex-wrap items-baseline justify-between gap-3">
          <h2 id="overview-work" class={headingClass}>{$LL.workItems()}</h2>
          <a class={linkClass} href="{appRoutes.projects}/{projectId}/items">{$LL.projectSeeAll()}</a>
        </div>
        {#if summary}
          <ProgressBar progress={summary} />
        {/if}
      </section>

      {#if featureOn('sprints')}
      <section class={cardClass} aria-labelledby="overview-sprint" data-testid="overview-sprint">
        <div class="mb-3 flex flex-wrap items-baseline justify-between gap-3">
          <h2 id="overview-sprint" class={headingClass}>{$PL.projectActiveSprint()}</h2>
          <a class={linkClass} href="{appRoutes.projects}/{projectId}/{featureOn('backlog') ? 'backlog' : 'sprints'}">
            {featureOn('backlog') ? $LL.backlog() : $PL.projectFeatureSprints()}
          </a>
        </div>
        {#if sprint}
          <div class="mb-2 flex flex-wrap items-baseline gap-x-3">
            <a class="{linkClass} break-words" href="{appRoutes.projects}/{projectId}/sprints/{sprint.id}">
              {sprint.name}
            </a>
            {#if sprint.endDate}
              <span class="text-sm text-gray-600 dark:text-gray-400">
                {$LL.workItemEndDate()}: {formatReleaseDate(sprint.endDate)}
              </span>
            {/if}
          </div>
          {#if sprint.goal}
            <p class="mb-2 whitespace-pre-wrap break-words">{sprint.goal}</p>
          {/if}
          <ProgressBar progress={sprint.progress} />
        {:else}
          <p class="text-gray-600 dark:text-gray-400">{$PL.projectNoActiveSprint()}</p>
        {/if}
      </section>
      {/if}
    </div>

    <section class={cardClass} aria-labelledby="overview-mine" data-testid="overview-mine">
      <h2 id="overview-mine" class="{headingClass} mb-2">
        {$LL.projectMyOpenItems()}
        <span class="text-gray-500 dark:text-gray-400">{mineCount}</span>
      </h2>
      {#if mine.length}
        <ItemList items={mine} {lookups} {projectId} />
      {:else}
        <p class={emptyClass}>{$LL.projectNoOpenItems()}</p>
      {/if}
    </section>

    <section class={cardClass} aria-labelledby="overview-recent" data-testid="overview-recent">
      <h2 id="overview-recent" class="{headingClass} mb-2">{$LL.projectRecentItems()}</h2>
      {#if recent.length}
        <ItemList items={recent} {lookups} {projectId} action={changed} />
      {:else}
        <p class={emptyClass}>{$LL.workItemsNone()}</p>
      {/if}
    </section>
  </div>
{/if}
