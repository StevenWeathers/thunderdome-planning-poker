<script lang="ts">
  import { Archive, ArrowRightLeft, CircleCheck, CircleDashed, Trash, Vote, X } from '@lucide/svelte';
  import LL from '../../i18n/i18n-svelte';
  import DeleteConfirmation from '../global/DeleteConfirmation.svelte';
  import TransferStories from './TransferStories.svelte';
  import { useBoardView } from './boardView.svelte';
  import { UNSCHEDULED } from './releases';
  import { useSendToPoker } from './sendToPoker';
  import type { ColorLegend, StoryboardRelease } from '../../types/storyboard';

  interface Props {
    colorLegend: ColorLegend[];
    releases: StoryboardRelease[];
    /** the stories that can be selected, those the filter lets through */
    visibleIds: string[];
    sendSocketEvent: (event: string, data: string) => void;
    /** copying and moving stories to another storyboard is offered to facilitators, with these to do it */
    storyboardId?: string;
    xfetch?: any;
    notifications?: any;
    canTransfer?: boolean;
  }

  let {
    colorLegend,
    releases,
    visibleIds,
    sendSocketEvent,
    storyboardId = '',
    xfetch = undefined,
    notifications = undefined,
    canTransfer = false,
  }: Props = $props();

  const view = useBoardView();
  const sendToPoker = useSendToPoker();

  let confirmDelete = $state(false);
  let showTransfer = $state(false);

  // drop ids of stories that others have since deleted
  const selectedIds = $derived(view.selected.filter(id => visibleIds.includes(id)));
  const none = $derived(selectedIds.length === 0);

  const apply = (change: object) => {
    if (selectedIds.length > 0) {
      sendSocketEvent('bulk_update_stories', JSON.stringify({ storyIds: selectedIds, ...change }));
    }
  };

  // the choice is applied as it is made, and the select returns to its prompt for the next change
  const onChoose = (change: (value: string) => object) => (e: Event) => {
    const select = e.currentTarget as HTMLSelectElement;
    if (select.value !== '') {
      apply(change(select.value));
    }
    select.value = '';
  };

  const handleArchive = () => {
    sendSocketEvent('archive_stories', JSON.stringify({ storyIds: selectedIds }));
    view.stopSelecting();
  };

  const handleDelete = () => {
    sendSocketEvent('delete_stories', JSON.stringify({ storyIds: selectedIds }));
    confirmDelete = false;
    view.stopSelecting();
  };

  function handleKeydown(e: KeyboardEvent) {
    // while the confirmation is open, Escape belongs to the modal
    if (e.key === 'Escape' && !confirmDelete && !showTransfer) {
      view.stopSelecting();
    }
  }

  const selectClasses =
    'rounded border border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-900 text-gray-800 dark:text-gray-200 text-sm py-1 px-2 disabled:opacity-50';
  const buttonClasses =
    'inline-flex items-center gap-1 rounded-lg border border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-700 px-3 py-1.5 text-sm font-semibold text-gray-800 dark:text-gray-100 hover:bg-gray-100 dark:hover:bg-gray-600 disabled:opacity-50 disabled:cursor-not-allowed';
</script>

<svelte:window onkeydown={handleKeydown} />

<div
  class="fixed bottom-0 inset-x-0 z-30 px-6 py-3 flex flex-wrap items-center gap-3 border-t-2 border-indigo-500 dark:border-yellow-400 bg-white dark:bg-gray-800 shadow-lg"
  role="region"
  aria-label={$LL.storyboardBulkActions()}
  data-testid="bulk-bar"
