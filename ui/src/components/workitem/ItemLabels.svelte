<script lang="ts">
  import { labelColorClass, projectLabelColors } from './labelColors';

  interface Props {
    labels: string[];
  }

  let { labels }: Props = $props();
</script>

{#if labels.length}
  <ul class="flex flex-wrap gap-1">
    {#each labels as label (label)}
      <li
        class="rounded-full px-2 py-0.5 text-xs font-medium {labelColorClass($projectLabelColors, label)}"
        data-testid="item-label"
      >
        {label}
      </li>
    {/each}
  </ul>
{/if}
