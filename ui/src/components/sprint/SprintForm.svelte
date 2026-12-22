<script lang="ts">
  import { onMount, untrack } from 'svelte';
  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import LL from '../../i18n/i18n-svelte';
  import { PL } from '../project/projectWords';
  import { apiErrorCode } from '../workitem/itemLookups';
  import { suggestedEnd } from './cooldown';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { Sprint } from '../../types/sprint';
  import type { ProjectTeam } from '../../types/project';

  interface Props {
    /** the sprint being edited, null to create one */
    sprint?: Sprint | null;
    /** the name a new sprint starts with */
    suggestedName?: string;
    /** the day a new sprint of a team is suggested to start */
    suggestStart?: (teamId: string) => string | undefined;
    /** the sprint last started, whose length a new end date is suggested to give */
    previous?: Sprint;
    /** how long it is suggested to be when there is none before it */
    defaultDays?: number;
    projectPrefix: string;
    toggleClose: () => void;
    handleSaved: () => void;
    xfetch: ApiClient;
    notifications: NotificationService;
  }

  let {
    sprint = null,
    suggestedName = '',
    suggestStart,
    previous,
    defaultDays,
    projectPrefix,
    toggleClose,
    handleSaved,
    xfetch,
    notifications,
  }: Props = $props();

  const initial = untrack(() => sprint);
  let name = $state(initial?.name ?? untrack(() => suggestedName));
  let goal = $state(initial?.goal ?? '');
  let teamId = $state(initial?.teamId ?? '');
  // a new one takes the suggestion for its team, which can be typed over
  let typedStartDate = $state<string>();
  const startDate = $derived(typedStartDate ?? (initial ? initial.startDate : (suggestStart?.(teamId) ?? '')));
  // a new start date brings an end date with it, leaving alone one that was saved or typed
  let typedEndDate = $state<string>();
  const endDate = $derived(
    typedEndDate ??
      (initial?.endDate ||
        (startDate && startDate !== initial?.startDate ? suggestedEnd(startDate, previous, defaultDays) : '')),
  );
  // the teams taking part in the project, none for a team's own
  let teams = $state<ProjectTeam[]>([]);
  let saving = $state(false);
  let focusInput: any;

  // a sprint that has started stays with its team
  const teamLocked = !!initial && initial.state !== 'planned';

  // a running sprint keeps both its dates
  const datesRequired = initial?.state === 'active';

  function onSubmit(event: Event) {
    event.preventDefault();
    saving = true;

    xfetch(initial ? `${projectPrefix}/sprints/${initial.id}` : `${projectPrefix}/sprints`, {
      method: initial ? 'PUT' : 'POST',
      body: { name, goal, teamId: teamLocked ? (initial?.teamId ?? '') : teamId, startDate, endDate },
    })
      .then(() => {
        notifications.success($PL.sprintSaved());
        handleSaved();
      })
      .catch(async error => {
        saving = false;
        const code = await apiErrorCode(error);
        if (code === 'SPRINT_EXISTS') {
          notifications.danger($PL.sprintExists());
        } else if (code === 'SPRINT_INVALID') {
          notifications.danger($LL.sprintDatesInvalid());
        } else {
          notifications.danger($PL.sprintSaveError());
        }
      });
  }

  const formTitle = $derived(sprint ? $PL.sprintEdit() : $PL.sprintCreate());
  const labelClass = 'block text-gray-700 font-bold mb-2 dark:text-gray-400';

  onMount(() => {
    focusInput?.focus();
    xfetch(`${projectPrefix}/teams`)
      .then(res => res.json())
      .then(result => (teams = result.data ?? []))
      .catch(() => {});
  });
</script>

<Modal closeModal={toggleClose} ariaLabel={formTitle} widthClasses="md:w-1/2">
  <form onsubmit={onSubmit} name="sprint" class="space-y-4">
    <div>
      <label class={labelClass} for="sprintName">{$LL.releaseName()}</label>
      <TextInput bind:value={name} bind:this={focusInput} id="sprintName" maxlength={100} required />
    </div>
    <div>
      <label class={labelClass} for="sprintGoal">{$LL.sprintGoal()}</label>
      <textarea
        class="w-full rounded border border-gray-300 bg-white px-4 py-2 text-gray-700 focus:border-indigo-500 focus:outline-none dark:border-gray-700 dark:bg-gray-900 dark:text-gray-300"
        bind:value={goal}
        id="sprintGoal"
        rows="3"
        maxlength="2000"></textarea>
    </div>
    {#if teams.length}
      <div>
        <label class={labelClass} for="sprintTeam">{$LL.sprintTeam()}</label>
        <SelectInput bind:value={teamId} id="sprintTeam" disabled={teamLocked}>
          <option value="">{$LL.sprintTeamNone()}</option>
          {#each teams as team (team.id)}
            <option value={team.id}>{team.name}</option>
          {/each}
        </SelectInput>
      </div>
    {/if}
    <div class="grid gap-4 sm:grid-cols-2">
      <div>
        <label class={labelClass} for="sprintStartDate">{$LL.workItemStartDate()}</label>
        <TextInput
          bind:value={() => startDate, value => (typedStartDate = value)}
          id="sprintStartDate"
          type="date"
          required={datesRequired}
        />
      </div>
      <div>
        <label class={labelClass} for="sprintEndDate">{$LL.workItemEndDate()}</label>
        <TextInput
          bind:value={() => endDate, value => (typedEndDate = value)}
          id="sprintEndDate"
          type="date"
          min={startDate || undefined}
          required={datesRequired}
        />
      </div>
    </div>
    <div class="text-right">
      <SolidButton type="submit" disabled={saving || name.trim() === ''} testid="sprint-save">
        {$LL.save()}
      </SolidButton>
    </div>
  </form>
</Modal>
