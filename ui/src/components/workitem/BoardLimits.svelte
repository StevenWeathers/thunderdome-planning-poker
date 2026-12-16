<script lang="ts">
  import { untrack } from 'svelte';
  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import LL from '../../i18n/i18n-svelte';
  import type { BoardLimits } from '../../types/workitem';

  interface Props {
    /** all the project's limits, those of columns not listed are kept as they are */
    limits: BoardLimits;
    /** the columns the board shows, by category or by status */
    columns: { key: string; name: string }[];
    /** whether cards can't be moved into a full column */
    block?: boolean;
    toggleClose: () => void;
    onSave: (limits: BoardLimits, block: boolean) => void;
  }

  let { limits, columns, block = false, toggleClose, onSave }: Props = $props();

  let blocks = $state(untrack(() => block));

  const maxLimit = 999;

  // typed as text, so that an empty field means no limit
  let values = $state<Record<string, string>>(
    untrack(() => Object.fromEntries(columns.map(column => [column.key, String(limits[column.key] ?? '')]))),
  );

  const valid = (value: string) => value.trim() === '' || (/^\d+$/.test(value.trim()) && +value >= 1 && +value <= maxLimit);
  const allValid = $derived(columns.every(column => valid(values[column.key] ?? '')));

  function onSubmit(event: Event) {
    event.preventDefault();
    if (!allValid) {
      return;
    }
    // the limits of the other kind of column stay, so that going back to it finds them
    const shown = new Set(columns.map(column => column.key));
    const result: BoardLimits = Object.fromEntries(Object.entries(limits).filter(([key]) => !shown.has(key)));
    for (const column of columns) {
      if ((values[column.key] ?? '').trim() !== '') {
        result[column.key] = +values[column.key];
      }
    }
    onSave(result, blocks);
  }
</script>

<Modal closeModal={toggleClose} ariaLabel={$LL.workItemBoardLimitsTitle()} widthClasses="md:w-1/2">
  <form onsubmit={onSubmit} class="max-h-[80vh] space-y-4 overflow-y-auto text-gray-800 dark:text-gray-200">
    <p class="text-lg font-semibold">{$LL.workItemBoardLimitsTitle()}</p>
    <p class="text-sm text-gray-600 dark:text-gray-300">{$LL.workItemBoardLimitsHelp()}</p>
    {#each columns as column (column.key)}
      <div>
        <label class="mb-1 block font-semibold" for="board-limit-{column.key}">{column.name}</label>
        <TextInput
          id="board-limit-{column.key}"
          bind:value={values[column.key]}
          inputmode="numeric"
          maxlength={3}
          placeholder={$LL.workItemBoardLimitNone()}
          aria-invalid={!valid(values[column.key] ?? '')}
          data-testid="board-limit-{column.key}"
        />
        {#if !valid(values[column.key] ?? '')}
          <p class="mt-1 text-sm text-red-600 dark:text-red-400" role="alert">
            {$LL.workItemBoardLimitInvalid({ max: maxLimit })}
          </p>
        {/if}
      </div>
    {/each}
    <div>
      <label class="flex items-center gap-2 font-semibold">
        <input type="checkbox" bind:checked={blocks} data-testid="board-limits-block" />
        {$LL.workItemBoardLimitsBlock()}
      </label>
      <p class="ms-6 text-sm text-gray-600 dark:text-gray-300">{$LL.workItemBoardLimitsBlockHint()}</p>
    </div>
    <div class="flex justify-end gap-2">
      <HollowButton onClick={toggleClose}>{$LL.cancel()}</HollowButton>
      <SolidButton type="submit" disabled={!allValid} testid="board-limits-save">{$LL.save()}</SolidButton>
    </div>
  </form>
</Modal>
