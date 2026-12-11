<script lang="ts">
  import LL from '../../i18n/i18n-svelte';

  interface Props {
    /** the person's ID, without one the filter for their items is not offered */
    userId: string;
    mine: boolean;
    flagged: boolean;
    unassigned: boolean;
    blocked: boolean;
    older: boolean;
    onToggle: (name: 'mine' | 'flagged' | 'unassigned' | 'blocked' | 'older') => void;
  }

  let { userId, mine, flagged, unassigned, blocked, older, onToggle }: Props = $props();

  const filters = $derived(
    [
      { name: 'mine' as const, label: $LL.workItemQuickMine(), on: mine, show: !!userId },
      { name: 'unassigned' as const, label: $LL.workItemQuickUnassigned(), on: unassigned, show: true },
      { name: 'blocked' as const, label: $LL.workItemQuickBlocked(), on: blocked, show: true },
      { name: 'flagged' as const, label: $LL.workItemQuickFlagged(), on: flagged, show: true },
      { name: 'older' as const, label: $LL.workItemQuickOlderDone(), on: older, show: true },
    ].filter(filter => filter.show),
  );
</script>

<div class="flex flex-wrap items-center gap-2" role="group" aria-label={$LL.workItemQuickFilters()}>
  {#each filters as filter (filter.name)}
    <button
      type="button"
      class="rounded-full border px-3 py-1 text-sm focus-visible:outline focus-visible:outline-2 focus-visible:outline-indigo-500 {filter.on
        ? 'border-indigo-600 bg-indigo-600 text-white'
        : 'border-gray-300 bg-white text-gray-700 hover:bg-gray-100 dark:border-gray-600 dark:bg-gray-800 dark:text-gray-200 dark:hover:bg-gray-700'}"
      aria-pressed={filter.on}
      data-testid="quick-filter-{filter.name}"
      onclick={() => onToggle(filter.name)}
    >
      {filter.label}
    </button>
  {/each}
</div>
