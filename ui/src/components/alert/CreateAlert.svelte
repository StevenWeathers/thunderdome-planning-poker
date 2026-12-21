<script lang="ts">
  import Modal from '../global/Modal.svelte';
  import LL from '../../i18n/i18n-svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import Checkbox from '../forms/Checkbox.svelte';
  import { onMount, untrack } from 'svelte';
  import { scheduleTime } from './alertSchedule';
  import { getTimezoneName } from '../../dateUtils';
  import { toLocalInput } from '../workitem/incident';

  interface Props {
    toggleCreate?: any;
    handleCreate?: any;
    toggleUpdate?: any;
    handleUpdate?: any;
    alertId?: string;
    alertName?: string;
    alertType?: string;
    content?: string;
    active?: boolean;
    registeredOnly?: boolean;
    allowDismiss?: boolean;
    startsAt?: string | null;
    endsAt?: string | null;
  }

  let {
    toggleCreate = () => {},
    handleCreate = () => {},
    toggleUpdate = () => {},
    handleUpdate = () => {},
    alertId = '',
    alertName = $bindable(''),
    alertType = $bindable(''),
    content = $bindable(''),
    active = $bindable(true),
    registeredOnly = $bindable(false),
    allowDismiss = $bindable(true),
    startsAt = null,
    endsAt = null,
  }: Props = $props();

  const alertTypes = ['ERROR', 'INFO', 'NEW', 'SUCCESS', 'WARNING'];

  let startsInput = $state(untrack(() => toLocalInput(startsAt)));
  let endsInput = $state(untrack(() => toLocalInput(endsAt)));

  let starts = $derived(scheduleTime(startsInput, startsAt));
  let ends = $derived(scheduleTime(endsInput, endsAt));
  let endBeforeStart = $derived(!!starts && !!ends && new Date(ends) <= new Date(starts));

  function toggleClose() {
    if (alertId != '') {
      toggleUpdate();
    } else {
      toggleCreate();
    }
  }

  function onSubmit(e: Event) {
    e.preventDefault();

    const body = {
      name: alertName,
      type: alertType,
      content,
      active,
      registeredOnly,
      allowDismiss,
      startsAt: starts,
      endsAt: ends,
    };

    if (alertId !== '') {
      handleUpdate(alertId, body);
    } else {
      handleCreate(body);
    }
  }

  let createDisabled = $derived(alertName === '' || alertType === '' || content === '' || endBeforeStart);

  let focusInput: any;
  onMount(() => {
    focusInput?.focus();
  });
</script>

<Modal closeModal={toggleClose} ariaLabel={$LL.modalCreateAlert()}>
  <form onsubmit={onSubmit} name="createAlert">
    <div class="mb-4">
      <label class="block text-gray-700 font-bold mb-2 dark:text-gray-400" for="alertName">
        {$LL.name()}
      </label>
      <TextInput
        bind:value={alertName}
        bind:this={focusInput}
        placeholder={$LL.alertNamePlaceholder()}
        id="alertName"
        name="alertName"
        required
      />
    </div>

    <div class="mb-4">
      <label class="block font-bold mb-2 dark:text-gray-400" for="alertType">
        {$LL.type()}
      </label>
      <SelectInput name="alertType" id="alertType" bind:value={alertType} required>
        <option value="" disabled>
          {$LL.alertTypePlaceholder()}
        </option>
        {#each alertTypes as aType}
          <option value={aType}>{aType}</option>
        {/each}
      </SelectInput>
    </div>

    <div class="mb-4">
      <label class="block text-gray-700 font-bold mb-2 dark:text-gray-400" for="alertContent">
        {$LL.alertContent()}
      </label>
      <TextInput
        bind:value={content}
        placeholder={$LL.alertContentPlaceholder()}
        id="alertContent"
        name="alertContent"
        required
      />
    </div>

    <div class="mb-4">
      <label class="block text-gray-700 font-bold mb-2 dark:text-gray-400" for="alertStartsAt">
        {$LL.alertStartsAt()}
      </label>
      <TextInput bind:value={startsInput} type="datetime-local" id="alertStartsAt" name="alertStartsAt" />
    </div>

    <div class="mb-4">
      <label class="block text-gray-700 font-bold mb-2 dark:text-gray-400" for="alertEndsAt">
        {$LL.alertEndsAt()}
      </label>
      <TextInput
        bind:value={endsInput}
        type="datetime-local"
        id="alertEndsAt"
        name="alertEndsAt"
        aria-invalid={endBeforeStart}
      />
      {#if endBeforeStart}
        <p class="mt-1 text-sm text-red-600 dark:text-red-400" role="alert">{$LL.alertEndBeforeStart()}</p>
      {/if}
      <p class="mt-1 text-sm text-gray-600 dark:text-gray-400">{$LL.alertTimeZone({ zone: getTimezoneName() })}</p>
    </div>

    <div class="mb-4">
      <Checkbox bind:checked={active} id="active" name="active" label={$LL.active()} />
    </div>
    <div class="mb-4">
      <Checkbox
        bind:checked={registeredOnly}
        id="registeredOnly"
        name="registeredOnly"
        label={$LL.alertRegisteredOnly()}
      />
    </div>
    <div class="mb-4">
      <Checkbox bind:checked={allowDismiss} id="allowDismiss" name="allowDismiss" label={$LL.alertAllowDismiss()} />
    </div>

    <div>
      <div class="text-right">
        <SolidButton type="submit" disabled={createDisabled}>
          {$LL.alertSave()}
        </SolidButton>
      </div>
    </div>
  </form>
</Modal>
