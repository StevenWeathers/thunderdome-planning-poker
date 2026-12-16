<script lang="ts">
  import { onMount, untrack } from 'svelte';
  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import LL from '../../i18n/i18n-svelte';
  import { apiErrorCode } from '../workitem/itemLookups';
  import { objectiveErrorKey } from './objectiveLabels';
  import {
    currentQuarter,
    loadObjectivePeople,
    periodQuarter,
    quarterOptions,
    quarterRange,
    type ObjectivePerson,
  } from './objectiveScope';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { Objective } from '../../types/objective';

  interface Props {
    /** the objective being edited, null to create one */
    objective?: Objective | null;
    /** the API path of the owner of the objectives */
    apiPrefix: string;

    toggleClose: () => void;
    handleSaved: (objective: Objective) => void;
    xfetch: ApiClient;
    notifications: NotificationService;
  }

  let { objective = null, apiPrefix, toggleClose, handleSaved, xfetch, notifications }: Props = $props();

  const initial = untrack(() => objective);
  const initialQuarter = initial ? periodQuarter(initial.periodStart, initial.periodEnd) : currentQuarter();

  let title = $state(initial?.title ?? '');
  let description = $state(initial?.description ?? '');
  let ownerId = $state(initial?.ownerId ?? '');
  let parentId = $state(initial?.parentId ?? '');
  let kind = $state<string>(initial ? (initialQuarter ? 'quarter' : 'custom') : 'quarter');
  let quarter = $state(initialQuarter || currentQuarter());
  let start = $state(initial?.periodStart ?? '');
  let end = $state(initial?.periodEnd ?? '');
  let saving = $state(false);
  // the people of the owner, one is accountable, and the objectives this one may roll up to
  let people = $state<ObjectivePerson[]>([]);
  let parents = $state<Objective[]>([]);
  let focusInput: any;

  // the quarters offered include the one being edited, whatever year it is in
  const quarters = $derived.by(() => {
    const options = quarterOptions();
    return options.includes(quarter) ? options : [quarter, ...options];
  });
  const choices = $derived(parents.filter(other => other.id !== initial?.id));

  function onSubmit(event: Event) {
    event.preventDefault();
    saving = true;
    const range = kind === 'quarter' ? quarterRange(quarter) : { from: start, to: end };

    xfetch(initial ? `${apiPrefix}/objectives/${initial.id}` : `${apiPrefix}/objectives`, {
      method: initial ? 'PUT' : 'POST',
      body: {
        title,
        description,
        ownerId,
        parentId,
        periodKind: kind,
        periodStart: range?.from ?? '',
        periodEnd: range?.to ?? '',
      },
    })
      .then(res => res.json())
      .then(result => {
        notifications.success($LL.objectiveSaved());
        handleSaved(result.data);
      })
      .catch(async error => {
        saving = false;
        const key = objectiveErrorKey(await apiErrorCode(error));
        notifications.danger(key ? $LL[key]() : $LL.objectiveSaveError());
      });
  }

  const formTitle = $derived(objective ? $LL.objectiveEdit() : $LL.objectiveCreate());
  const labelClass = 'block text-gray-700 font-bold mb-2 dark:text-gray-400';
  const fieldClass =
    'w-full rounded border border-gray-300 bg-white px-4 py-2 text-gray-700 focus:border-indigo-500 focus:outline-none dark:border-gray-700 dark:bg-gray-900 dark:text-gray-300';

  onMount(() => {
    focusInput?.focus();
    loadObjectivePeople(xfetch, apiPrefix)
      .then(loaded => (people = loaded))
      .catch(() => {});
    xfetch(`${apiPrefix}/objective-parents`)
      .then(res => res.json())
      .then(result => (parents = result.data))
      .catch(() => {});
  });
</script>

<Modal closeModal={toggleClose} ariaLabel={formTitle} widthClasses="md:w-2/3 lg:w-1/2">
  <form onsubmit={onSubmit} name="objective" class="space-y-4">
    <div>
      <label class={labelClass} for="objectiveTitle">{$LL.objective()}</label>
      <TextInput bind:value={title} bind:this={focusInput} id="objectiveTitle" maxlength={200} required />
    </div>
    <div>
      <label class={labelClass} for="objectiveDescription">{$LL.description()}</label>
      <textarea class={fieldClass} bind:value={description} id="objectiveDescription" rows="3" maxlength="4000"
      ></textarea>
    </div>
    <div class="grid gap-4 md:grid-cols-2">
      <div>
        <label class={labelClass} for="objectiveOwner">{$LL.objectiveOwner()}</label>
        <SelectInput bind:value={ownerId} id="objectiveOwner">
          <option value="">{$LL.objectiveNoOwner()}</option>
          {#each people as person (person.id)}
            <option value={person.id}>{person.name}</option>
          {/each}
        </SelectInput>
      </div>
      <div>
        <label class={labelClass} for="objectiveParent">{$LL.objectiveParent()}</label>
        <SelectInput bind:value={parentId} id="objectiveParent">
          <option value="">{$LL.objectiveNoParent()}</option>
          {#each choices as other (other.id)}
            <option value={other.id}>{other.scopeName}: {other.title}</option>
          {/each}
        </SelectInput>
      </div>
    </div>
    <fieldset class="grid gap-4 md:grid-cols-2">
      <legend class={labelClass}>{$LL.objectivePeriod()}</legend>
      <div>
        <label class="sr-only" for="objectivePeriodKind">{$LL.objectivePeriod()}</label>
        <SelectInput bind:value={kind} id="objectivePeriodKind">
          <option value="quarter">{$LL.objectivePeriodQuarter()}</option>
          <option value="custom">{$LL.objectivePeriodCustom()}</option>
        </SelectInput>
      </div>
      {#if kind === 'quarter'}
        <div>
          <label class="sr-only" for="objectiveQuarter">{$LL.objectivePeriodQuarter()}</label>
          <SelectInput bind:value={quarter} id="objectiveQuarter">
            {#each quarters as option (option)}
              <option value={option}>{option.replace('-', ' ')}</option>
            {/each}
          </SelectInput>
        </div>
      {:else}
        <div class="grid grid-cols-2 gap-2">
          <input
            class={fieldClass}
            type="date"
            bind:value={start}
            aria-label={$LL.objectivePeriodStart()}
            required
            data-testid="objective-start"
          />
          <input
            class={fieldClass}
            type="date"
            bind:value={end}
            aria-label={$LL.objectivePeriodEnd()}
            required
            data-testid="objective-end"
          />
        </div>
      {/if}
    </fieldset>

    <div class="text-right">
      <SolidButton type="submit" disabled={saving || title.trim() === ''} testid="objective-save">
        {$LL.save()}
      </SolidButton>
    </div>
  </form>
</Modal>
