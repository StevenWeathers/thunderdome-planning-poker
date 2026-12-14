<script lang="ts">
  import { Check, ChevronRight } from '@lucide/svelte';
  import RetroFeedbackGroup from './RetroFeedbackGroup.svelte';
  import { useViewOnly } from '../global/viewOnly';
  import LL from '../../i18n/i18n-svelte';
  import type { RetroGroup } from '../../types/retro';

  interface Props {
    // the groups with their items and votes, most votes first
    groups?: Array<RetroGroup>;
    // the group the facilitator has everyone looking at
    focusGroupId?: string;
    isFacilitator?: boolean;
    users?: any;
    columnColors?: any;
    sendSocketEvent?: any;
    // starts an action item for the group being looked at
    onAddAction?: (group: RetroGroup) => void;
  }

  let {
    groups = [] as RetroGroup[],
    focusGroupId = '',
    isFacilitator = false,
    users = [],
    columnColors = {},
    sendSocketEvent = (event: string, value: any) => {},
    onAddAction,
  }: Props = $props();

  const viewOnly = useViewOnly();

  const discussable = $derived(groups.filter(g => (g.items?.length ?? 0) > 0));
  // a participant may look at another group, until the facilitator moves on
  let lookingAt = $state<string | null>(null);
  $effect(() => {
    focusGroupId;
    lookingAt = null;
  });

  const focused = $derived(discussable.find(g => g.id === focusGroupId) ?? discussable[0]);
  const shown = $derived(discussable.find(g => g.id === lookingAt) ?? focused);
  const lookingElsewhere = $derived(!!shown && !!focused && shown.id !== focused.id);
  const nextUndiscussed = $derived.by(() => {
    const at = discussable.findIndex(g => g.id === focused?.id);
    const after = discussable.slice(at + 1).find(g => !g.discussed);

    return after ?? discussable.find(g => !g.discussed && g.id !== focused?.id);
  });

  const focusGroup = (groupId: string) => {
    sendSocketEvent('focus_group', JSON.stringify({ groupId }));
  };

  const choose = (groupId: string) => () => {
    if (isFacilitator && !viewOnly()) {
      focusGroup(groupId);
    } else {
      lookingAt = groupId;
    }
  };

  const setDiscussed = (groupId: string, discussed: boolean) => () => {
    sendSocketEvent('group_discussed', JSON.stringify({ groupId, discussed }));
  };
</script>

