<script lang="ts">
  import LL from '../../i18n/i18n-svelte';
  import type { RetroTemplateColumn } from '../../types/retro';

  interface Props {
    columns?: RetroTemplateColumn[];
  }

  let { columns = [] }: Props = $props();

  const dots: Record<string, string> = {
    green: 'bg-green-500',
    red: 'bg-red-500',
    blue: 'bg-blue-500',
    yellow: 'bg-yellow-400',
    orange: 'bg-orange-500',
    teal: 'bg-teal-500',
    purple: 'bg-purple-500',
  };
</script>

{#if columns.length > 0}
  <div class="mt-2" data-testid="retro-template-preview">
    <span class="sr-only">{$LL.retroTemplateColumns()}</span>
    <ul class="flex flex-wrap gap-2">
      {#each columns as column (column.name)}
        <li
          class="inline-flex items-center gap-1 rounded-full bg-gray-200 dark:bg-gray-700 px-2 py-1 text-xs text-gray-800 dark:text-gray-200"
        >
          <span class="inline-block w-2 h-2 rounded-full {dots[column.color] ?? 'bg-gray-400'}" aria-hidden="true"></span>
          {column.label}
        </li>
      {/each}
    </ul>
  </div>
{/if}
