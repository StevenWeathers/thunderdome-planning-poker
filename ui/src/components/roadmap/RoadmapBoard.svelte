<script lang="ts">
  import { Lock } from '@lucide/svelte';
  import LL from '../../i18n/i18n-svelte';
  import { roadmapBuckets, roadmapBucketOf, type RoadmapBucket } from './roadmapView';
  import { roadmapItemHref } from './roadmapScope';

  import type { RoadmapItem } from '../../types/roadmap';

  interface Props {
    items: RoadmapItem[];
    /** YYYY-MM-DD */
    today: string;
  }

  let { items, today }: Props = $props();

  const names = $derived<Record<RoadmapBucket, string>>({
    now: $LL.roadmapBucketNow(),
    next: $LL.roadmapBucketNext(),
    later: $LL.roadmapBucketLater(),
    done: $LL.roadmapBucketDone(),
  });
  const columns = $derived(
    roadmapBuckets.map(bucket => ({
      bucket,
      items: items.filter(item => roadmapBucketOf(item, today) === bucket),
    })),
  );
</script>

<div class="grid gap-4 md:grid-cols-2 xl:grid-cols-4" data-testid="roadmap-board">
  {#each columns as column (column.bucket)}
    <section
      class="rounded-lg bg-gray-100 p-3 dark:bg-gray-900"
      aria-label={names[column.bucket]}
      data-testid="roadmap-board-{column.bucket}"
    >
      <h3 class="mb-2 flex justify-between font-semibold dark:text-gray-200">
        {names[column.bucket]}
        <span class="text-sm font-normal text-gray-600 dark:text-gray-400">{column.items.length}</span>
      </h3>
      <ul class="space-y-2">
        {#each column.items as item (item.id)}
          <li class="rounded bg-white p-3 shadow dark:bg-gray-800" data-testid="roadmap-board-card">
            <p class="break-words">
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
            </p>
            <p class="mt-1 flex items-center gap-1 text-sm text-gray-600 dark:text-gray-400">
              {#if item.restricted}
                <Lock class="h-4 w-4" />
                {$LL.roadmapRestricted()}
              {:else}
                {item.projectName}
              {/if}
            </p>
          </li>
        {/each}
      </ul>
    </section>
  {/each}
</div>
