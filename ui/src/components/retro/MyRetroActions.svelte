<script lang="ts">
  import { onMount } from 'svelte';
  import { CheckCircle, MessageSquareMore, Pencil, UsersRound } from '@lucide/svelte';

  import ActionComments from './ActionComments.svelte';
  import ActionItemAssignees from './ActionItemAssignees.svelte';
  import ActionItemEdit from './ActionItemEdit.svelte';
  import ActionItemMeta from './ActionItemMeta.svelte';
  import { actionPath, assigneeBody } from './actionPaths';
  import ActionsMenu from '../global/ActionsMenu.svelte';
  import { provideViewOnly } from '../global/viewOnly';
  import { user } from '../../stores';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { RetroAction } from '../../types/retro';
  import type { Team } from '../../types/team';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
  }

  let { xfetch, notifications }: Props = $props();

  let teams = $state<Team[]>([]);
  let actions = $state<RetroAction[]>([]);
  let count = $state(0);
  let loaded = $state(false);
  let showComments = $state(false);
  let commentsActionId = $state('');
  let showEdit = $state(false);
  let showAssignees = $state(false);
  let selectedAction = $state<RetroAction | null>(null);

  // action items of a team the user only views can be read but not changed
  const isViewedTeam = (teamId?: string) =>
    teams.some(team => team.id === teamId && (team as { role?: string }).role === 'VIEWER');
  provideViewOnly(() => isViewedTeam(actions.find(action => action.id === commentsActionId)?.teamId));

  function getTeams() {
    xfetch(`/api/users/${$user.id}/teams?limit=1000`)
      .then(res => res.json())
      .then(result => {
        teams = result.data ?? [];
      })
      .catch(() => {
        notifications.danger($LL.getTeamsError());
      });
  }

  function getActions() {
    const query = new URLSearchParams({ limit: '100', offset: '0', completed: 'false' });

    xfetch(`/api/users/${$user.id}/retro-actions?${query}`)
      .then(res => res.json())
      .then(result => {
        actions = result.data ?? [];
        count = result.meta?.count ?? actions.length;
        loaded = true;
        const currentId = selectedAction?.id;
        selectedAction = currentId ? (actions.find(action => action.id === currentId) ?? null) : null;
      })
      .catch(() => {
        notifications.danger($LL.retroActionsMineError());
      });
  }

  function toggleComments(actionId: string | null) {
    showComments = !showComments;
    commentsActionId = actionId ?? '';
  }

  function toggleEdit(action: RetroAction | null) {
    showEdit = !showEdit;
    selectedAction = action;
  }

  function toggleAssignees(action: RetroAction | null) {
    showAssignees = !showAssignees;
    selectedAction = action;
  }

  function handleEdit(action: RetroAction) {
    xfetch(actionPath(action), {
      method: 'PUT',
      body: {
        content: action.content,
        completed: action.completed,
        dueDate: action.dueDate,
      },
    })
      .then(() => {
        getActions();
        toggleEdit(null);
        notifications.success($LL.updateActionItemSuccess());
      })
      .catch(() => {
        notifications.danger($LL.updateActionItemError());
      });
  }

  function handleDelete(action: RetroAction) {
    return () => {
      xfetch(actionPath(action), { method: 'DELETE' })
        .then(() => {
          getActions();
          toggleEdit(null);
          notifications.success($LL.deleteActionItemSuccess());
        })
        .catch(() => {
          notifications.danger($LL.deleteActionItemError());
        });
    };
  }

  function handleAssigneeAdd(_retroId: string, _actionId: string, userId: string, action: RetroAction) {
    xfetch(`${actionPath(action)}/assignees`, {
      method: 'POST',
      body: assigneeBody(action, userId),
    })
      .then(getActions)
      .catch(() => {
        notifications.danger($LL.updateActionItemError());
      });
  }

  function handleAssigneeRemove(_retroId: string, _actionId: string, userId: string, action: RetroAction) {
    return () => {
      xfetch(`${actionPath(action)}/assignees`, {
        method: 'DELETE',
        body: assigneeBody(action, userId),
      })
        .then(getActions)
        .catch(() => {
          notifications.danger($LL.updateActionItemError());
        });
    };
  }

  const menuActions = (action: RetroAction) => [
    { label: $LL.edit(), icon: Pencil, onclick: () => toggleEdit(action) },
    { label: $LL.assignees(), icon: UsersRound, onclick: () => toggleAssignees(action) },
  ];

  onMount(() => {
    getTeams();
    getActions();
  });
