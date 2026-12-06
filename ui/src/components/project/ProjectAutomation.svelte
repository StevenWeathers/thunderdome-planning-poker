<script lang="ts">
  import { onMount } from 'svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import { apiErrorCode } from '../workitem/itemLookups';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { ProjectAutomation } from '../../types/workitem';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    projectId: string;
  }

  let { xfetch, notifications, projectId }: Props = $props();

  const defaultDays = 30;
  const maxDays = 365;

  let loaded = $state(false);
  let people = $state<{ id: string; name: string }[]>([]);
  let archive = $state(false);
  let days = $state(String(defaultDays));
  let closeParent = $state(false);
  let assigneeId = $state('');
  let saving = $state(false);

  const url = $derived(`/api/projects/${projectId}/automation`);
  const daysNumber = $derived(Number(days));
  const daysValid = $derived(!archive || (Number.isInteger(daysNumber) && daysNumber >= 1 && daysNumber <= maxDays));
  const labelClass = 'block text-gray-700 font-bold mb-2 dark:text-gray-400';

  onMount(() => {
    Promise.all([
      xfetch(url).then(res => res.json()),
      xfetch(`/api/projects/${projectId}/assignable-users`).then(res => res.json()),
    ])
      .then(([result, assignable]) => {
        const automation = result.data as ProjectAutomation;
        archive = automation.archiveDoneAfterDays != null;
        days = String(automation.archiveDoneAfterDays ?? defaultDays);
        closeParent = automation.closeParentWhenDone;
        assigneeId = automation.defaultAssigneeId;
        people = assignable.data ?? [];
        loaded = true;
      })
      .catch(() => notifications.danger($LL.automationLoadError()));
  });

  function save(event: SubmitEvent) {
    event.preventDefault();
    if (saving || !daysValid) {
      return;
    }
    saving = true;

    const body: ProjectAutomation = {
      archiveDoneAfterDays: archive ? daysNumber : null,
      closeParentWhenDone: closeParent,
      defaultAssigneeId: assigneeId,
    };
    xfetch(url, { method: 'PUT', body })
      .then(() => notifications.success($LL.automationSaved()))
      .catch(async error => {
        const code = await apiErrorCode(error);
        notifications.danger(code === 'AUTOMATION_INVALID' ? $LL.automationInvalid() : $LL.automationSaveError());
      })
      .finally(() => (saving = false));
  }
</script>

<div class="mb-8 rounded-lg bg-white p-4 shadow dark:bg-gray-800 md:p-6" data-testid="project-automation">
  <h2 class="mb-2 text-xl font-semibold font-rajdhani uppercase dark:text-white">{$LL.automationTitle()}</h2>
  <p class="mb-4 text-gray-700 dark:text-gray-300">{$LL.automationDescription()}</p>

  {#if loaded}
    <form onsubmit={save} class="space-y-5">
      <div>
        <label class="flex items-center gap-2 font-bold text-gray-700 dark:text-gray-300">
          <input type="checkbox" bind:checked={archive} data-testid="automation-archive" />
          {$LL.automationArchive()}
        </label>
        <p class="ms-6 text-sm text-gray-600 dark:text-gray-400">{$LL.automationArchiveHint()}</p>
        {#if archive}
          <div class="ms-6 mt-2 max-w-xs">
            <label class={labelClass} for="automationDays">{$LL.automationArchiveDays()}</label>
            <TextInput
              bind:value={days}
              id="automationDays"
              type="number"
              min="1"
              max={maxDays}
              required
              data-testid="automation-days"
            />
          </div>
        {/if}
      </div>

      <div>
        <label class="flex items-center gap-2 font-bold text-gray-700 dark:text-gray-300">
          <input type="checkbox" bind:checked={closeParent} data-testid="automation-close-parent" />
          {$LL.automationCloseParent()}
        </label>
        <p class="ms-6 text-sm text-gray-600 dark:text-gray-400">{$LL.automationCloseParentHint()}</p>
      </div>

      <div class="max-w-md">
        <label class={labelClass} for="automationAssignee">{$LL.automationDefaultAssignee()}</label>
        <SelectInput bind:value={assigneeId} id="automationAssignee" data-testid="automation-assignee">
          <option value="">{$LL.automationNoAssignee()}</option>
          {#each people as person (person.id)}
            <option value={person.id}>{person.name}</option>
          {/each}
        </SelectInput>
        <p class="text-sm text-gray-600 dark:text-gray-400">{$LL.automationDefaultAssigneeHint()}</p>
      </div>

      <SolidButton type="submit" disabled={saving || !daysValid} testid="automation-save">{$LL.save()}</SolidButton>
    </form>
  {/if}
</div>
