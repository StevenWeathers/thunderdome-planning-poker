<script lang="ts">
  import { CalendarDays, MessageSquareMore, Layers } from '@lucide/svelte';
  import LL from '../../i18n/i18n-svelte';
  import { formatDueDate, isOverdue } from './actionDueDate';
  import type { RetroAction } from '../../types/retro';

  interface Props {
    action: RetroAction;
    // opens the action item's comments, left out where they can't be
    onComments?: () => void;
  }

  let { action, onComments }: Props = $props();

  const overdue = $derived(isOverdue(action.dueDate, action.completed));
  // a group nobody has named is shown as it is everywhere else
  const groupLabel = $derived(action.groupName || $LL.group());
  const commentCount = $derived(action.comments?.length ?? 0);
</script>

{#if action.dueDate || action.groupId || action.groupName || onComments}
  <div class="mt-1 flex flex-wrap items-center gap-x-3 gap-y-1 text-sm text-gray-600 dark:text-gray-400">
    {#if action.dueDate}
      <span
        class="inline-flex items-center gap-1 {overdue ? 'font-semibold text-red-600 dark:text-red-400' : ''}"
        data-testid="action-due-date"
      >
        <CalendarDays class="w-4 h-4" aria-hidden="true" />
        {$LL.retroActionDueOn({ date: formatDueDate(action.dueDate) })}
        {#if overdue}
          <span class="uppercase tracking-wide">{$LL.retroActionOverdue()}</span>
        {/if}
      </span>
    {/if}
    {#if action.groupId || action.groupName}
      <span class="inline-flex items-center gap-1 min-w-0" data-testid="action-group">
        <Layers class="w-4 h-4 shrink-0" aria-hidden="true" />
        <span class="sr-only">{$LL.retroActionFromGroup()}:</span>
        <span class="truncate max-w-[12rem]" title={groupLabel}>{groupLabel}</span>
      </span>
    {/if}
    {#if onComments}
      <button
        type="button"
        class="inline-flex items-center gap-1 text-blue-600 hover:text-blue-800 hover:underline dark:text-sky-400 dark:hover:text-sky-300"
        aria-label="{$LL.actionComments()} ({commentCount})"
        data-testid="action-comments"
        onclick={onComments}
      >
        <MessageSquareMore class="w-4 h-4" aria-hidden="true" />
        {commentCount}
      </button>
    {/if}
  </div>
{/if}
