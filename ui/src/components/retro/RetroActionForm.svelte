<script lang="ts">
  import GrowingTextArea from '../global/GrowingTextArea.svelte';
  import { untrack } from 'svelte';
  import { SquareCheckBig } from '@lucide/svelte';
  import LL from '../../i18n/i18n-svelte';
  import TextInput from '../forms/TextInput.svelte';
  import SelectInput from '../forms/SelectInput.svelte';

  interface Props {
    onsubmit?: (content: string, options: { dueDate: string; groupId: string }) => void;
    // text to start the next action item with, and the group it comes from, a new object each time it should be applied
    draft?: { text: string; groupId?: string } | null;
    // the groups an action item can come from
    groups?: Array<{ id: string; name: string }>;
  }

  let { onsubmit, draft = null, groups = [] }: Props = $props();

  let actionItem = $state('');
  let dueDate = $state('');
  let groupId = $state('');
  let textareaComponent: any;
  let formElement: HTMLFormElement;

  const handleSubmit = (evt: Event) => {
    evt.preventDefault();
    if (actionItem.trim()) {
      onsubmit?.(actionItem, { dueDate, groupId });
      actionItem = '';
      dueDate = '';
      groupId = '';
      textareaComponent?.resetHeight();
    }
  };

  $effect(() => {
    if (!draft) {
      return;
    }
    actionItem = draft.text;
    const draftGroup = draft.groupId ?? '';
    groupId = untrack(() => groups).some(g => g.id === draftGroup) ? draftGroup : '';
    const textarea = formElement?.querySelector('textarea');
    textarea?.focus();
    textarea?.setSelectionRange(draft.text.length, draft.text.length);
  });

  const handleKeydown = (e: KeyboardEvent) => {
    if (e.key === 'Enter' && !e.shiftKey) {
      e.preventDefault();
      formElement?.requestSubmit();
    }
  };
</script>

<div class="flex items-start mb-4">
  <div class="flex-shrink pe-2 pt-1">
    <SquareCheckBig class="w-8 h-8 text-indigo-500 dark:text-violet-400" />
  </div>
  <div class="flex-grow">
    <form bind:this={formElement} onsubmit={handleSubmit}>
      <GrowingTextArea
        bind:this={textareaComponent}
        bind:value={actionItem}
        placeholder={$LL.actionItemPlaceholder()}
        id="actionItem"
        name="actionItem"
        required
        onkeydown={handleKeydown}
      />
      <div class="mt-2 flex flex-wrap items-center gap-2 text-sm text-gray-700 dark:text-gray-300">
        <label for="actionItemDueDate" class="sr-only">{$LL.retroActionDueDate()}</label>
        <TextInput id="actionItemDueDate" name="actionItemDueDate" type="date" title={$LL.retroActionDueDate()} bind:value={dueDate} class="!py-1 !text-sm" />
        {#if groups.length > 0}
          <label for="actionItemGroup" class="sr-only">{$LL.retroActionFromGroup()}</label>
          <SelectInput id="actionItemGroup" name="actionItemGroup" title={$LL.retroActionFromGroup()} bind:value={groupId}>
            <option value="">{$LL.retroActionNoGroup()}</option>
            {#each groups as group (group.id)}
              <option value={group.id}>{group.name || $LL.group()}</option>
            {/each}
          </SelectInput>
        {/if}
      </div>
      <button type="submit" class="hidden">submit</button>
    </form>
  </div>
</div>
