<script lang="ts">
  import { onMount, untrack } from 'svelte';

  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import Checkbox from '../forms/Checkbox.svelte';
  import LL from '../../i18n/i18n-svelte';
  import {
    ITEM_LOOKUP_NAME_MAX_LENGTH,
    apiErrorCode,
    itemCategories,
    itemCategoryName,
    itemColorName,
    itemColors,
  } from './itemLookups';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';
  import type { ItemLookup, ItemLookupKind } from '../../types/workitem';

  interface Props {
    kind: ItemLookupKind;
    title: string;
    entry?: ItemLookup | null;
    /** the order a new status or priority starts with */
    nextOrder?: number;
    apiPrefix: string;
    toggleClose: () => void;
    handleSaved: () => void;
    xfetch: ApiClient;
    notifications: NotificationService;
  }

  let {
    kind,
    title,
    entry = null,
    nextOrder = 0,
    apiPrefix,
    toggleClose,
    handleSaved,
    xfetch,
    notifications,
  }: Props = $props();

  let name = $state(untrack(() => entry?.name ?? ''));
  let color = $state(untrack(() => entry?.color ?? ''));
  let sortOrder = $state(untrack(() => entry?.sortOrder ?? nextOrder));
  let category = $state(untrack(() => entry?.category || 'todo'));
  let delivered = $state<boolean | undefined>(untrack(() => !entry?.notDelivered));
  let focusInput: any;

  const errors: Record<string, () => string> = {
    ITEM_LOOKUP_EXISTS: () => $LL.workItemLookupExists(),
    ITEM_PRIORITY_LEVEL_EXISTS: () => $LL.workItemPriorityLevelExists(),
    ITEM_LOOKUP_REQUIRED: () => $LL.workItemLookupRequired(),
  };

  function onSubmit(event: Event) {
    event.preventDefault();

    const url = `${apiPrefix}/item-lookups/${kind}`;
    xfetch(entry ? `${url}/${entry.id}` : url, {
      method: entry ? 'PUT' : 'POST',
      body: {
        name,
        color,
        description: entry?.description ?? '',
        sortOrder: Number(sortOrder) || 0,
        category: kind === 'statuses' ? category : '',
        notDelivered: kind === 'statuses' && category === 'done' && !delivered,
      },
    })
      .then(() => {
        notifications.success($LL.workItemLookupSaved());
        handleSaved();
      })
      .catch(async error => {
        const message = errors[await apiErrorCode(error)];
        notifications.danger(message ? message() : $LL.workItemLookupSaveError());
      });
  }

  onMount(() => {
    focusInput?.focus();
  });
</script>

<Modal closeModal={toggleClose} ariaLabel={title}>
  <form onsubmit={onSubmit} name="itemLookup" class="space-y-4">
    <div>
      <label class="block text-gray-700 font-bold mb-2 dark:text-gray-400" for="itemLookupName">{$LL.name()}</label>
      <TextInput
        bind:value={name}
        bind:this={focusInput}
        id="itemLookupName"
        name="itemLookupName"
        maxlength={ITEM_LOOKUP_NAME_MAX_LENGTH}
        required
      />
    </div>

    <div>
      <label class="block text-gray-700 font-bold mb-2 dark:text-gray-400" for="itemLookupColor">
        {$LL.workItemColor()}
      </label>
      <SelectInput bind:value={color} id="itemLookupColor">
        <option value="">{$LL.workItemColorNone()}</option>
        {#each itemColors as option}
          <option value={option}>{itemColorName(option, $LL)}</option>
        {/each}
      </SelectInput>
    </div>

    {#if kind !== 'types'}
      <div>
        <label class="block text-gray-700 font-bold mb-2 dark:text-gray-400" for="itemLookupOrder">
          {$LL.workItemOrder()}
        </label>
        <TextInput bind:value={sortOrder} id="itemLookupOrder" type="number" min="0" max="100000" required />
        <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">{$LL.workItemOrderHint()}</p>
      </div>
    {/if}

    {#if kind === 'statuses'}
      <div>
        <label class="block text-gray-700 font-bold mb-2 dark:text-gray-400" for="itemLookupCategory">
          {$LL.workItemCategory()}
        </label>
        <SelectInput bind:value={category} id="itemLookupCategory">
          {#each itemCategories as option}
            <option value={option}>{itemCategoryName(option, $LL)}</option>
          {/each}
        </SelectInput>
      </div>
      {#if category === 'done'}
        <div>
          <Checkbox bind:checked={delivered} id="itemLookupDelivered" label={$LL.workItemCountsAsDelivered()} />
          <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">{$LL.workItemCountsAsDeliveredHint()}</p>
        </div>
      {/if}
    {/if}

    <div class="text-right">
      <SolidButton type="submit" disabled={name.trim() === ''} testid="item-lookup-save">{$LL.save()}</SolidButton>
    </div>
  </form>
</Modal>
