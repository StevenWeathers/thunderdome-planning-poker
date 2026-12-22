<script lang="ts">
  import { onMount, untrack } from 'svelte';
  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import { itemLookupName } from '../workitem/itemLookups';
  import LL from '../../i18n/i18n-svelte';
  import { PL } from '../project/projectWords';
  import type { ApiClient } from '../../types/apiclient';
  import type { Sprint, SprintCompletion, SprintDropItem } from '../../types/sprint';
  import type { ItemLookup } from '../../types/workitem';

  interface Props {
    xfetch: ApiClient;
    projectPrefix: string;
    sprint: Sprint;
    /** the planned sprints unfinished items can move to */
    targets: Sprint[];
    /** the project's statuses, unfinished items can be dropped into those that don't deliver */
    statuses: ItemLookup[];
    /** whether dropping the unfinished items is chosen to start with */
    dropByDefault?: boolean;
    /** whether there may be bets, which have to be seen before completing */
    pitches?: boolean;
    /** whether there is a backlog for unfinished items to go back to */
    backlogged?: boolean;
    toggleClose: () => void;
    onComplete: (completion: SprintCompletion) => void;
  }

  let { xfetch, projectPrefix, sprint, targets, statuses, dropByDefault = false, pitches = false, backlogged = true, toggleClose, onComplete }: Props =
    $props();

  const unfinishedCount = $derived(sprint.progress.toDo + sprint.progress.inProgress);
  const dropStatuses = $derived(
    statuses.filter(status => status.category === 'done' && status.notDelivered && !status.hidden),
  );
  // without a backlog, dropping work is never chosen for someone who didn't ask for it
  let unfinished = $state<SprintCompletion['unfinished'] | ''>(
    untrack(() => {
      if (dropByDefault && dropStatuses.length) {
        return 'drop';
      }
      return targets.length ? 'move' : backlogged ? 'backlog' : '';
    }),
  );
  let targetId = $state(untrack(() => targets[0]?.id ?? ''));
  let statusId = $state(
    untrack(() => (dropStatuses.find(status => status.key === 'wont-do') ?? dropStatuses[0])?.id ?? ''),
  );
  let subItems = $state(0);
  let loading = $state(false);
  let loadFailed = $state(false);
  let bets = $state<SprintDropItem[]>([]);
  // the sprint each bet is extended into by its ID, the others are dropped
  let extensions = $state<Record<string, string>>({});
  // a bet carries on only with the team that made it
  const extensionTargets = $derived(targets.filter(target => (target.teamId ?? '') === (sprint.teamId ?? '')));

  onMount(() => {
    if (!unfinishedCount) {
      return;
    }
    loading = true;
    xfetch(`${projectPrefix}/sprints/${sprint.id}/drop-preview`)
      .then(res => res.json())
      .then(result => {
        subItems = result.data?.subItems ?? 0;
        bets = result.data?.bets ?? [];
        loading = false;
      })
      .catch(() => {
        // otherwise only a help, but bets would be dropped without having been seen
        loading = false;
        loadFailed = pitches;
      });
  });

  function onSubmit(event: Event) {
    event.preventDefault();
    const choice = (unfinishedCount && unfinished) || 'backlog';
    onComplete({
      unfinished: choice,
      targetSprintId: choice === 'move' ? targetId : '',
      ...(choice === 'drop' ? { statusId } : {}),
      ...(bets.some(bet => extensions[bet.id])
        ? {
            extend: bets
              .filter(bet => extensions[bet.id])
              .map(bet => ({ itemId: bet.id, targetSprintId: extensions[bet.id] })),
          }
        : {}),
    });
  }

  const choiceClass = 'flex items-center gap-2';
</script>

<Modal closeModal={toggleClose} ariaLabel={$PL.sprintComplete()} widthClasses="md:w-1/2">
  <form onsubmit={onSubmit} class="space-y-4 text-gray-800 dark:text-gray-200">
    <p class="text-lg font-semibold">{$LL.sprintCompletePrompt({ name: sprint.name })}</p>
    {#if unfinishedCount}
      <fieldset class="space-y-2">
        <legend class="mb-2">{$LL.sprintUnfinished({ count: unfinishedCount })}</legend>
        {#if targets.length}
          <div class="flex flex-wrap items-center gap-2">
            <label class={choiceClass}>
              <input type="radio" value="move" bind:group={unfinished} />
              {$LL.releaseUnfinishedMove()}
            </label>
            <div class="min-w-48">
              <SelectInput bind:value={targetId} aria-label={$LL.releaseUnfinishedMove()}>
                {#each targets as target (target.id)}
                  <option value={target.id}>{target.name}</option>
                {/each}
              </SelectInput>
            </div>
          </div>
        {/if}
        {#if backlogged || (!targets.length && !dropStatuses.length)}
          <label class={choiceClass}>
            <input type="radio" value="backlog" bind:group={unfinished} />
            {backlogged ? $LL.sprintUnfinishedBacklog() : $PL.sprintUnfinishedLeave()}
          </label>
        {/if}
        {#if dropStatuses.length}
          <div class="flex flex-wrap items-center gap-2">
            <label class={choiceClass}>
              <input type="radio" value="drop" bind:group={unfinished} />
              {$LL.sprintUnfinishedDrop()}
            </label>
            <div class="min-w-48">
              <SelectInput bind:value={statusId} aria-label={$LL.sprintDropStatus()}>
                {#each dropStatuses as status (status.id)}
                  <option value={status.id}>{itemLookupName(status, 'statuses', $LL)}</option>
                {/each}
              </SelectInput>
            </div>
          </div>
          {#if unfinished === 'drop' && subItems}
            <p class="text-sm text-gray-600 dark:text-gray-400" data-testid="sprint-drop-sub-items">
              {$PL.sprintDropSubItems({ count: subItems })}
            </p>
          {/if}
        {/if}
      </fieldset>
    {/if}
    {#if bets.length}
      <fieldset class="space-y-2" data-testid="sprint-bets">
        <legend class="mb-2 font-semibold">{$LL.betUnfinished()}</legend>
        <p class="text-sm text-gray-600 dark:text-gray-400">{$LL.betUnfinishedHint()}</p>
        {#each bets as bet (bet.id)}
          <div class="flex flex-wrap items-center gap-2" data-testid="sprint-bet">
            <span class="min-w-0 flex-1 break-words">
              <span class="font-semibold">{bet.itemKey}</span> <bdi dir="auto">{bet.title}</bdi>
            </span>
            <div class="min-w-48">
              <SelectInput bind:value={() => extensions[bet.id] ?? '', value => (extensions[bet.id] = value)} aria-label={`${$LL.betUnfinished()}: ${bet.itemKey}`}>
                <option value="">{$LL.betDrop()}</option>
                {#each extensionTargets as target (target.id)}
                  <option value={target.id}>{$LL.betExtend({ name: target.name })}</option>
                {/each}
              </SelectInput>
            </div>
          </div>
        {/each}
      </fieldset>
    {/if}
    {#if loadFailed}
      <p class="text-sm text-red-700 dark:text-red-400" role="alert">{$LL.betLoadError()}</p>
    {/if}
    <div class="flex justify-end gap-2">
      <HollowButton onClick={toggleClose}>{$LL.cancel()}</HollowButton>
      <SolidButton type="submit" testid="sprint-complete-confirm" disabled={loading || loadFailed || (unfinishedCount > 0 && !unfinished)}>{$PL.sprintComplete()}</SolidButton>
    </div>
  </form>
</Modal>
