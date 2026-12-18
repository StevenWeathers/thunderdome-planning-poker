<script lang="ts">
  import { onMount, untrack } from 'svelte';
  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import LL from '../../i18n/i18n-svelte';
  import { apiErrorCode } from '../workitem/itemLookups';
  import { currentQuarter, periodQuarter, quarterOptions, quarterRange } from '../objective/objectiveScope';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { Goal, GoalObjective } from '../../types/goal';

  interface Props {
    /** the goal being edited, null to add one */
    goal?: Goal | null;
    organizationId: string;
    toggleClose: () => void;
    handleSaved: () => void;
    xfetch: ApiClient;
    notifications: NotificationService;
  }

  let { goal = null, organizationId, toggleClose, handleSaved, xfetch, notifications }: Props = $props();

  const initial = untrack(() => goal);
  const initialQuarter = initial ? periodQuarter(initial.periodStart, initial.periodEnd) : currentQuarter();

  let title = $state(initial?.title ?? '');
  let description = $state(initial?.description ?? '');
  let objectiveId = $state(initial?.objectiveId ?? '');
  let visibility = $state<string>(initial?.visibility ?? 'leads');
  let kind = $state<string>(initialQuarter ? 'quarter' : 'custom');
  let quarter = $state(initialQuarter || currentQuarter());
  let start = $state(initial?.periodStart ?? '');
  let end = $state(initial?.periodEnd ?? '');
  let saving = $state(false);
  let objectives = $state.raw<GoalObjective[]>([]);
  let focusInput: any;

  const quarters = $derived.by(() => {
    const options = quarterOptions();
    return options.includes(quarter) ? options : [quarter, ...options];
  });
  // what it already rolls up to stays on offer, even without OKRs
  const choices = $derived(
    initial?.objectiveId && !objectives.some(o => o.id === initial.objectiveId)
      ? [{ id: initial.objectiveId, title: initial.objectiveTitle, scopeName: '' }, ...objectives]
      : objectives,
  );

  function onSubmit(event: Event) {
    event.preventDefault();
    saving = true;
    const range = kind === 'quarter' ? quarterRange(quarter) : { from: start, to: end };
    const path = `/api/organizations/${organizationId}/goals`;

    xfetch(initial ? `${path}/${initial.id}` : path, {
      method: initial ? 'PUT' : 'POST',
      body: {
        title,
        description,
        objectiveId,
        visibility,
        periodKind: kind,
        periodStart: range?.from ?? '',
        periodEnd: range?.to ?? '',
      },
    })
      .then(() => {
        notifications.success($LL.goalSaved());
        handleSaved();
      })
      .catch(async error => {
        saving = false;
        const code = await apiErrorCode(error);
        const problems: Record<string, () => string> = {
          GOAL_INVALID: $LL.goalInvalid,
          GOAL_FULL: $LL.goalFull,
          GOAL_ROLL_UP_UNAVAILABLE: $LL.goalRollUpUnavailable,
        };
        notifications.danger((problems[code] ?? $LL.goalSaveError)());
      });
  }

  const formTitle = $derived(goal ? $LL.goalEdit() : $LL.goalAdd());
  const labelClass = 'block text-gray-700 font-bold mb-2 dark:text-gray-400';
  const fieldClass =
    'w-full rounded border border-gray-300 bg-white px-4 py-2 text-gray-700 focus:border-indigo-500 focus:outline-none dark:border-gray-700 dark:bg-gray-900 dark:text-gray-300';

  onMount(() => {
    focusInput?.focus();
    xfetch(`/api/organizations/${organizationId}/goal-objectives`)
      .then(res => res.json())
      .then(result => (objectives = result.data))
      .catch(() => {});
  });
</script>

<Modal closeModal={toggleClose} ariaLabel={formTitle} widthClasses="md:w-2/3 lg:w-1/2">
  <form onsubmit={onSubmit} name="goal" class="space-y-4">
    <div>
      <label class={labelClass} for="goalTitle">{$LL.goal()}</label>
      <TextInput bind:value={title} bind:this={focusInput} id="goalTitle" maxlength={200} required />
    </div>
    <div>
      <label class={labelClass} for="goalDescription">{$LL.description()}</label>
      <textarea class={fieldClass} bind:value={description} id="goalDescription" rows="3" maxlength="4000"></textarea>
    </div>
    <div class="grid gap-4 md:grid-cols-2">
      <div>
        <label class={labelClass} for="goalVisibility">{$LL.goalSharedWith()}</label>
        <SelectInput bind:value={visibility} id="goalVisibility">
          <option value="leads">{$LL.goalSharedLeads()}</option>
          <option value="team">{$LL.goalSharedTeam()}</option>
          <option value="organization">{$LL.goalSharedOrganization()}</option>
        </SelectInput>
      </div>
      {#if choices.length > 0}
        <div>
          <label class={labelClass} for="goalObjective">{$LL.objectiveParent()}</label>
          <SelectInput bind:value={objectiveId} id="goalObjective">
            <option value="">{$LL.objectiveNoParent()}</option>
            {#each choices as other (other.id)}
              <option value={other.id}>{other.scopeName ? `${other.scopeName}: ` : ''}{other.title}</option>
            {/each}
          </SelectInput>
        </div>
      {/if}
    </div>
    <fieldset class="grid gap-4 md:grid-cols-2">
      <legend class={labelClass}>{$LL.objectivePeriod()}</legend>
      <div>
        <label class="sr-only" for="goalPeriodKind">{$LL.objectivePeriod()}</label>
        <SelectInput bind:value={kind} id="goalPeriodKind">
          <option value="quarter">{$LL.objectivePeriodQuarter()}</option>
          <option value="custom">{$LL.objectivePeriodCustom()}</option>
        </SelectInput>
      </div>
      {#if kind === 'quarter'}
        <div>
          <label class="sr-only" for="goalQuarter">{$LL.objectivePeriodQuarter()}</label>
          <SelectInput bind:value={quarter} id="goalQuarter">
            {#each quarters as option (option)}
              <option value={option}>{option.replace('-', ' ')}</option>
            {/each}
          </SelectInput>
        </div>
      {:else}
        <div class="grid grid-cols-2 gap-2">
          <input class={fieldClass} type="date" bind:value={start} aria-label={$LL.objectivePeriodStart()} required />
          <input class={fieldClass} type="date" bind:value={end} aria-label={$LL.objectivePeriodEnd()} required />
        </div>
      {/if}
    </fieldset>

    <div class="text-right">
      <SolidButton type="submit" disabled={saving || title.trim() === ''} testid="goal-save">{$LL.save()}</SolidButton>
    </div>
  </form>
</Modal>
