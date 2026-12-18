<script lang="ts">
  import { onMount, untrack } from 'svelte';
  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import LL from '../../i18n/i18n-svelte';
  import { apiErrorCode } from '../workitem/itemLookups';
  import { objectiveErrorKey, sourceKey } from './objectiveLabels';
  import { keyResultSources } from './objectiveScope';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { KeyResult } from '../../types/objective';

  interface Props {
    /** the key result being edited, null to add one */
    keyResult?: KeyResult | null;
    /** the API path of the objective */
    objectivePrefix: string;
    toggleClose: () => void;
    handleSaved: () => void;
    xfetch: ApiClient;
    notifications: NotificationService;
    /** only key results moved by hand are on offer */
    manualOnly?: boolean;
  }

  let { keyResult = null, objectivePrefix, toggleClose, handleSaved, xfetch, notifications, manualOnly = false }: Props = $props();

  const initial = untrack(() => keyResult);
  let title = $state(initial?.title ?? '');
  let source = $state<string>(initial?.source ?? 'manual');
  let unit = $state(initial?.unit ?? '');
  let startValue = $state(initial?.source === 'manual' ? (initial?.startValue ?? 0) : 0);
  let targetValue = $state(initial?.source === 'manual' ? (initial?.targetValue ?? 100) : 100);
  let currentValue = $state(initial?.source === 'manual' ? (initial?.currentValue ?? 0) : 0);
  let saving = $state(false);
  let focusInput: any;

  const manual = $derived(source === 'manual');

  function onSubmit(event: Event) {
    event.preventDefault();
    saving = true;

    xfetch(
      initial ? `${objectivePrefix}/key-results/${initial.id}` : `${objectivePrefix}/key-results`,
      {
        method: initial ? 'PUT' : 'POST',
        body: {
          title,
          source,
          unit: manual ? unit : '',
          startValue: manual ? Number(startValue) : 0,
          targetValue: manual ? Number(targetValue) : 100,
          currentValue: manual ? Number(currentValue) : 0,
        },
      },
    )
      .then(() => {
        notifications.success($LL.keyResultSaved());
        handleSaved();
      })
      .catch(async error => {
        saving = false;
        const key = objectiveErrorKey(await apiErrorCode(error));
        notifications.danger(key ? $LL[key]() : $LL.keyResultSaveError());
      });
  }

  const formTitle = $derived(keyResult ? $LL.keyResultEdit() : $LL.keyResultAdd());
  const labelClass = 'block text-gray-700 font-bold mb-2 dark:text-gray-400';
  const fieldClass =
    'w-full rounded border border-gray-300 bg-white px-4 py-2 text-gray-700 focus:border-indigo-500 focus:outline-none dark:border-gray-700 dark:bg-gray-900 dark:text-gray-300';

  onMount(() => focusInput?.focus());
</script>

<Modal closeModal={toggleClose} ariaLabel={formTitle} widthClasses="md:w-2/3 lg:w-1/2">
  <form onsubmit={onSubmit} name="keyResult" class="space-y-4">
    <div>
      <label class={labelClass} for="keyResultTitle">{$LL.keyResultTitle()}</label>
      <TextInput bind:value={title} bind:this={focusInput} id="keyResultTitle" maxlength={200} required />
    </div>
    {#if !manualOnly}
    <div>
      <label class={labelClass} for="keyResultSource">{$LL.keyResultSource()}</label>
      <SelectInput bind:value={source} id="keyResultSource">
        {#each keyResultSources as option (option)}
          <option value={option}>{$LL[sourceKey(option)]()}</option>
        {/each}
      </SelectInput>
      {#if !manual}
        <p class="mt-1 text-sm text-gray-600 dark:text-gray-400">{$LL.keyResultComputedHint()}</p>
      {/if}
    </div>
    {/if}
    {#if manual}
      <div class="grid gap-4 md:grid-cols-4">
        <div>
          <label class={labelClass} for="keyResultStart">{$LL.keyResultStart()}</label>
          <input class={fieldClass} type="number" step="any" bind:value={startValue} id="keyResultStart" required />
        </div>
        <div>
          <label class={labelClass} for="keyResultCurrent">{$LL.keyResultCurrent()}</label>
          <input class={fieldClass} type="number" step="any" bind:value={currentValue} id="keyResultCurrent" required />
        </div>
        <div>
          <label class={labelClass} for="keyResultTarget">{$LL.keyResultTarget()}</label>
          <input class={fieldClass} type="number" step="any" bind:value={targetValue} id="keyResultTarget" required />
        </div>
        <div>
          <label class={labelClass} for="keyResultUnit">{$LL.keyResultUnit()}</label>
          <TextInput bind:value={unit} id="keyResultUnit" maxlength={20} />
        </div>
      </div>
    {/if}

    <div class="text-right">
      <SolidButton type="submit" disabled={saving || title.trim() === ''} testid="key-result-save">
        {$LL.save()}
      </SolidButton>
    </div>
  </form>
</Modal>
