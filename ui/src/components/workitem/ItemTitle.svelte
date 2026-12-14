<script lang="ts">
  import { onDestroy, tick, untrack } from 'svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import LL from '../../i18n/i18n-svelte';

  interface Props {
    itemKey: string;
    title: string;
    readOnly?: boolean;
    /** saves the title, answering whether it could */
    onSave: (title: string) => Promise<boolean>;
    /** whether there is typing that isn't saved */
    onDirty: (dirty: boolean) => void;
  }

  let { itemKey, title, readOnly = false, onSave, onDirty }: Props = $props();

  let editing = $state(false);
  let draft = $state('');
  let saving = $state(false);
  let input = $state<HTMLInputElement>();

  $effect(() => {
    const dirty = editing && draft !== title;
    untrack(() => onDirty(dirty));
  });
  onDestroy(() => onDirty(false));

  export async function edit() {
    draft = title;
    editing = true;
    await tick();
    input?.focus();
  }

  async function submit(event: Event) {
    event.preventDefault();
    const typed = draft.trim();
    if (!typed || saving) {
      return;
    }
    if (typed === title) {
      editing = false;
      return;
    }
    saving = true;
    if (await onSave(typed)) {
      editing = false;
    }
    saving = false;
  }

  function handleKey(event: KeyboardEvent) {
    if (event.key === 'Escape') {
      // only the editing ends, not what is around it
      event.preventDefault();
      event.stopPropagation();
      editing = false;
    }
  }

  const headingClass = 'break-words text-2xl font-semibold font-rajdhani dark:text-white sm:text-3xl';
</script>

{#if editing}
  <form onsubmit={submit} class="space-y-2">
    <input
      bind:this={input}
      bind:value={draft}
      class="w-full rounded-lg border border-gray-300 bg-white px-3 py-2 text-xl text-gray-800 dark:border-gray-600 dark:bg-gray-900 dark:text-gray-100"
      aria-label={$LL.workItemTitle()}
      maxlength="255"
      required
      onkeydown={handleKey}
    />
    <div class="flex justify-end gap-2">
      <HollowButton onClick={() => (editing = false)}>{$LL.cancel()}</HollowButton>
      <SolidButton type="submit" disabled={saving || draft.trim() === ''} testid="item-title-save">
        {$LL.save()}
      </SolidButton>
    </div>
  </form>
{:else}
  <h1 class={headingClass} data-testid="item-title">
    <span class="me-1 text-gray-500 dark:text-gray-400" dir="ltr">{itemKey}</span>
    {#if readOnly}
      {title}
    {:else}
      <button
        type="button"
        class="rounded border border-transparent text-start hover:border-gray-300 dark:hover:border-gray-600"
        title={$LL.workItemEditTitle()}
        data-testid="item-title-edit"
        onclick={edit}
      >
        {title}
      </button>
    {/if}
  </h1>
{/if}
