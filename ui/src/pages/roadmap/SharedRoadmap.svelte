<script lang="ts">
  import { onMount, tick } from 'svelte';
  import { Printer } from '@lucide/svelte';
  import HollowButton from '../../components/global/HollowButton.svelte';
  import PageLayout from '../../components/PageLayout.svelte';
  import SelectInput from '../../components/forms/SelectInput.svelte';
  import RoadmapHealthBadge from '../../components/roadmap/RoadmapHealthBadge.svelte';
  import Timeline from '../../components/timeline/Timeline.svelte';
  import { timelineZooms, type TimelineZoom } from '../../components/timeline/timelineLayout';
  import { roadmapRows } from '../../components/roadmap/roadmapScope';
  import { roadmapProgress } from '../../components/roadmap/roadmapPlan';
  import LL, { locale } from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { SharedRoadmap } from '../../types/roadmap';

  interface Props {
    xfetch: ApiClient;
    /** the share token, from the link */
    token: string;
  }

  let { xfetch, token }: Props = $props();

  let roadmap = $state<SharedRoadmap | null>(null);
  let missing = $state(false);
  let zoom = $state<TimelineZoom>('months');

  // YYYY-MM-DD in the viewer's day
  const today = new Date().toLocaleDateString('en-CA');
  const rows = $derived(roadmapRows(roadmap?.items ?? []));
  const progress = $derived(roadmapProgress(roadmap?.items ?? []));
  const zoomNames = $derived<Record<TimelineZoom, string>>({
    weeks: $LL.timelineZoomWeeks(),
    months: $LL.timelineZoomMonths(),
    quarters: $LL.timelineZoomQuarters(),
  });

  // printed at the zoom that fits the most on a page, and then back to the one it was at
  async function print() {
    const before = zoom;
    zoom = 'quarters';
    await tick();
    window.addEventListener(
      'afterprint',
      () => {
        zoom = before;
      },
      { once: true },
    );
    window.print();
  }

  onMount(() => {
    xfetch(`/api/shared/roadmaps/${encodeURIComponent(token)}`)
      .then(res => res.json())
      .then(result => {
        roadmap = result.data;
      })
      .catch(() => {
        missing = true;
      });
  });
</script>

<svelte:head>
  <title>{roadmap?.name ?? $LL.roadmaps()} | {$LL.appName()}</title>
  <meta name="robots" content="noindex" />
</svelte:head>

<PageLayout>
  <div class="container mx-auto px-4 py-4 text-gray-800 md:py-6 lg:py-8 dark:text-gray-200">
    {#if missing}
      <p class="py-8 text-center text-gray-600 dark:text-gray-400" data-testid="shared-roadmap-missing">
        {$LL.roadmapSharedNotFound()}
      </p>
    {:else if roadmap}
      <h1 class="mb-2 flex min-w-0 flex-wrap items-center gap-3 break-words font-rajdhani text-3xl font-semibold">
        {roadmap.name}
        {#if roadmap.health}
          <RoadmapHealthBadge health={roadmap.health} />
        {/if}
      </h1>
      {#if roadmap.description}
        <p class="mb-4 whitespace-pre-line break-words text-gray-600 dark:text-gray-400">{roadmap.description}</p>
      {/if}
      {#if roadmap.latestUpdate?.body}
        <p class="mb-4 whitespace-pre-line break-words" data-testid="shared-roadmap-update">
          {roadmap.latestUpdate.body}
        </p>
      {/if}

      {#if roadmap.items.length}
        {#if progress.total > 0}
          <p class="mb-1 text-sm text-gray-600 dark:text-gray-400">
            {$LL.roadmapProgressSummary({ done: progress.done, total: progress.total })}
          </p>
          <div class="mb-4 h-2 overflow-hidden rounded bg-gray-200 dark:bg-gray-700">
            <div class="h-full bg-green-500" style="width: {(progress.done / progress.total) * 100}%"></div>
          </div>
        {/if}
        <div class="mb-4 flex flex-wrap items-center gap-3 print:hidden">
          <div class="min-w-48">
            <SelectInput bind:value={zoom} aria-label={$LL.timelineZoom()}>
              {#each Object.keys(timelineZooms) as option (option)}
                <option value={option}>{zoomNames[option as TimelineZoom]}</option>
              {/each}
            </SelectInput>
          </div>
          <HollowButton onClick={print} testid="shared-roadmap-print">
            <span class="inline-flex items-center gap-1">
              <Printer class="h-4 w-4" aria-hidden="true" />
              {$LL.roadmapPrint()}
            </span>
          </HollowButton>
        </div>
        <Timeline {rows} {zoom} {today} locale={$locale} testid="shared-roadmap-timeline" />
      {:else}
        <p class="py-8 text-center text-gray-600 dark:text-gray-400">{$LL.roadmapItemsNone()}</p>
      {/if}
    {/if}
  </div>
</PageLayout>
