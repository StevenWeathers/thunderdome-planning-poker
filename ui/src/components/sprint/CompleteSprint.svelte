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
  import type { Sprint, SprintCompletion } from '../../types/sprint';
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
    toggleClose: () => void;
    onComplete: (completion: SprintCompletion) => void;
  }

  let { xfetch, projectPrefix, sprint, targets, statuses, dropByDefault = false, toggleClose, onComplete }: Props =
    $props();

  const unfinishedCount = $derived(sprint.progress.toDo + sprint.progress.inProgress);
  const dropStatuses = $derived(
    statuses.filter(status => status.category === 'done' && status.notDelivered && !status.hidden),
  );
  let unfinished = $state<SprintCompletion['unfinished']>(
    untrack(() => (dropByDefault && dropStatuses.length ? 'drop' : targets.length ? 'move' : 'backlog')),
  );
  let targetId = $state(untrack(() => targets[0]?.id ?? ''));
  let statusId = $state(
    untrack(() => (dropStatuses.find(status => status.key === 'wont-do') ?? dropStatuses[0])?.id ?? ''),
  );
  let subItems = $state(0);

  onMount(() => {
    if (!unfinishedCount || !dropStatuses.length) {
      return;
    }
    xfetch(`${projectPrefix}/sprints/${sprint.id}/drop-preview`)
      .then(res => res.json())
      .then(result => {
        subItems = result.data?.subItems ?? 0;
      })
      .catch(() => {
        // the count is only a help, dropping works without it
      });
  });

  function onSubmit(event: Event) {
    event.preventDefault();
    const choice = unfinishedCount ? unfinished : 'backlog';
    onComplete({
      unfinished: choice,
      targetSprintId: choice === 'move' ? targetId : '',
      ...(choice === 'drop' ? { statusId } : {}),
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
        <label class={choiceClass}>
          <input type="radio" value="backlog" bind:group={unfinished} />
          {$LL.sprintUnfinishedBacklog()}
        </label>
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
    <div class="flex justify-end gap-2">
      <HollowButton onClick={toggleClose}>{$LL.cancel()}</HollowButton>
      <SolidButton type="submit" testid="sprint-complete-confirm">{$PL.sprintComplete()}</SolidButton>
    </div>
  </form>
</Modal>
