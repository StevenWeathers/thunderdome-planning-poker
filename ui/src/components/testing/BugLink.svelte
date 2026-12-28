<script lang="ts">
  import { openItem } from '../workitem/itemModal';
  import { appRoutes } from '../../config';
  import type { TestLinkedItem } from '../../types/testing';

  interface Props {
    projectId: string;
    item: TestLinkedItem;
  }

  let { projectId, item }: Props = $props();
</script>

<!-- opens the item over the page, so that a run isn't left to read a bug -->
<a
  class="min-w-0 break-words text-blue-600 hover:underline dark:text-sky-400"
  href="{appRoutes.projects}/{projectId}/items/{item.id}"
  onclick={event => {
    event.preventDefault();
    event.stopPropagation();
    openItem({ projectId, itemId: item.id });
  }}
>
  <span class="me-1 font-mono text-sm" dir="ltr">{item.itemKey}</span>
  {item.title}
</a>
