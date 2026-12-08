<script lang="ts">
  import LL from '../../i18n/i18n-svelte';

  interface Props {
    // groups other than the one the card is in
    targets?: { id: string; label: string }[];
    // the card has company in its group, so it can be taken out into a group of its own
    canSplit?: boolean;
    // an empty group id asks for a new group
    onMove?: (groupId: string) => void;
  }

  let { targets = [], canSplit = false, onMove = () => {} }: Props = $props();

  const NEW_GROUP = '__new__';

  // a native select works with a keyboard, a screen reader and a touch screen, which dragging does not
  function handleChange(e: Event) {
    const select = e.currentTarget as HTMLSelectElement;
    const value = select.value;
    select.value = '';
    if (value === '') {
      return;
    }
    onMove(value === NEW_GROUP ? '' : value);
  }
</script>

{#if targets.length > 0 || canSplit}
  <select
    aria-label={$LL.retroMoveToGroup()}
    onchange={handleChange}
    data-testid="retro-move-to-group"
    class="max-w-full text-sm rounded border border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-800 text-gray-700 dark:text-gray-200 py-1 ps-1 focus:outline-none focus:border-indigo-500 dark:focus:border-yellow-400"
  >
    <option value="">{$LL.retroMoveTo()}</option>
    {#each targets as target (target.id)}
      <option value={target.id}>{target.label}</option>
    {/each}
    {#if canSplit}
      <option value={NEW_GROUP}>{$LL.retroMoveRemoveFromGroup()}</option>
    {/if}
  </select>
{/if}
