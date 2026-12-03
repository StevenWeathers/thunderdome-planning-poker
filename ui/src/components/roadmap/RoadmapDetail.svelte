<script lang="ts">
  import { onMount } from 'svelte';
  import { Lock, X } from '@lucide/svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import Timeline from '../timeline/Timeline.svelte';
  import AddRoadmapItems from './AddRoadmapItems.svelte';
  import { timelineZooms, type TimelineZoom } from '../timeline/timelineLayout';
  import { roadmapItemHref, roadmapRows } from './roadmapScope';
  import LL, { locale } from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { Roadmap, RoadmapItem } from '../../types/roadmap';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    /** the API path of the owner of the roadmaps */
    apiPrefix: string;
    roadmapId: string;
    /** may add and remove what is on the roadmap */
    canManage: boolean;
    /** told the roadmap's name once it is loaded, for the page's heading */
    onLoaded?: (roadmap: Roadmap) => void;
  }

  let { xfetch, notifications, apiPrefix, roadmapId, canManage, onLoaded }: Props = $props();

  const roadmapPrefix = $derived(`${apiPrefix}/roadmaps/${roadmapId}`);

  let roadmap = $state<Roadmap | null>(null);
  let items = $state<RoadmapItem[]>([]);
  let zoom = $state<TimelineZoom>('months');
  let ready = $state(false);
  let showAdd = $state(false);

  // YYYY-MM-DD in the viewer's day
  const today = new Date().toLocaleDateString('en-CA');
  const rows = $derived(roadmapRows(items));
  const zoomNames = $derived<Record<TimelineZoom, string>>({
    weeks: $LL.timelineZoomWeeks(),
    months: $LL.timelineZoomMonths(),
    quarters: $LL.timelineZoomQuarters(),
  });
  const dates = (item: RoadmapItem) => [item.startDate, item.endDate].filter(Boolean).join(' – ');

  function load() {
    Promise.all([
      xfetch(roadmapPrefix).then(res => res.json()),
      xfetch(`${roadmapPrefix}/items`).then(res => res.json()),
    ])
      .then(([found, list]) => {
        roadmap = found.data;
        items = list.data;
        ready = true;
        onLoaded?.(found.data);
      })
      .catch(() => {
        notifications.danger($LL.roadmapError());
      });
  }

  function remove(item: RoadmapItem) {
    xfetch(`${roadmapPrefix}/items/${item.id}`, { method: 'DELETE' })
      .then(() => {
        notifications.success($LL.roadmapItemRemoved());
        load();
      })
      .catch(() => {
        notifications.danger($LL.roadmapItemRemoveError());
      });
  }

  onMount(load);
</script>

<div class="text-gray-800 dark:text-gray-200">
  {#if ready && roadmap}
    {#if roadmap.description}
      <p class="mb-4 whitespace-pre-line break-words text-gray-600 dark:text-gray-400">{roadmap.description}</p>
    {/if}

    <div class="mb-4 flex flex-wrap items-center justify-between gap-3">
      <div class="min-w-48">
        <SelectInput bind:value={zoom} aria-label={$LL.timelineZoom()}>
          {#each Object.keys(timelineZooms) as option (option)}
            <option value={option}>{zoomNames[option as TimelineZoom]}</option>
          {/each}
        </SelectInput>
      </div>
      {#if canManage}
        <SolidButton onClick={() => (showAdd = true)} testid="roadmap-add-items">{$LL.roadmapAddItems()}</SolidButton>
      {/if}
    </div>

    {#if items.length === 0}
      <p class="py-8 text-center text-gray-600 dark:text-gray-400" data-testid="roadmap-items-none">
        {$LL.roadmapItemsNone()}
      </p>
    {:else}
      <section class="mb-8">
        <Timeline {rows} {zoom} {today} locale={$locale} testid="roadmap-timeline" />
      </section>

      <ul class="space-y-2" data-testid="roadmap-items">
        {#each items as item (item.id)}
          <li
            class="flex flex-wrap items-center justify-between gap-2 rounded-lg bg-white px-4 py-3 shadow dark:bg-gray-800"
            data-testid="roadmap-item"
          >
            <span class="min-w-0 break-words">
              {#if item.kind === 'release'}
                <span
                  class="me-1 rounded bg-violet-100 px-1.5 text-xs font-semibold text-violet-800 dark:bg-violet-900 dark:text-violet-200"
                >
                  {$LL.roadmapKindRelease()}
                </span>
              {:else}
                <span class="me-1 font-mono text-sm" dir="ltr">{item.itemKey}</span>
              {/if}
              {#if roadmapItemHref(item)}
                <a
                  class="text-blue-600 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-600"
                  href={roadmapItemHref(item)}
                >
                  {item.title}
                </a>
              {:else}
                {item.title}
              {/if}
            </span>
            <span class="flex items-center gap-3 text-sm text-gray-600 dark:text-gray-400">
              {#if item.restricted}
                <span class="flex items-center gap-1" data-testid="roadmap-item-restricted">
                  <Lock class="h-4 w-4" />
                  {$LL.roadmapRestricted()}
                </span>
              {:else}
                {item.projectName}
              {/if}
              {#if dates(item)}
                <span>{dates(item)}</span>
              {/if}
              {#if canManage}
                <button
                  type="button"
                  class="hover:text-red-600"
                  aria-label={$LL.roadmapItemRemove({ name: item.title })}
                  onclick={() => remove(item)}
                  data-testid="roadmap-item-remove"
                >
                  <X class="h-4 w-4" />
                </button>
              {/if}
            </span>
          </li>
        {/each}
      </ul>
    {/if}
  {/if}

  {#if showAdd}
    <AddRoadmapItems
      {roadmapPrefix}
      toggleClose={() => (showAdd = false)}
      handleAdded={() => {
        showAdd = false;
        load();
      }}
      {xfetch}
      {notifications}
    />
  {/if}
</div>
