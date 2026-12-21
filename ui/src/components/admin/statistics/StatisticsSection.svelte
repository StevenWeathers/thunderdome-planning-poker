<script lang="ts">
  import { onMount } from 'svelte';
  import { ChevronDown } from '@lucide/svelte';
  import LL, { locale } from '../../../i18n/i18n-svelte';
  import { formatFileSize } from '../../workitem/fileSize';
  import HollowButton from '../../global/HollowButton.svelte';

  import type { StatGroup, StatSection, StatsArea } from '../../../types/admin-stats';
  import type { ApiClient } from '../../../types/apiclient';

  interface Props {
    section: StatSection;
    xfetch: ApiClient;
    startOpen?: boolean;
  }

  let { section, xfetch, startOpen = false }: Props = $props();

  let open = $state(false);
  let data: StatsArea | null = $state(null);
  let failed = $state(false);
  let reading = false;

  let panelId = $derived(`statistics-${section.area}`);
  let groups = $derived(section.groups.filter(group => group.enabled !== false));

  function tiles(group: StatGroup, area: StatsArea) {
    const stats = group.stats
      .filter(stat => stat.enabled !== false)
      .map(stat => ({
        key: stat.key,
        label: stat.label,
        value: stat.bytes
          ? formatFileSize(area.counts[stat.key] ?? 0, $locale)
          : (area.counts[stat.key] ?? 0).toLocaleString($locale),
      }));
    const { breakdown } = group;
    const split = Object.entries((breakdown && area.breakdowns[breakdown.key]) ?? {}).map(([name, count]) => ({
      key: `${breakdown!.key}-${name}`,
      label: breakdown!.names?.[name] ?? name,
      value: count.toLocaleString($locale),
    }));

    return [...stats, ...split];
  }

  function read() {
    if (reading) return;
    reading = true;
    failed = false;
    xfetch(`/api/admin/stats/${section.area}`)
      .then(res => res.json())
      .then(result => {
        data = result.data;
      })
      .catch(() => {
        failed = true;
      })
      .finally(() => {
        reading = false;
      });
  }

  function toggle() {
    open = !open;
    // read the first time it is opened, and again after a failure
    if (open && !data) read();
  }

  onMount(() => {
    if (startOpen) toggle();
  });
</script>

<section class="mb-4 rounded-lg border border-gray-200 bg-white shadow-sm dark:border-gray-700 dark:bg-gray-800">
  <h2>
    <button
      type="button"
      class="flex w-full items-center justify-between gap-3 p-4 text-start font-rajdhani text-xl font-semibold uppercase dark:text-white"
      aria-expanded={open}
      aria-controls={panelId}
      onclick={toggle}
    >
      {section.title}
      <ChevronDown class="h-5 w-5 shrink-0 transition-transform {open ? 'rotate-180' : ''}" aria-hidden="true" />
    </button>
  </h2>

  <div id={panelId} class="px-4 pb-4" hidden={!open}>
    {#if failed}
      <p class="mb-2 text-red-600 dark:text-red-400" role="alert">{$LL.statisticsError()}</p>
      <HollowButton color="blue" onClick={read}>{$LL.statisticsRetry()}</HollowButton>
    {:else if !data}
      <p class="text-gray-600 dark:text-gray-400">{$LL.statisticsLoading()}</p>
    {:else}
      {#each groups as group (group.title ?? '')}
        {#if group.title}
          <h3 class="mb-2 mt-4 text-sm font-semibold uppercase text-gray-600 dark:text-gray-400">{group.title}</h3>
        {/if}
        <dl class="grid grid-cols-2 gap-3 md:grid-cols-3 xl:grid-cols-5">
          {#each tiles(group, data) as tile (tile.key)}
            <div class="rounded-lg bg-gray-50 p-3 dark:bg-gray-700" data-testid="stat-{tile.key}">
              <dt class="text-xs font-medium text-gray-600 dark:text-gray-300">{tile.label}</dt>
              <dd class="text-2xl font-bold text-gray-900 dark:text-white">{tile.value}</dd>
            </div>
          {/each}
        </dl>
      {/each}
    {/if}
  </div>
</section>