>
  <span class="font-bold text-gray-900 dark:text-gray-100" aria-live="polite" data-testid="bulk-count">
    {$LL.storyboardSelectedCount({ count: selectedIds.length })}
  </span>
  {#if none}
    <span class="text-sm text-gray-600 dark:text-gray-400">{$LL.storyboardBulkHint()}</span>
  {/if}
  <button
    type="button"
    class={buttonClasses}
    onclick={() => view.selectStories(visibleIds)}
    disabled={visibleIds.length === 0}
    data-testid="bulk-select-all"
  >
    {$LL.storyboardSelectAll()}
  </button>

  <label class="flex items-center gap-1 text-sm text-gray-700 dark:text-gray-300">
    {$LL.storyboardStoryColor()}
    <select
      class={selectClasses}
      disabled={none}
      value=""
      onchange={onChoose(color => ({ color }))}
      data-testid="bulk-color"
    >
      <option value="">{$LL.storyboardBulkChoose()}</option>
      {#each colorLegend as color (color.color)}
        <option value={color.color}>{color.legend ? `${color.color} - ${color.legend}` : color.color}</option>
      {/each}
    </select>
  </label>

  <label class="flex items-center gap-1 text-sm text-gray-700 dark:text-gray-300">
    {$LL.storyboardStoryStatus()}
    <select
      class={selectClasses}
      disabled={none}
      value=""
      onchange={onChoose(status => ({ status }))}
      data-testid="bulk-status"
    >
      <option value="">{$LL.storyboardBulkChoose()}</option>
      <option value="todo">{$LL.workItemStatusToDo()}</option>
      <option value="in_progress">{$LL.workItemStatusInProgress()}</option>
      <option value="done">{$LL.workItemStatusDone()}</option>
    </select>
  </label>

  {#if releases.length > 0}
    <label class="flex items-center gap-1 text-sm text-gray-700 dark:text-gray-300">
      {$LL.storyboardStoryRelease()}
      <select
        class={selectClasses}
        disabled={none}
        value=""
        onchange={onChoose(release => ({ releaseId: release === UNSCHEDULED ? '' : release }))}
        data-testid="bulk-release"
      >
        <option value="">{$LL.storyboardBulkChoose()}</option>
        <option value={UNSCHEDULED}>{$LL.storyboardReleaseUnscheduled()}</option>
        {#each releases as release (release.id)}
          <option value={release.id}>{release.name}</option>
        {/each}
      </select>
    </label>
  {/if}

  {#if sendToPoker()}
    <button
      type="button"
      class={buttonClasses}
      disabled={none}
      onclick={() => sendToPoker()?.($LL.storyboardSendToPokerSelected(), selectedIds)}
      data-testid="bulk-send-to-poker"
    >
      <Vote class="h-4 w-4" aria-hidden="true" />
      {$LL.storyboardSendToPoker()}
    </button>
  {/if}

  <button
    type="button"
    class={buttonClasses}
    disabled={none}
    onclick={() => apply({ status: 'done' })}
    data-testid="bulk-close"
  >
    <CircleCheck class="w-4 h-4" />{$LL.storyboardBulkClose()}
  </button>
  <button
    type="button"
    class={buttonClasses}
    disabled={none}
    onclick={() => apply({ status: 'todo' })}
    data-testid="bulk-reopen"
  >
    <CircleDashed class="w-4 h-4" />{$LL.storyboardBulkReopen()}
  </button>
  <button
    type="button"
    class={buttonClasses}
    disabled={none}
    onclick={handleArchive}
    data-testid="bulk-archive"
  >
    <Archive class="w-4 h-4" />{$LL.storyboardArchiveSelected()}
  </button>
  {#if canTransfer && xfetch}
    <button
      type="button"
      class={buttonClasses}
      disabled={none}
      onclick={() => (showTransfer = true)}
      data-testid="bulk-transfer"
    >
      <ArrowRightLeft class="w-4 h-4" />{$LL.storyboardTransferOpen()}
    </button>
  {/if}
  <button
    type="button"
    class="inline-flex items-center gap-1 rounded-lg px-3 py-1.5 text-sm font-semibold text-white bg-red-600 hover:bg-red-700 dark:bg-red-500 dark:hover:bg-red-600 disabled:opacity-50 disabled:cursor-not-allowed"
    disabled={none}
    onclick={() => (confirmDelete = true)}
    data-testid="bulk-delete"
  >
    <Trash class="w-4 h-4" />{$LL.storyboardDeleteSelected({ count: selectedIds.length })}
  </button>

  <button type="button" class="{buttonClasses} ms-auto" onclick={() => view.stopSelecting()} data-testid="bulk-done">
    <X class="w-4 h-4" />{$LL.cancel()}
  </button>
</div>

{#if showTransfer && selectedIds.length > 0}
  <TransferStories
    {storyboardId}
    storyIds={selectedIds}
    {xfetch}
    {notifications}
    closeModal={() => (showTransfer = false)}
    onTransferred={() => view.stopSelecting()}
  />
{/if}

{#if confirmDelete && selectedIds.length > 0}
  <DeleteConfirmation
    toggleDelete={() => (confirmDelete = false)}
    {handleDelete}
    confirmText={$LL.storyboardDeleteStoriesConfirm({ count: selectedIds.length })}
    confirmBtnText={$LL.storyboardDeleteStories()}
  />
{/if}
