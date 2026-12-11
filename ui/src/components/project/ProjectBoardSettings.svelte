<script lang="ts">
  import { onMount } from 'svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { BoardColumnMode, BoardSettings } from '../../types/workitem';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    projectId: string;
  }

  let { xfetch, notifications, projectId }: Props = $props();

  const defaultDays = 14;
  const maxDays = 365;

  let loaded = $state(false);
  // saved along with the days, as saving without it would put it back to the default
  let columnMode: BoardColumnMode = 'category';
  let hide = $state(true);
  let days = $state(String(defaultDays));
  let saving = $state(false);

  const url = $derived(`/api/projects/${projectId}/board-settings`);
  const daysNumber = $derived(Number(days));
  const daysValid = $derived(!hide || (Number.isInteger(daysNumber) && daysNumber >= 1 && daysNumber <= maxDays));

  onMount(() => {
    xfetch(url)
      .then(res => res.json())
      .then(result => {
        const settings = result.data as BoardSettings;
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
    if (saving || !daysValid) {
      return;
    }
    saving = true;

    // 0 is never
    const body: BoardSettings = { columnMode, hideDoneAfterDays: hide ? daysNumber : 0 };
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
        <p class="ms-6 text-sm text-gray-600 dark:text-gray-400">{$LL.boardSettingsHideDoneHint()}</p>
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

      <SolidButton type="submit" disabled={saving || !daysValid} testid="board-settings-save">{$LL.save()}</SolidButton>
    </form>
  {/if}
</div>