</script>

<section class="mb-8" data-testid="my-retro-actions">
  <div
    class="rounded-2xl bg-white/70 dark:bg-slate-800/70 backdrop-blur-sm p-6 ring-1 ring-slate-200/50 dark:ring-slate-700/50 shadow-sm"
  >
    <div class="mb-6 flex items-center gap-3">
      <div
        class="flex h-12 w-12 items-center justify-center rounded-xl bg-gradient-to-br from-emerald-500 to-teal-600 shadow-lg shadow-emerald-500/20"
      >
        <CheckCircle class="h-6 w-6 text-white" />
      </div>
      <div>
        <h2 class="text-2xl font-bold text-slate-900 dark:text-white">{$LL.retroActionsMine({ count })}</h2>
        <p class="text-slate-600 dark:text-slate-400">{$LL.retroActionsMineIntro()}</p>
      </div>
    </div>

    {#if actions.length > 0}
      <div class="grid grid-cols-1 xl:grid-cols-2 gap-4">
        {#each actions as action (action.id)}
          <div
            class="rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900/60 p-5 shadow-sm transition hover:border-slate-300 hover:shadow-md dark:hover:border-slate-600"
          >
            <div class="mb-3 flex flex-wrap items-start justify-between gap-3">
              <span
                class="inline-flex items-center rounded-full bg-emerald-100 px-3 py-1 text-[11px] font-bold uppercase tracking-[0.12em] text-emerald-900 ring-1 ring-emerald-300 dark:bg-emerald-500/15 dark:text-emerald-200 dark:ring-emerald-400/30"
              >
                {action.teamName || $LL.team()}
              </span>
              <div class="flex items-center gap-2">
                <!-- action items of Sprint Reviews have no comments -->
                <button
                  type="button"
                  hidden={!!action.sprintReviewId}
                  class="inline-flex items-center gap-2 rounded-lg border border-slate-200 bg-slate-50 px-3 py-1.5 text-xs font-medium text-slate-600 transition hover:border-blue-200 hover:bg-blue-50 hover:text-blue-700 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-300 dark:hover:border-sky-700 dark:hover:bg-sky-950/40 dark:hover:text-sky-300"
                  onclick={() => toggleComments(action.id)}
                  aria-label={$LL.retroActionsMineComments({ content: action.content })}
                >
                  <MessageSquareMore class="h-4 w-4" />
                  <span>{action.comments.length}</span>
                </button>
                {#if !isViewedTeam(action.teamId)}
                  <ActionsMenu actions={menuActions(action)} ariaLabel={$LL.retroActionsMineMenu()} />
                {/if}
              </div>
            </div>
            <p class="text-base font-semibold leading-6 text-slate-900 dark:text-white whitespace-pre-wrap break-words">
              {action.content}
            </p>
            <ActionItemMeta {action} />
          </div>
        {/each}
      </div>
    {:else if loaded}
      <div
        class="rounded-xl border border-dashed border-slate-300 dark:border-slate-600 bg-slate-50/80 dark:bg-slate-900/40 p-8 text-center"
      >
        <p class="text-lg font-semibold text-slate-900 dark:text-white">{$LL.retroActionsMineEmpty()}</p>
      </div>
    {/if}
  </div>
</section>

{#if showComments}
  <ActionComments
    toggleComments={() => toggleComments(null)}
    {actions}
    selectedActionId={commentsActionId}
    getRetrosActions={getActions}
    {xfetch}
    {notifications}
  />
{/if}

{#if showEdit}
  <ActionItemEdit toggleEdit={() => toggleEdit(null)} {handleEdit} {handleDelete} action={selectedAction} />
{/if}

{#if showAssignees}
  <ActionItemAssignees
    {xfetch}
    {notifications}
    toggleAssignees={() => toggleAssignees(null)}
    assignableUsers={[]}
    action={selectedAction}
    {handleAssigneeAdd}
    {handleAssigneeRemove}
  />
{/if}
