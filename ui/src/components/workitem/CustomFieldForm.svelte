<script lang="ts">
  import { onMount, untrack } from 'svelte';

  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import LL from '../../i18n/i18n-svelte';
  import { apiErrorCode, itemLookupName } from './itemLookups';
  import { customFieldTypeName, customFieldTypes } from './customFields';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';
  import type { CustomField, CustomFieldType, ItemLookup } from '../../types/workitem';

  interface Props {
    field?: CustomField | null;
    /** the order a new field starts with */
    nextOrder?: number;
    apiPrefix: string;
    /** the item types the field can be limited to */
    types?: ItemLookup[];
    toggleClose: () => void;
    handleSaved: () => void;
    xfetch: ApiClient;
    notifications: NotificationService;
  }

  let { field = null, nextOrder = 0, apiPrefix, types = [], toggleClose, handleSaved, xfetch, notifications }: Props =
    $props();

  let name = $state(untrack(() => field?.name ?? ''));
  let type = $state<CustomFieldType>(untrack(() => field?.type ?? 'text'));
  const hasChoices = $derived(type === 'select' || type === 'multiselect');
  let choices = $state(untrack(() => (field?.options ?? []).join('\n')));
  let sortOrder = $state(untrack(() => field?.sortOrder ?? nextOrder));
  let typeIds = $state<string[]>(untrack(() => [...(field?.typeIds ?? [])]));
  let focusInput: any;

  const options = $derived(
    choices
      .split('\n')
      .map(choice => choice.trim())
      .filter(Boolean),
  );

  const errors: Record<string, () => string> = {
    CUSTOM_FIELD_EXISTS: () => $LL.customFieldExists(),
    CUSTOM_FIELD_LIMIT_REACHED: () => $LL.customFieldLimit({ max: 50 }),
    CUSTOM_FIELD_INVALID: () => $LL.customFieldInvalid(),
  };

  function onSubmit(event: Event) {
    event.preventDefault();

    const url = `${apiPrefix}/custom-fields`;
    xfetch(field ? `${url}/${field.id}` : url, {
      method: field ? 'PUT' : 'POST',
      body: {
        name,
        type,
        options: hasChoices ? options : [],
        sortOrder: Number(sortOrder) || 0,
        typeIds: $state.snapshot(typeIds),
      },
    })
      .then(() => {
        notifications.success($LL.customFieldSaved());
        handleSaved();
      })
      .catch(async error => {
        const message = errors[await apiErrorCode(error)];
        notifications.danger(message ? message() : $LL.customFieldSaveError());
      });
  }

  onMount(() => {
    focusInput?.focus();
  });
</script>

<Modal closeModal={toggleClose} ariaLabel={field ? $LL.customFieldEdit() : $LL.customFieldCreate()}>
  <form onsubmit={onSubmit} name="customField" class="space-y-4">
    <h2 class="pe-10 text-xl font-semibold dark:text-white">
      {field ? $LL.customFieldEdit() : $LL.customFieldCreate()}
    </h2>
    <div>
      <label class="block text-gray-700 font-bold mb-2 dark:text-gray-400" for="customFieldName">{$LL.name()}</label>
      <TextInput bind:value={name} bind:this={focusInput} id="customFieldName" maxlength={100} required />
    </div>

    <div>
      <label class="block text-gray-700 font-bold mb-2 dark:text-gray-400" for="customFieldType">{$LL.type()}</label>
      <SelectInput bind:value={type} id="customFieldType" disabled={field !== null}>
        {#each customFieldTypes as option (option)}
          <option value={option}>{customFieldTypeName(option, $LL)}</option>
        {/each}
      </SelectInput>
      {#if field}
        <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">{$LL.customFieldTypeLocked()}</p>
      {/if}
    </div>

    {#if hasChoices}
      <div>
        <label class="block text-gray-700 font-bold mb-2 dark:text-gray-400" for="customFieldChoices">
          {$LL.customFieldChoices()}
        </label>
        <textarea
          id="customFieldChoices"
          bind:value={choices}
          rows="5"
          class="w-full rounded border-2 border-gray-300 bg-gray-100 p-2 text-gray-700 focus:border-indigo-500 focus:outline-none dark:border-gray-600 dark:bg-gray-800 dark:text-gray-300"
        ></textarea>
        <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">{$LL.customFieldChoicesHint({ max: 50 })}</p>
      </div>
    {/if}

    {#if types.length}
      <fieldset>
        <legend class="block text-gray-700 font-bold mb-2 dark:text-gray-400">{$LL.customFieldItemTypes()}</legend>
        <div class="flex flex-wrap gap-x-4 gap-y-2 text-gray-800 dark:text-gray-200">
          {#each types as entry (entry.id)}
            <label class="flex items-center gap-2">
              <input type="checkbox" value={entry.id} bind:group={typeIds} data-testid="custom-field-type-{entry.id}" />
              {itemLookupName(entry, 'types', $LL)}
            </label>
          {/each}
        </div>
        <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">{$LL.customFieldItemTypesHint()}</p>
      </fieldset>
    {/if}

    <div>
      <label class="block text-gray-700 font-bold mb-2 dark:text-gray-400" for="customFieldOrder">
        {$LL.workItemOrder()}
      </label>
      <TextInput bind:value={sortOrder} id="customFieldOrder" type="number" min="0" max="100000" required />
      <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">{$LL.workItemOrderHint()}</p>
    </div>

    <div class="text-right">
      <SolidButton
        type="submit"
        disabled={name.trim() === '' || (hasChoices && (options.length === 0 || options.length > 50))}
        testid="custom-field-save"
      >
        {$LL.save()}
      </SolidButton>
    </div>
  </form>
</Modal>
