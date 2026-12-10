<script lang="ts">
  import { claimColor } from '../../claims.svelte';
  import LL from '../../i18n/i18n-svelte';
  import type { ItemHolder } from './itemDrags';

  interface Props {
    holder: ItemHolder;
  }

  let { holder }: Props = $props();
</script>

<!-- the row or card is positioned for this, and is inert while someone else holds the item -->
<span
  class="absolute -top-2.5 start-2 z-10 max-w-[90%] truncate rounded px-2 py-0.5 text-xs font-semibold text-white shadow"
  style:background-color={claimColor(holder.userId)}
  role="status"
  data-testid="item-dragging"
>
  {$LL.workItemDraggingBy({ names: holder.name })}
</span>
