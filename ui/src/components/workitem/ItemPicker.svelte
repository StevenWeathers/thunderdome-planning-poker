<script lang="ts">
  import LL from '../../i18n/i18n-svelte';
  import type { WorkItem } from '../../types/workitem';

  interface Props {
    items: WorkItem[];
    /** the IDs chosen, which may include items not listed at the moment */
    selected: string[];
    /** the most that can be chosen */
    max: number;
    onChange: (selected: string[]) => void;
  }

  let { items, selected, max, onChange }: Props = $props();

  const full = $derived(selected.length >= max);

  function toggle(id: string, checked: boolean) {
    onChange(checked ? [...selected, id] : selected.filter(other => other !== id));
  }

  // as many as there is room for, keeping what was chosen before
  function selectAll() {
    const added = items.map(item => item.id).filter(id => !selected.includes(id));
    onChange([...selected, ...added.slice(0, Math.max(max - selected.length, 0))]);
  }

  const buttonClass = 'text-blue-600 hover:underline dark:text-sky-400';
</script>

<div class="text-gray-800 dark:text-gray-200">
  <div class="mb-1 flex flex-wrap items-center justify-between gap-2 text-sm">
    <span role="status">{$LL.workItemsSelected({ count: selected.length })}</span>
    <span class="flex gap-3">
      <button type="button" class={buttonClass} onclick={selectAll}>{$LL.workItemsSelectAll()}</button>
      <button type="button" class={buttonClass} onclick={() => onChange([])}>{$LL.workItemsSelectNone()}</button>
    </span>
  </div>
  <ul
    class="max-h-60 divide-y divide-gray-200 overflow-y-auto rounded-lg border border-gray-300 dark:divide-gray-700 dark:border-gray-600"
    data-testid="item-picker"
  >
    {#each items as item (item.id)}
      <li>
        <label class="flex cursor-pointer items-start gap-3 px-3 py-2">
          <input
            type="checkbox"
            class="mt-1 h-4 w-4 shrink-0"
            checked={selected.includes(item.id)}
            disabled={full && !selected.includes(item.id)}
            onchange={event => toggle(item.id, event.currentTarget.checked)}
          />
          <span class="min-w-0 flex-1 break-words">
            <span class="me-1 font-mono text-sm" dir="ltr">{item.itemKey}</span>
            {item.title}
          </span>
          {#if item.storyPoints}
            <span class="shrink-0 text-sm text-gray-600 dark:text-gray-400">
              {$LL.workItemStoryPoints()}: {item.storyPoints}
            </span>
          {/if}
        </label>
      </li>
    {/each}
  </ul>
  {#if full}
    <p class="mt-1 text-sm text-amber-700 dark:text-amber-300">{$LL.gameItemsLimit({ count: max })}</p>
  {/if}
</div>
