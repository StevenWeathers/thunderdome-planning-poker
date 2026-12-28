<script lang="ts">
  import { Pencil, UsersRound } from '@lucide/svelte';

  import ActionItemAssignees from '../retro/ActionItemAssignees.svelte';
  import ActionItemEdit from '../retro/ActionItemEdit.svelte';
  import ActionItemMeta from '../retro/ActionItemMeta.svelte';
  import UserAvatar from '../user/UserAvatar.svelte';
  import { actionPath, assigneeBody } from '../retro/actionPaths';
  import { assignable } from './assignable';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { RetroAction } from '../../types/retro';
  import type { SprintReview } from '../../types/sprintreview';

  interface Props {
    review: SprintReview;
    facilitator: boolean;
    xfetch: ApiClient;
    notifications: NotificationService;
  }

  // the review is sent again after each change, so nothing is read back here
  let { review, facilitator, xfetch, notifications }: Props = $props();

  let editingId = $state('');
  let assigningId = $state('');
  const editing = $derived(review.actions.find(action => action.id === editingId));
  const assigning = $derived(review.actions.find(action => action.id === assigningId));

  const failed = (message: () => string) => () => notifications.danger(message());

  function save(action: RetroAction) {
    xfetch(actionPath(action), {
      method: 'PUT',
      body: { content: action.content, completed: action.completed, dueDate: action.dueDate },
    })
      .then(() => (editingId = ''))
      .catch(failed($LL.updateActionItemError));
  }

  const remove = (action: RetroAction) => () => {
    xfetch(actionPath(action), { method: 'DELETE' })
      .then(() => (editingId = ''))
      .catch(failed($LL.deleteActionItemError));
  };

  function addAssignee(_retroId: string, _actionId: string, userId: string, action: RetroAction) {
    xfetch(`${actionPath(action)}/assignees`, { method: 'POST', body: assigneeBody(action, userId) }).catch(
      failed($LL.updateActionItemError),
    );
  }

  const removeAssignee = (_retroId: string, _actionId: string, userId: string, action: RetroAction) => () => {
    xfetch(`${actionPath(action)}/assignees`, { method: 'DELETE', body: assigneeBody(action, userId) }).catch(
      failed($LL.updateActionItemError),
    );
  };

  const buttonClass =
    'rounded-md p-1 text-gray-600 hover:bg-gray-200 hover:text-blue-600 dark:text-gray-300 dark:hover:bg-gray-700 dark:hover:text-sky-400';
</script>

<h2 class="mb-2 text-lg font-bold dark:text-white">{$LL.actionItems()}</h2>
<ul class="space-y-2">
  {#each review.actions as action (action.id)}
    <li class="flex items-start gap-1 text-gray-800 dark:text-gray-200" data-testid="sprint-review-action">
      <div class="min-w-0 flex-1">
        {#each action.assignees as assignee (assignee.id)}
          <UserAvatar
            warriorId={assignee.id}
            gravatarHash={assignee.gravatarHash}
            avatar={assignee.avatar}
            userName={assignee.name}
            width={20}
            class="me-1 inline-block"
          />
        {/each}
        <span class="whitespace-pre-wrap break-words {action.completed ? 'line-through opacity-70' : ''}"
          >{action.content}</span
        >
        <ActionItemMeta {action} />
      </div>
      {#if facilitator}
        <button type="button" class={buttonClass} aria-label={$LL.edit()} onclick={() => (editingId = action.id)}>
          <Pencil class="h-4 w-4" aria-hidden="true" />
        </button>
        <button
          type="button"
          class={buttonClass}
          aria-label={$LL.assignees()}
          onclick={() => (assigningId = action.id)}
        >
          <UsersRound class="h-4 w-4" aria-hidden="true" />
        </button>
      {/if}
    </li>
  {/each}
</ul>

{#if editing}
  <ActionItemEdit toggleEdit={() => (editingId = '')} handleEdit={save} handleDelete={remove} action={editing} />
{/if}

{#if assigning}
  <ActionItemAssignees
    {xfetch}
    {notifications}
    toggleAssignees={() => (assigningId = '')}
    assignableUsers={assignable(review.users)}
    action={assigning}
    handleAssigneeAdd={addAssignee}
    handleAssigneeRemove={removeAssignee}
  />
{/if}
