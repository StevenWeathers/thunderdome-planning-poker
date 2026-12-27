<script lang="ts">
  import { onMount } from 'svelte';
  import { Check, Pin, Trash2, UsersRound } from '@lucide/svelte';
  import LL from '../../i18n/i18n-svelte';
  import UserAvatar from '../user/UserAvatar.svelte';
  import DeleteConfirmation from '../global/DeleteConfirmation.svelte';
  import ActionItemMeta from './ActionItemMeta.svelte';
  import { actionPath, assigneeBody } from './actionPaths';
  import ActionItemAssignees from './ActionItemAssignees.svelte';
  import ActionComments from './ActionComments.svelte';
  import { useViewOnly } from '../global/viewOnly';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';
  import type { RetroAction } from '../../types/retro';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    // the team whose earlier retros' open actions are shown
    team: { id: string; organization_id?: string; department_id?: string };
    // the retro being run, whose own actions are not carried over
    retroId: string;
  }

  let { xfetch, notifications, team, retroId }: Props = $props();

  const viewOnly = useViewOnly();

  const orgPrefix = $derived(team.organization_id ? `/api/organizations/${team.organization_id}` : '/api');
  const deptPrefix = $derived(team.department_id ? `${orgPrefix}/departments/${team.department_id}` : orgPrefix);
  const teamPrefix = $derived(`${deptPrefix}/teams/${team.id}`);

  const pageSize = 50;
  let pages = $state(1);
  let total = $state(0);
  let actions = $state<RetroAction[]>([]);
  let users = $state<any[]>([]);
  // the action whose assignees or comments are open, by id so they update as they change
  let assigneesId = $state('');
  let commentsId = $state('');
  // actions the team chose to leave open, they stay on the list for this retro
  let kept = $state<string[]>([]);
  let dropping = $state<RetroAction | null>(null);

  // loads every page shown so far, so a change doesn't send the list back to its first page
  const load = () => {
    xfetch(
      `${teamPrefix}/retro-actions?completed=false&limit=${pageSize * pages}&offset=0&excludeRetroId=${retroId}`,
    )
      .then(response => response.json())
      .then(res => {
        actions = res.data ?? [];
        total = res.meta?.count ?? actions.length;
      })
      .catch(() => {
        notifications.danger($LL.retroCarryOverLoadError());
      });
  };

  const showMore = () => {
    pages += 1;
    load();
  };

  onMount(() => {
    load();
    xfetch(`${teamPrefix}/users?limit=1000&offset=0`)
      .then(response => response.json())
      .then(res => {
        users = res.data ?? [];
      })
      .catch(() => {
        notifications.danger($LL.teamGetUsersError());
      });
  });

  const assigneeAdd = (_retroId: string, _actionId: string, userId: string, action: RetroAction) => {
    xfetch(`${actionPath(action)}/assignees`, { method: 'POST', body: assigneeBody(action, userId) })
      .then(load)
      .catch(() => {});
  };

  const assigneeRemove = (_retroId: string, _actionId: string, userId: string, action: RetroAction) => () => {
    xfetch(`${actionPath(action)}/assignees`, { method: 'DELETE', body: assigneeBody(action, userId) })
      .then(load)
      .catch(() => {});
  };

  const remove = (id: string) => {
    actions = actions.filter(a => a.id !== id);
    total = Math.max(0, total - 1);
  };

  const markDone = (action: RetroAction) => () => {
    xfetch(actionPath(action), {
      method: 'PUT',
      body: { content: action.content, completed: true },
    })
      .then(() => remove(action.id))
      .catch(() => {
        notifications.danger($LL.updateActionItemError());
      });
  };

  const keep = (action: RetroAction) => () => {
    kept = [...kept, action.id];
  };

  const drop = () => {
    const action = dropping;
    dropping = null;
    if (!action) {
      return;
    }
    xfetch(actionPath(action), { method: 'DELETE' })
      .then(() => remove(action.id))
      .catch(() => {
        notifications.danger($LL.deleteActionItemError());
      });
  };

  const buttonClasses =
    'inline-flex items-center gap-1.5 rounded-md px-3 py-1.5 text-sm font-semibold border transition-colors disabled:opacity-50 disabled:cursor-not-allowed disabled:hover:bg-transparent';
</script>

