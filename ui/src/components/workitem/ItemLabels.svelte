<script lang="ts">
  interface Props {
    labels: string[];
  }

  let { labels }: Props = $props();
</script>

{#if labels.length}
  <ul class="flex flex-wrap gap-1">
    {#each labels as label (label)}
      <li
        class="rounded-full bg-gray-200 px-2 py-0.5 text-xs font-medium text-gray-700 dark:bg-gray-600 dark:text-gray-100"
        data-testid="item-label"
      >
        {label}
      </li>
    {/each}
  </ul>
{/if}
