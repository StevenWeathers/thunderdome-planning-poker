<script lang="ts">
  import { onMount } from 'svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import DeleteConfirmation from '../global/DeleteConfirmation.svelte';
  import Modal from '../global/Modal.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import { apiErrorCode } from '../workitem/itemLookups';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { Board } from '../../types/board';
  import type { ProjectTeam } from '../../types/project';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    projectId: string;
    /** the board whose settings are shown beside this list, the default one to begin with */
    selectedId?: string;
  }

  let { xfetch, notifications, projectId, selectedId = $bindable('') }: Props = $props();

  const url = $derived(`/api/projects/${projectId}/boards`);

  let boards = $state<Board[]>([]);
  let teams = $state<ProjectTeam[]>([]);
  let loaded = $state(false);
  // the board being edited, a new one with no ID
  let editing = $state<{ id: string; name: string; teamId: string } | null>(null);
  let deleting = $state<Board | null>(null);
  let saving = $state(false);

  function load() {
    return xfetch(url)
      .then(res => res.json())
      .then(result => {
        boards = result.data ?? [];
        if (!boards.some(board => board.id === selectedId)) {
          selectedId = boards.find(board => board.isDefault)?.id ?? '';
        }
        loaded = true;
      })
      .catch(() => notifications.danger($LL.projectBoardLoadError()));
  }

  onMount(() => {
    load();
    xfetch(`/api/projects/${projectId}/teams`)
      .then(res => res.json())
      .then(result => (teams = result.data ?? []))
      .catch(() => {});
  });

  async function failure(error: unknown) {
    const code = await apiErrorCode(error);
    if (code === 'BOARD_EXISTS') {
      notifications.danger($LL.projectBoardExists());
    } else if (code === 'BOARD_DEFAULT') {
      notifications.danger($LL.projectBoardDeleteDefault());
    } else if (code === 'BOARD_LIMIT_REACHED') {
      notifications.danger($LL.projectBoardLimit());
    } else {
      notifications.danger($LL.projectBoardSaveError());
    }
  }

  function save(event: SubmitEvent) {
    event.preventDefault();
    if (!editing || saving) {
      return;
    }
    const { id, name, teamId } = editing;
    saving = true;
    // the filters of a board are kept as they are
    const current = boards.find(board => board.id === id);
    xfetch(id ? `${url}/${id}` : url, {
      method: id ? 'PUT' : 'POST',
      body: { name, teamId, filters: current?.filters ?? null },
    })
      .then(() => {
        notifications.success($LL.projectBoardSaved());
        editing = null;

        return load();
      })
      .catch(failure)
      .finally(() => (saving = false));
  }

  function makeDefault(board: Board) {
    xfetch(`${url}/${board.id}/default`, { method: 'POST' })
      .then(() => {
        notifications.success($LL.projectBoardDefaultSet());

        return load();
      })
      .catch(failure);
  }

  function remove() {
    const board = deleting!;
    deleting = null;
    xfetch(`${url}/${board.id}`, { method: 'DELETE' })
      .then(() => {
        notifications.success($LL.projectBoardDeleted());

        return load();
      })
      .catch(failure);
  }
</script>

<div class="mb-8 rounded-lg bg-white p-4 shadow dark:bg-gray-800 md:p-6" data-testid="project-boards">
  <div class="mb-2 flex flex-wrap items-center justify-between gap-3">
    <h2 class="text-xl font-semibold font-rajdhani uppercase dark:text-white">{$LL.projectBoardsTitle()}</h2>
    <SolidButton onClick={() => (editing = { id: '', name: '', teamId: '' })} testid="board-create">
      {$LL.projectBoardCreate()}
    </SolidButton>
  </div>

  {#if loaded}
    <ul class="divide-y divide-gray-200 dark:divide-gray-700">
      {#each boards as board (board.id)}
        <li class="flex flex-wrap items-center justify-between gap-3 py-3" data-testid="board-row">
          <label class="flex min-w-0 items-center gap-2 dark:text-gray-300">
            <input
              type="radio"
              name="boardSettings"
              value={board.id}
              bind:group={selectedId}
              aria-label="{$LL.projectBoardSettingsFor()} {board.name}"
            />
            <span class="font-bold break-words">{board.name}</span>
            {#if board.isDefault}
              <span class="text-sm text-gray-600 dark:text-gray-400">{$LL.projectBoardDefault()}</span>
            {/if}
            {#if board.teamName}
              <span class="text-sm text-gray-600 dark:text-gray-400">{board.teamName}</span>
            {/if}
          </label>
          <div class="flex flex-wrap gap-2">
            {#if !board.isDefault}
              <HollowButton onClick={() => makeDefault(board)} testid="board-default">
                {$LL.projectBoardMakeDefault()}
              </HollowButton>
            {/if}
            <HollowButton
              onClick={() => (editing = { id: board.id, name: board.name, teamId: board.teamId ?? '' })}
              testid="board-edit"
            >
              {$LL.edit()}
            </HollowButton>
            {#if !board.isDefault}
              <HollowButton color="red" onClick={() => (deleting = board)} testid="board-delete">
                {$LL.delete()}
              </HollowButton>
            {/if}
          </div>
        </li>
      {/each}
    </ul>
  {/if}
</div>

{#if editing}
  <Modal
    closeModal={() => (editing = null)}
    ariaLabel={editing.id ? $LL.projectBoardEdit() : $LL.projectBoardCreate()}
    widthClasses="md:w-1/2"
  >
    <form onsubmit={save} class="space-y-4">
      <div>
        <label class="mb-2 block font-bold text-gray-700 dark:text-gray-400" for="boardName">
          {$LL.projectBoardName()}
        </label>
        <TextInput bind:value={editing.name} id="boardName" maxlength={100} required />
      </div>
      {#if teams.length}
        <div>
          <label class="mb-2 block font-bold text-gray-700 dark:text-gray-400" for="boardTeam">
            {$LL.sprintTeam()}
          </label>
          <SelectInput bind:value={editing.teamId} id="boardTeam">
            <option value="">{$LL.sprintTeamNone()}</option>
            {#each teams as team (team.id)}
              <option value={team.id}>{team.name}</option>
            {/each}
          </SelectInput>
        </div>
      {/if}
      <div class="text-right">
        <SolidButton type="submit" disabled={saving || editing.name.trim() === ''} testid="board-save">
          {$LL.save()}
        </SolidButton>
      </div>
    </form>
  </Modal>
{/if}

{#if deleting}
  <DeleteConfirmation
    toggleDelete={() => (deleting = null)}
    handleDelete={remove}
    confirmText={$LL.projectBoardDeleteConfirm()}
    confirmBtnText={$LL.delete()}
  />
{/if}
