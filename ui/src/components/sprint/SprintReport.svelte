<script lang="ts">
  import { appRoutes } from '../../config';
  import LL from '../../i18n/i18n-svelte';
  import type { SprintReportItem } from '../../types/sprint';

  interface Props {
    items: SprintReportItem[];
    projectId: string;
  }

  let { items, projectId }: Props = $props();

  const committed = $derived(items.filter(item => item.atStart));
  const done = $derived(items.filter(item => item.atEnd && item.done));
  const notDone = $derived(items.filter(item => item.atEnd && !item.done && !item.dropped));
  const dropped = $derived(items.filter(item => item.atEnd && item.dropped));
  const added = $derived(items.filter(item => item.atEnd && !item.atStart));
  const removed = $derived(items.filter(item => item.atStart && !item.atEnd));

  // points are added up as decimals, which can leave a long tail
  const total = (list: SprintReportItem[], when: 'startPoints' | 'endPoints') =>
    Math.round(list.reduce((sum, item) => sum + (item[when] ?? 0), 0) * 100) / 100;

  const figures = $derived([
    { id: 'committed', label: $LL.sprintCommitted(), count: committed.length, points: total(committed, 'startPoints') },
    { id: 'completed', label: $LL.sprintDone(), count: done.length, points: total(done, 'endPoints') },
    { id: 'added', label: $LL.sprintAdded(), count: added.length, points: total(added, 'endPoints') },
    { id: 'removed', label: $LL.sprintRemoved(), count: removed.length, points: total(removed, 'startPoints') },
  ]);

  const lists = $derived(
    [
      { id: 'done', label: $LL.sprintDone(), items: done, when: 'endPoints' as const },
      { id: 'notDone', label: $LL.sprintNotDone(), items: notDone, when: 'endPoints' as const },
      { id: 'dropped', label: $LL.sprintDropped(), items: dropped, when: 'endPoints' as const },
      { id: 'removed', label: $LL.sprintRemoved(), items: removed, when: 'startPoints' as const },
    ].filter(list => list.items.length),
  );
</script>

<dl class="mb-6 grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
  {#each figures as figure (figure.id)}
    <div class="rounded-lg bg-white p-4 shadow dark:bg-gray-800" data-testid="report-{figure.id}">
      <dt class="text-sm font-semibold uppercase text-gray-500 dark:text-gray-400">{figure.label}</dt>
      <dd class="font-rajdhani text-2xl font-semibold">{$LL.sprintItems({ count: figure.count })}</dd>
      <dd class="text-sm text-gray-600 dark:text-gray-400">{$LL.sprintPoints({ count: figure.points })}</dd>
    </div>
  {/each}
</dl>

{#each lists as list (list.id)}
  <section class="mb-4" aria-labelledby="report-{list.id}-heading" data-testid="report-list-{list.id}">
    <h2 id="report-{list.id}-heading" class="mb-2 font-rajdhani text-xl font-semibold uppercase dark:text-white">
      {list.label}
      <span class="text-gray-500 dark:text-gray-400">{list.items.length}</span>
    </h2>
    <ul class="divide-y divide-gray-200 rounded-lg bg-white shadow dark:divide-gray-700 dark:bg-gray-800">
      {#each list.items as item (item.id)}
        <li class="flex flex-wrap items-center justify-between gap-3 px-4 py-2">
          <a
            class="min-w-0 break-words font-medium text-blue-600 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-600"
            href="{appRoutes.projects}/{projectId}/items/{item.id}"
          >
            <span class="me-1 font-mono text-sm" dir="ltr">{item.itemKey}</span>
            {item.title}
          </a>
          <span class="flex items-center gap-3 text-sm text-gray-600 dark:text-gray-400">
            {#if item.atEnd && !item.atStart}
              <span class="rounded bg-amber-100 px-1.5 font-semibold text-amber-800 dark:bg-amber-900 dark:text-amber-200">
                {$LL.sprintAdded()}
              </span>
            {/if}
            {#if item[list.when] !== null}
              <span>{$LL.sprintPoints({ count: item[list.when]! })}</span>
            {/if}
          </span>
        </li>
      {/each}
    </ul>
  </section>
{/each}
