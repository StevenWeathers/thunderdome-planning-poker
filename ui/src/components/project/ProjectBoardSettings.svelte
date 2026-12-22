<script lang="ts">
  import { onMount } from 'svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import { itemLookupName } from '../workitem/itemLookups';
  import LL from '../../i18n/i18n-svelte';
  import { PL } from './projectWords';
  import { useProjectFeatures } from './projectFeatures';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { BoardColumnMode, BoardSettings, ItemLookup } from '../../types/workitem';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    projectId: string;
    /** the board whose settings are edited, the default board when empty */
    boardId?: string;
  }

  let { xfetch, notifications, projectId, boardId = '' }: Props = $props();

  const featureOn = useProjectFeatures();

  const defaultDays = 14;
  const maxDays = 365;

  let loaded = $state(false);
  // saved along with the days, as saving without it would put it back to the default
  let columnMode: BoardColumnMode = 'category';
  let hide = $state(true);
  let days = $state(String(defaultDays));
  let statuses = $state<ItemLookup[]>([]);
  let backlogStatusIds = $state<string[]>([]);
  let saving = $state(false);

  const url = $derived(
    boardId
      ? `/api/projects/${projectId}/boards/${boardId}/settings`
      : `/api/projects/${projectId}/board-settings`,
  );
  const daysNumber = $derived(Number(days));
  const daysValid = $derived(!hide || (Number.isInteger(daysNumber) && daysNumber >= 1 && daysNumber <= maxDays));
  // only To do statuses can be backlog ones, and a hidden one is only listed while it is
  const toDo = $derived(
    statuses.filter(status => status.category === 'todo' && (!status.hidden || backlogStatusIds.includes(status.id))),
  );
  // work that is ready to start needs a status of its own
  const noneReady = $derived(
    backlogStatusIds.length > 0 && !toDo.some(status => !status.hidden && !backlogStatusIds.includes(status.id)),
  );

  onMount(() => {
    Promise.all([
      xfetch(url).then(res => res.json()),
      xfetch(`/api/projects/${projectId}/item-options`).then(res => res.json()),
    ])
      .then(([result, options]) => {
        const settings = result.data as BoardSettings;
        statuses = options.data?.statuses ?? [];
        backlogStatusIds = settings.backlogStatusIds ?? [];
        const saved = settings.hideDoneAfterDays ?? defaultDays;
        columnMode = settings.columnMode;
        hide = saved > 0;
        days = String(saved || defaultDays);
        loaded = true;
      })
      .catch(() => notifications.danger($LL.boardSettingsLoadError()));
  });

  function save(event: SubmitEvent) {
    event.preventDefault();
    if (saving || !daysValid || noneReady) {
      return;
    }
    saving = true;

    // 0 is never
    const body: BoardSettings = {
      columnMode,
      hideDoneAfterDays: hide ? daysNumber : 0,
      backlogStatusIds: [...backlogStatusIds],
    };
    xfetch(url, { method: 'PUT', body })
      .then(() => notifications.success($LL.boardSettingsSaved()))
      .catch(() => notifications.danger($LL.boardSettingsSaveError()))
      .finally(() => (saving = false));
  }
</script>

<div class="mb-8 rounded-lg bg-white p-4 shadow dark:bg-gray-800 md:p-6" data-testid="project-board-settings">
  <h2 class="mb-2 text-xl font-semibold font-rajdhani uppercase dark:text-white">{$LL.boardSettingsTitle()}</h2>

  {#if loaded}
    <form onsubmit={save} class="space-y-5">
      <div>
        <label class="flex items-center gap-2 font-bold text-gray-700 dark:text-gray-300">
          <input type="checkbox" bind:checked={hide} data-testid="board-settings-hide-done" />
          {$LL.boardSettingsHideDone()}
        </label>
        <p class="ms-6 text-sm text-gray-600 dark:text-gray-400">{$PL.boardSettingsHideDoneHint()}</p>
        {#if hide}
          <div class="ms-6 mt-2 max-w-xs">
            <label class="mb-2 block font-bold text-gray-700 dark:text-gray-400" for="boardHideDoneDays">
              {$LL.boardSettingsHideDoneDays()}
            </label>
            <TextInput
              bind:value={days}
              id="boardHideDoneDays"
              type="number"
              min="1"
              max={maxDays}
              required
              data-testid="board-settings-days"
            />
          </div>
        {/if}
      </div>

      {#if toDo.length}
        <fieldset data-testid="board-settings-backlog">
          <legend class="font-bold text-gray-700 dark:text-gray-300">{$LL.boardSettingsBacklogStatuses()}</legend>
          <p class="mb-2 text-sm text-gray-600 dark:text-gray-400">{featureOn('backlog') ? $PL.boardSettingsBacklogStatusesHint() : $PL.boardSettingsBacklogStatusesHintUnplanned()}</p>
          <div class="flex flex-wrap gap-x-5 gap-y-2">
            {#each toDo as status (status.id)}
              <label class="flex items-center gap-2 text-gray-700 dark:text-gray-300">
                <input type="checkbox" value={status.id} bind:group={backlogStatusIds} />
                {itemLookupName(status, 'statuses', $LL)}
              </label>
            {/each}
          </div>
          {#if noneReady}
            <p class="mt-2 text-sm text-red-700 dark:text-red-300" role="alert">
              {$LL.boardSettingsBacklogStatusesAll()}
            </p>
          {/if}
        </fieldset>
      {/if}

      <SolidButton type="submit" disabled={saving || !daysValid || noneReady} testid="board-settings-save">
        {$LL.save()}
      </SolidButton>
    </form>
  {/if}
</div>
