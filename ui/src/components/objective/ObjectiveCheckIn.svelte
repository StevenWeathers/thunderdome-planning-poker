<script lang="ts">
  import { onMount, untrack } from 'svelte';
  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import RiskPicker from '../risk/RiskPicker.svelte';
  import { AppConfig } from '../../config';
  import LL from '../../i18n/i18n-svelte';
  import { apiErrorCode } from '../workitem/itemLookups';
  import { objectiveErrorKey, statusKey } from './objectiveLabels';
  import { formatValue, objectiveStatuses } from './objectiveScope';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { ObjectiveDetail } from '../../types/objective';

  interface Props {
    /** an objective or a personal goal */
    objective: Pick<ObjectiveDetail, 'status' | 'keyResults'>;
    /** the API path of the objective */
    objectivePrefix: string;
    toggleClose: () => void;
    handleSaved: () => void;
    xfetch: ApiClient;
    notifications: NotificationService;
  }

  let { objective, objectivePrefix, toggleClose, handleSaved, xfetch, notifications }: Props = $props();

  const manual = untrack(() => objective.keyResults.filter(keyResult => keyResult.source === 'manual'));
  let status = $state<string>(untrack(() => objective.status));
  let note = $state('');
  let values = $state<Record<string, number>>(
    Object.fromEntries(manual.map(keyResult => [keyResult.id, keyResult.currentValue])),
  );
  let saving = $state(false);
  let riskIds: string[] = [];
  // an objective has the registers of its owner to pick from, a personal goal none
  const riskOwner = $derived(objectivePrefix.match(/^(.*)\/objectives\/[^/]+$/)?.[1]);
  let focusInput: any;

  function onSubmit(event: Event) {
    event.preventDefault();
    saving = true;

    xfetch(`${objectivePrefix}/updates`, {
      method: 'POST',
      body: {
        status,
        note,
        ...(status === 'at_risk' && riskIds.length > 0 && { riskIds }),
        // only what was moved is recorded
        keyResults: manual
          .filter(keyResult => Number(values[keyResult.id]) !== keyResult.currentValue)
          .map(keyResult => ({ keyResultId: keyResult.id, value: Number(values[keyResult.id]) })),
      },
    })
      .then(() => {
        notifications.success($LL.objectiveCheckInSaved());
        handleSaved();
      })
      .catch(async error => {
        saving = false;
        const key = objectiveErrorKey(await apiErrorCode(error));
        notifications.danger(key ? $LL[key]() : $LL.objectiveCheckInError());
      });
  }

  const labelClass = 'block text-gray-700 font-bold mb-2 dark:text-gray-400';
  const fieldClass =
    'w-full rounded border border-gray-300 bg-white px-4 py-2 text-gray-700 focus:border-indigo-500 focus:outline-none dark:border-gray-700 dark:bg-gray-900 dark:text-gray-300';

  onMount(() => focusInput?.focus());
</script>

<Modal closeModal={toggleClose} ariaLabel={$LL.objectiveCheckIn()} widthClasses="md:w-2/3 lg:w-1/2">
  <form onsubmit={onSubmit} name="checkIn" class="space-y-4">
    <h2 class="text-2xl font-semibold font-rajdhani uppercase dark:text-white">{$LL.objectiveCheckIn()}</h2>
    <div>
      <label class={labelClass} for="checkInStatus">{$LL.objectiveStatus()}</label>
      <SelectInput bind:value={status} bind:this={focusInput} id="checkInStatus">
        {#each objectiveStatuses as option (option)}
          <option value={option}>{$LL[statusKey(option)]()}</option>
        {/each}
      </SelectInput>
    </div>
    {#each manual as keyResult (keyResult.id)}
      <div>
        <label class={labelClass} for="checkIn-{keyResult.id}">
          {keyResult.title}
          <span class="font-normal text-gray-600 dark:text-gray-400">
            ({formatValue(keyResult.startValue)} → {formatValue(keyResult.targetValue)}
            {keyResult.unit})
          </span>
        </label>
        <input
          class={fieldClass}
          type="number"
          step="any"
          bind:value={values[keyResult.id]}
          id="checkIn-{keyResult.id}"
          required
        />
      </div>
    {/each}
    <div>
      <label class={labelClass} for="checkInNote">{$LL.objectiveCheckInNote()}</label>
      <textarea class={fieldClass} bind:value={note} id="checkInNote" rows="3" maxlength="2000"></textarea>
    </div>
    {#if AppConfig.FeatureRisks && status === 'at_risk' && riskOwner}
      <RiskPicker {xfetch} {notifications} apiPrefix={riskOwner} onChange={ids => (riskIds = ids)} />
    {/if}
    <div class="text-right">
      <SolidButton type="submit" disabled={saving} testid="objective-check-in-save">{$LL.save()}</SolidButton>
    </div>
  </form>
</Modal>
