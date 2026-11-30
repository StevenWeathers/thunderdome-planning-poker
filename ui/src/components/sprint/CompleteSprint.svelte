<script lang="ts">
  import { untrack } from 'svelte';
  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import LL from '../../i18n/i18n-svelte';
  import type { Sprint } from '../../types/sprint';

  export type SprintUnfinished = 'move' | 'backlog';

  interface Props {
    sprint: Sprint;
    /** the planned sprints unfinished items can move to */
    targets: Sprint[];
    toggleClose: () => void;
    onComplete: (unfinished: SprintUnfinished, targetSprintId: string) => void;
  }

  let { sprint, targets, toggleClose, onComplete }: Props = $props();

  const unfinishedCount = $derived(sprint.progress.toDo + sprint.progress.inProgress);
  let unfinished = $state<SprintUnfinished>(untrack(() => (targets.length ? 'move' : 'backlog')));
  let targetId = $state(untrack(() => targets[0]?.id ?? ''));

  function onSubmit(event: Event) {
    event.preventDefault();
    const choice = unfinishedCount ? unfinished : 'backlog';
    onComplete(choice, choice === 'move' ? targetId : '');
  }

  const choiceClass = 'flex items-center gap-2';
</script>

<Modal closeModal={toggleClose} ariaLabel={$LL.sprintComplete()} widthClasses="md:w-1/2">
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
      </fieldset>
    {/if}
    <div class="flex justify-end gap-2">
      <HollowButton onClick={toggleClose}>{$LL.cancel()}</HollowButton>
      <SolidButton type="submit" testid="sprint-complete-confirm">{$LL.sprintComplete()}</SolidButton>
    </div>
  </form>
</Modal>
