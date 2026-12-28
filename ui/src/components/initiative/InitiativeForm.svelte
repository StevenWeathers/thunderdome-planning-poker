<script lang="ts">
  import { onMount, untrack } from 'svelte';
  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import RiskPicker from '../risk/RiskPicker.svelte';
  import { AppConfig } from '../../config';
  import LL from '../../i18n/i18n-svelte';
  import { apiErrorCode } from '../workitem/itemLookups';
  import { loadObjectivePeople, type ObjectivePerson } from '../objective/objectiveScope';
  import { initiativeErrorKey, initiativeStatusKey } from './initiativeLabels';
  import { initiativeStatuses, quarterRange, currentQuarter } from './initiativeScope';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { Initiative } from '../../types/initiative';

  interface Props {
    /** the initiative being edited, null to create one */
    initiative?: Initiative | null;
    /** the API path of the owner of the initiatives */
    apiPrefix: string;

    toggleClose: () => void;
    handleSaved: (initiative: Initiative) => void;
    xfetch: ApiClient;
    notifications: NotificationService;
  }

  let { initiative = null, apiPrefix, toggleClose, handleSaved, xfetch, notifications }: Props = $props();

  const initial = untrack(() => initiative);
  // a new initiative starts as the current quarter, which is a usual span for one
  const quarter = quarterRange(currentQuarter());

  let title = $state(initial?.title ?? '');
  let description = $state(initial?.description ?? '');
  let ownerId = $state(initial?.ownerId ?? '');
  let status = $state<string>(initial?.status ?? 'planned');
  let start = $state(initial?.startDate ?? quarter?.from ?? '');
  let end = $state(initial?.endDate ?? quarter?.to ?? '');
  let saving = $state(false);
  let riskIds: string[] = [];
  let people = $state<ObjectivePerson[]>([]);
  let focusInput: any;

  const invalidDates = $derived(!start || !end || end < start);

  function onSubmit(event: Event) {
    event.preventDefault();
    saving = true;

    xfetch(initial ? `${apiPrefix}/initiatives/${initial.id}` : `${apiPrefix}/initiatives`, {
      method: initial ? 'PUT' : 'POST',
      body: { title, description, ownerId, status, startDate: start, endDate: end },
    })
      .then(res => res.json())
      .then(async result => {
        if (status === 'at_risk' && riskIds.length > 0) {
          // the initiative is saved by now, so a link that fails is told of and doesn't undo it
          await Promise.all(
            riskIds.map(riskId =>
              xfetch(`${apiPrefix}/initiatives/${result.data.id}/risks`, { method: 'POST', body: { riskId } }),
            ),
          ).catch(() => notifications.danger($LL.linkedRiskError()));
        }
        notifications.success($LL.initiativeSaved());
        handleSaved(result.data);
      })
      .catch(async error => {
        saving = false;
        const key = initiativeErrorKey(await apiErrorCode(error));
        notifications.danger(key ? $LL[key]() : $LL.initiativeSaveError());
      });
  }

  const formTitle = $derived(initiative ? $LL.initiativeEdit() : $LL.initiativeCreate());
  const labelClass = 'block text-gray-700 font-bold mb-2 dark:text-gray-400';
  const fieldClass =
    'w-full rounded border border-gray-300 bg-white px-4 py-2 text-gray-700 focus:border-indigo-500 focus:outline-none dark:border-gray-700 dark:bg-gray-900 dark:text-gray-300';

  onMount(() => {
    focusInput?.focus();
    loadObjectivePeople(xfetch, apiPrefix)
      .then(loaded => (people = loaded))
      .catch(() => {});
  });
</script>

<Modal closeModal={toggleClose} ariaLabel={formTitle} widthClasses="md:w-2/3 lg:w-1/2">
  <form onsubmit={onSubmit} name="initiative" class="space-y-4">
    <div>
      <label class={labelClass} for="initiativeTitle">{$LL.initiative()}</label>
      <TextInput bind:value={title} bind:this={focusInput} id="initiativeTitle" maxlength={200} required />
    </div>
    <div>
      <label class={labelClass} for="initiativeDescription">{$LL.description()}</label>
      <textarea class={fieldClass} bind:value={description} id="initiativeDescription" rows="3" maxlength="4000"
      ></textarea>
    </div>
    <div class="grid gap-4 md:grid-cols-2">
      <div>
        <label class={labelClass} for="initiativeOwner">{$LL.initiativeOwner()}</label>
        <SelectInput bind:value={ownerId} id="initiativeOwner">
          <option value="">{$LL.initiativeNoOwner()}</option>
          {#each people as person (person.id)}
            <option value={person.id}>{person.name}</option>
          {/each}
        </SelectInput>
      </div>
      <div>
        <label class={labelClass} for="initiativeStatus">{$LL.initiativeStatus()}</label>
        <SelectInput bind:value={status} id="initiativeStatus">
          {#each initiativeStatuses as option (option)}
            <option value={option}>{$LL[initiativeStatusKey(option)]()}</option>
          {/each}
        </SelectInput>
      </div>
    </div>
    <div class="grid gap-4 md:grid-cols-2">
      <div>
        <label class={labelClass} for="initiativeStart">{$LL.initiativeStartDate()}</label>
        <input class={fieldClass} type="date" bind:value={start} id="initiativeStart" required data-testid="initiative-start" />
      </div>
      <div>
        <label class={labelClass} for="initiativeEnd">{$LL.initiativeEndDate()}</label>
        <input class={fieldClass} type="date" bind:value={end} id="initiativeEnd" required data-testid="initiative-end" />
      </div>
    </div>

    {#if AppConfig.FeatureRisks && status === 'at_risk'}
      <RiskPicker {xfetch} {notifications} {apiPrefix} onChange={ids => (riskIds = ids)} />
    {/if}

    <div class="text-right">
      <SolidButton type="submit" disabled={saving || title.trim() === '' || invalidDates} testid="initiative-save">
        {$LL.save()}
      </SolidButton>
    </div>
  </form>
</Modal>
