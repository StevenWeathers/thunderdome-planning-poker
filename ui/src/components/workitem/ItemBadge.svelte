<script lang="ts">
  import LL from '../../i18n/i18n-svelte';
  import { itemColorClasses, itemLookupName } from './itemLookups';
  import type { ItemLookup, ItemLookupKind } from '../../types/workitem';

  interface Props {
    entry: ItemLookup | undefined;
    kind: ItemLookupKind;
  }

  let { entry, kind }: Props = $props();
</script>

{#if entry}
  <span class="inline-flex items-center gap-1.5 whitespace-nowrap">
    <span
      class="inline-block h-2.5 w-2.5 shrink-0 rounded-full {itemColorClasses[entry.color] ?? 'bg-gray-400'}"
      aria-hidden="true"
    ></span>
    {itemLookupName(entry, kind, $LL)}
  </span>
{/if}
