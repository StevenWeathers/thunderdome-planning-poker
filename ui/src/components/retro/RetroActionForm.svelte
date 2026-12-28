<script lang="ts">
  import GrowingTextArea from '../global/GrowingTextArea.svelte';
  import { untrack } from 'svelte';
  import { SquareCheckBig } from '@lucide/svelte';
  import LL from '../../i18n/i18n-svelte';
  import TextInput from '../forms/TextInput.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import UserAvatar from '../user/UserAvatar.svelte';
  import SolidButton from '../global/SolidButton.svelte';

  interface Props {
    onsubmit?: (content: string, options: { dueDate: string; groupId: string; assignees: string[] }) => void;
    // text to start the next action item with, and the group it comes from, a new object each time it should be applied
    draft?: { text: string; groupId?: string } | null;
    // the groups an action item can come from
    groups?: Array<{ id: string; name: string }>;
    // the people an action item can be given to as it is made
    users?: Array<{ id: string; name: string; avatar?: string; gravatarHash?: string }>;
    // shows a button to send with, where pressing Enter isn't enough to go by
    submitLabel?: string;
  }

  let { onsubmit, draft = null, groups = [], users = [], submitLabel }: Props = $props();

  let actionItem = $state('');
  let dueDate = $state('');
  let groupId = $state('');
  let assignees = $state<string[]>([]);
  const toggleAssignee = (id: string) => () => {
    assignees = assignees.includes(id) ? assignees.filter(a => a !== id) : [...assignees, id];
  };
  let textareaComponent: any;
  let formElement: HTMLFormElement;

  const handleSubmit = (evt: Event) => {
    evt.preventDefault();
    if (actionItem.trim()) {
      onsubmit?.(actionItem, { dueDate, groupId, assignees: assignees.filter(id => users.some(u => u.id === id)) });
      actionItem = '';
      dueDate = '';
      groupId = '';
      assignees = [];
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
      {#if users.length > 0}
        <div class="mt-2" role="group" aria-label={$LL.assignees()}>
          <ul class="flex flex-wrap gap-1.5">
            {#each users as person (person.id)}
              <li>
                <button
                  type="button"
                  class="inline-flex items-center gap-1.5 rounded-full border px-2 py-1 text-sm transition-colors {assignees.includes(
                    person.id,
                  )
                    ? 'border-indigo-600 bg-indigo-600 text-white dark:border-violet-400 dark:bg-violet-400 dark:text-gray-900'
                    : 'border-gray-300 text-gray-700 hover:bg-gray-100 dark:border-gray-600 dark:text-gray-300 dark:hover:bg-gray-700'}"
                  aria-pressed={assignees.includes(person.id)}
                  onclick={toggleAssignee(person.id)}
                  data-testid="action-form-assignee"
                >
                  <UserAvatar
                    warriorId={person.id}
                    gravatarHash={person.gravatarHash}
                    avatar={person.avatar}
                    userName={person.name}
                    width={20}
                  />
                  <span class="max-w-[8rem] truncate">{person.name}</span>
                </button>
              </li>
            {/each}
          </ul>
        </div>
      {/if}
      {#if submitLabel}
        <div class="mt-3 flex justify-end">
          <SolidButton type="submit" testid="action-form-submit">{submitLabel}</SolidButton>
        </div>
      {:else}
        <button type="submit" class="hidden">submit</button>
      {/if}
    </form>
  </div>
</div>
