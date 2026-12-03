<script lang="ts">
  import { untrack } from 'svelte';
  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import { itemCategories, itemCategoryName } from './itemLookups';
  import LL from '../../i18n/i18n-svelte';
  import type { BoardLimits, ItemCategory } from '../../types/workitem';

  interface Props {
    limits: BoardLimits;
    toggleClose: () => void;
    onSave: (limits: BoardLimits) => void;
  }

  let { limits, toggleClose, onSave }: Props = $props();

  const maxLimit = 999;

  // typed as text, so that an empty field means no limit
  let values = $state<Record<ItemCategory, string>>(
    untrack(() => ({
      todo: String(limits.todo ?? ''),
      in_progress: String(limits.in_progress ?? ''),
      done: String(limits.done ?? ''),
    })),
  );

  const valid = (value: string) => value.trim() === '' || (/^\d+$/.test(value.trim()) && +value >= 1 && +value <= maxLimit);
  const allValid = $derived(itemCategories.every(category => valid(values[category])));

  function onSubmit(event: Event) {
    event.preventDefault();
    if (!allValid) {
      return;
    }
    const result: BoardLimits = {};
    for (const category of itemCategories) {
      if (values[category].trim() !== '') {
        result[category] = +values[category];
      }
    }
    onSave(result);
  }
</script>

<Modal closeModal={toggleClose} ariaLabel={$LL.workItemBoardLimitsTitle()} widthClasses="md:w-1/2">
  <form onsubmit={onSubmit} class="space-y-4 text-gray-800 dark:text-gray-200">
    <p class="text-lg font-semibold">{$LL.workItemBoardLimitsTitle()}</p>
    <p class="text-sm text-gray-600 dark:text-gray-300">{$LL.workItemBoardLimitsHelp()}</p>
    {#each itemCategories as category (category)}
      <div>
        <label class="mb-1 block font-semibold" for="board-limit-{category}">{itemCategoryName(category, $LL)}</label>
        <TextInput
          id="board-limit-{category}"
          bind:value={values[category]}
          inputmode="numeric"
          maxlength={3}
          placeholder={$LL.workItemBoardLimitNone()}
          aria-invalid={!valid(values[category])}
          data-testid="board-limit-{category}"
        />
        {#if !valid(values[category])}
          <p class="mt-1 text-sm text-red-600 dark:text-red-400" role="alert">
            {$LL.workItemBoardLimitInvalid({ max: maxLimit })}
          </p>
        {/if}
      </div>
    {/each}
    <div class="flex justify-end gap-2">
      <HollowButton onClick={toggleClose}>{$LL.cancel()}</HollowButton>
      <SolidButton type="submit" disabled={!allValid} testid="board-limits-save">{$LL.save()}</SolidButton>
    </div>
  </form>
</Modal>