{#if actions.length > 0}
  <section
    class="w-full mb-6 p-4 rounded-lg bg-white dark:bg-gray-800 shadow border-s-4 border-yellow-thunder text-start dark:text-white"
    aria-labelledby="carry-over-title"
    data-testid="carry-over-actions"
  >
    <h3 id="carry-over-title" class="text-xl font-semibold font-rajdhani">
      {$LL.retroCarryOverTitle()} ({actions.length})
    </h3>
    <p class="mb-3 text-base text-gray-600 dark:text-gray-400">{$LL.retroCarryOverHelp()}</p>
    <ul class="flex flex-col gap-2">
      {#each actions as action (action.id)}
        <li class="p-3 rounded bg-gray-50 dark:bg-gray-700/40 text-base" data-testid="carry-over-action">
          <div class="flex items-start gap-2">
            <div class="flex-grow min-w-0">
              {#each action.assignees as assignee}
                <UserAvatar
                  warriorId={assignee.id}
                  gravatarHash={assignee.gravatarHash}
                  avatar={assignee.avatar}
                  userName={assignee.name}
                  width={20}
                  class="inline-block me-1"
                />
              {/each}
              <span class="whitespace-pre-wrap break-words">{action.content}</span>
              <ActionItemMeta
                {action}
                onComments={action.sprintReviewId ? undefined : () => (commentsId = action.id)}
              />
            </div>
            <div class="flex-shrink-0 flex flex-wrap justify-end gap-1">
              {#if !viewOnly()}
                <button
                  type="button"
                  class="inline-flex items-center rounded-md p-2 text-gray-600 hover:bg-gray-200 dark:hover:bg-gray-600 hover:text-blue-600 dark:text-gray-300 dark:hover:text-sky-400"
                  onclick={() => (assigneesId = action.id)}
                  data-testid="carry-over-assignees"
                >
                  <span class="sr-only">{$LL.assignees()}</span>
                  <UsersRound class="w-5 h-5" aria-hidden="true" />
                </button>
              {/if}
              {#if kept.includes(action.id)}
                <span class="inline-flex items-center gap-1.5 text-sm text-gray-600 dark:text-gray-400">
                  <Pin class="w-4 h-4" aria-hidden="true" />
                  {$LL.retroCarryOverKept()}
                </span>
              {:else}
                <button
                  type="button"
                  class="{buttonClasses} border-green-600 text-green-700 hover:bg-green-600 hover:text-white dark:border-green-400 dark:text-green-400 dark:hover:bg-green-400 dark:hover:text-gray-900"
                  disabled={viewOnly()}
                  onclick={markDone(action)}
                  data-testid="carry-over-done"
                >
                  <Check class="w-4 h-4" aria-hidden="true" />
                  {$LL.retroCarryOverDone()}
                </button>
                <button
                  type="button"
                  class="{buttonClasses} border-blue-600 text-blue-700 hover:bg-blue-600 hover:text-white dark:border-sky-400 dark:text-sky-400 dark:hover:bg-sky-400 dark:hover:text-gray-900"
                  disabled={viewOnly()}
                  onclick={keep(action)}
                  data-testid="carry-over-keep"
                >
                  <Pin class="w-4 h-4" aria-hidden="true" />
                  {$LL.retroCarryOverKeep()}
                </button>
                <button
                  type="button"
                  class="{buttonClasses} border-red-600 text-red-700 hover:bg-red-600 hover:text-white dark:border-red-400 dark:text-red-400 dark:hover:bg-red-400 dark:hover:text-gray-900"
                  disabled={viewOnly()}
                  onclick={() => (dropping = action)}
                  data-testid="carry-over-drop"
                >
                  <Trash2 class="w-4 h-4" aria-hidden="true" />
                  {$LL.retroCarryOverDrop()}
                </button>
              {/if}
            </div>
          </div>
        </li>
      {/each}
    </ul>
    {#if actions.length < total}
      <button
        type="button"
        class="mt-3 text-base text-blue-600 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-300"
        onclick={showMore}
        data-testid="carry-over-more"
      >
        {$LL.retroCarryOverShowMore({ remaining: total - actions.length })}
      </button>
    {/if}
  </section>
{/if}

{#if assigneesId !== ''}
  <ActionItemAssignees
    {xfetch}
    {notifications}
    toggleAssignees={() => (assigneesId = '')}
    assignableUsers={users}
    action={actions.find(a => a.id === assigneesId) ?? null}
    handleAssigneeAdd={assigneeAdd}
    handleAssigneeRemove={assigneeRemove}
  />
{/if}

{#if commentsId !== ''}
  <ActionComments
    {xfetch}
    {notifications}
    toggleComments={() => (commentsId = '')}
    {actions}
    {users}
    selectedActionId={commentsId}
    getRetrosActions={load}
    readOnly={viewOnly()}
  />
{/if}

{#if dropping}
  <DeleteConfirmation
    toggleDelete={() => (dropping = null)}
    handleDelete={drop}
    confirmText={$LL.retroCarryOverDropConfirm()}
    confirmBtnText={$LL.retroCarryOverDrop()}
  />
{/if}