{#if discussable.length === 0}
  <p class="w-full text-center py-10 text-gray-600 dark:text-gray-400" data-testid="retro-discuss-empty">
    {$LL.retroDiscussNoGroups()}
  </p>
{:else}
  <div class="w-full grid grid-cols-1 lg:grid-cols-3 gap-4" data-testid="retro-discuss">
    <nav class="lg:col-span-1" aria-label={$LL.retroDiscussGroups()}>
      <h2 class="text-sm font-bold uppercase tracking-wide text-gray-600 dark:text-gray-400 mb-2">
        {$LL.retroDiscussGroups()}
      </h2>
      <ol class="space-y-2">
        {#each discussable as group (group.id)}
          <li>
            <button
              type="button"
              onclick={choose(group.id)}
              title={isFacilitator && !viewOnly() ? $LL.retroDiscussFocus() : undefined}
              aria-current={group.id === shown?.id ? 'true' : undefined}
              data-testid="retro-discuss-group"
              data-retro-discuss
              data-groupid={group.id}
              class="w-full text-start px-3 py-2 rounded-lg border-2 text-gray-900 dark:text-gray-100 flex items-center justify-between gap-2 transition-colors {group.id ===
              shown?.id
                ? 'border-blue-500 dark:border-blue-400 bg-blue-50 dark:bg-blue-900/20'
                : 'border-gray-200 dark:border-gray-700 bg-white dark:bg-gray-800 hover:border-blue-300'} {group.discussed
                ? 'opacity-70'
                : ''}"
            >
              <span class="min-w-0">
                <span class="block font-semibold truncate" dir="auto">{group.name || $LL.group()}</span>
                <span class="block text-xs text-gray-600 dark:text-gray-400">
                  {#if group.voteCount}
                    {group.voteCount === 1 ? '1 vote' : `${group.voteCount} votes`}
                  {:else}
                    {$LL.retroDiscussNoVotes()}
                  {/if}
                </span>
              </span>
              <span class="flex items-center gap-1 shrink-0">
                {#if group.id === focused?.id}
                  <span
                    class="text-xs font-semibold px-2 py-0.5 rounded-full bg-blue-600 text-white"
                    data-testid="retro-discuss-now"
                  >
                    {$LL.retroDiscussNowDiscussing()}
                  </span>
                {/if}
                {#if group.discussed}
                  <Check
                    class="w-5 h-5 text-green-600 dark:text-green-400"
                    aria-label={$LL.retroDiscussDiscussed()}
                    data-testid="retro-discuss-done"
                  />
                {/if}
              </span>
            </button>
          </li>
        {/each}
      </ol>
    </nav>

    <section class="lg:col-span-2" aria-label={$LL.retroDiscussNowDiscussing()}>
      {#if lookingElsewhere}
        <div
          class="mb-3 flex flex-wrap items-center justify-between gap-2 px-4 py-3 rounded-lg border bg-yellow-50 dark:bg-yellow-900/20 border-yellow-300 dark:border-yellow-700 text-yellow-800 dark:text-yellow-200"
          role="status"
          data-testid="retro-discuss-looking"
        >
          <span>{$LL.retroDiscussLookingAround()}</span>
          <button
            type="button"
            class="font-semibold underline text-inherit"
            onclick={() => (lookingAt = null)}
            data-testid="retro-discuss-back"
          >
            {$LL.retroDiscussBackToFocus()}
          </button>
        </div>
      {/if}

      {#if isFacilitator && !viewOnly() && focused}
        <div class="mb-3 flex flex-wrap items-center gap-2">
          <button
            type="button"
            class="px-3 py-2 rounded-lg border-2 border-green-600 text-green-700 dark:text-green-300 font-semibold hover:bg-green-50 dark:hover:bg-green-900/20"
            onclick={setDiscussed(focused.id, !focused.discussed)}
            data-testid="retro-discuss-toggle"
          >
            {focused.discussed ? $LL.retroDiscussMarkNotDiscussed() : $LL.retroDiscussMarkDiscussed()}
          </button>
          {#if nextUndiscussed}
            <button
              type="button"
              class="px-3 py-2 rounded-lg bg-blue-600 text-white font-semibold hover:bg-blue-700 inline-flex items-center gap-1"
              onclick={() => focusGroup(nextUndiscussed.id)}
              data-testid="retro-discuss-next"
            >
              {$LL.retroDiscussNextGroup()}
              <ChevronRight class="w-4 h-4 rtl:rotate-180" aria-hidden="true" />
            </button>
          {/if}
        </div>
      {/if}

      {#if shown && onAddAction && !viewOnly()}
        <div class="mb-3">
          <button
            type="button"
            class="px-3 py-2 rounded-lg border-2 border-indigo-500 dark:border-violet-400 text-indigo-700 dark:text-violet-300 font-semibold hover:bg-indigo-50 dark:hover:bg-violet-900/20"
            onclick={() => onAddAction(shown)}
            data-testid="retro-discuss-add-action"
          >
            {$LL.retroDiscussAddAction()}
          </button>
        </div>
      {/if}

      {#if shown}
        <RetroFeedbackGroup
          phase="discuss"
          group={shown}
          {users}
          {isFacilitator}
          {sendSocketEvent}
          {columnColors}
          handleVote={() => {}}
          handleVoteSubtract={() => {}}
        />
      {/if}
    </section>
  </div>
{/if}
