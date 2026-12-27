<script lang="ts">
  import { untrack } from 'svelte';
  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import LL from '../../i18n/i18n-svelte';
  import type { Release } from '../../types/release';

  export type Unfinished = 'move' | 'remove' | 'keep';

  interface Props {
    release: Release;
    /** the other upcoming releases unfinished items can move to */
    targets: Release[];
    toggleClose: () => void;
    /** whether there are draft release notes that could be published now */
    hasDraft?: boolean;
    onShip: (unfinished: Unfinished, targetReleaseId: string, publishReleaseNotes: boolean) => void;
  }

  let { release, targets, toggleClose, hasDraft = false, onShip }: Props = $props();

  const unfinishedCount = $derived(release.progress.toDo + release.progress.inProgress);
  let unfinished = $state<Unfinished>(untrack(() => (targets.length ? 'move' : 'keep')));
  let targetId = $state(untrack(() => targets[0]?.id ?? ''));

  // publishing is public, so it is asked for
  let publish = $state(false);

  function onSubmit(event: Event) {
    event.preventDefault();
    const choice = unfinishedCount ? unfinished : 'keep';
    onShip(choice, choice === 'move' ? targetId : '', hasDraft && publish);
  }

  const choiceClass = 'flex items-center gap-2';
</script>

<Modal closeModal={toggleClose} ariaLabel={$LL.releaseShip()} widthClasses="md:w-1/2">
  <form onsubmit={onSubmit} class="space-y-4 text-gray-800 dark:text-gray-200">
    <p class="text-lg font-semibold">{$LL.releaseShipPrompt({ name: release.name })}</p>
    {#if unfinishedCount}
      <fieldset class="space-y-2">
        <legend class="mb-2">{$LL.releaseUnfinished({ count: unfinishedCount })}</legend>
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
          <input type="radio" value="remove" bind:group={unfinished} />
          {$LL.releaseUnfinishedRemove()}
        </label>
        <label class={choiceClass}>
          <input type="radio" value="keep" bind:group={unfinished} />
          {$LL.releaseUnfinishedKeep()}
        </label>
      </fieldset>
    {/if}
    {#if hasDraft}
      <label class={choiceClass}>
        <input type="checkbox" bind:checked={publish} data-testid="release-ship-publish" />
        {$LL.releaseNotesPublishNow()}
      </label>
    {/if}
    <div class="flex justify-end gap-2">
      <HollowButton onClick={toggleClose}>{$LL.cancel()}</HollowButton>
      <SolidButton type="submit" testid="release-ship-confirm">{$LL.releaseShip()}</SolidButton>
    </div>
  </form>
</Modal>
