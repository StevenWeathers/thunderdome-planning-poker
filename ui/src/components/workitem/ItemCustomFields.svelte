<script lang="ts">
  import { onMount } from 'svelte';
  import LL from '../../i18n/i18n-svelte';
  import { customFieldAppliesTo, customFieldDisplay, rememberCustomFields, rememberPeople } from './customFields';
  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { CustomField, CustomFieldValue, ItemAssignee, WorkItem } from '../../types/workitem';

  interface Props {
    item: WorkItem;
    projectPrefix: string;
    /** an archived item's values stay as they are, as do those of people who can only look */
    readOnly?: boolean;
    xfetch: ApiClient;
    notifications: NotificationService;
  }

  let { item, projectPrefix, readOnly = false, xfetch, notifications }: Props = $props();

  let allFields = $state<CustomField[]>([]);
  // a field limited to some item types is only on items of those
  const fields = $derived(allFields.filter(field => customFieldAppliesTo(field, item.typeId)));
  let held = $state<Record<string, unknown>>({});
  // who a person field offers, loaded once a field of people is among those the project has
  let people = $state<ItemAssignee[]>([]);
  // a refused value must not stay in its box looking saved
  let attempt = $state(0);

  $effect(() => {
    held = { ...item.customFields };
  });

  function save(field: CustomField, value: CustomFieldValue | null) {
    const before = held[field.id] ?? null;
    const empty = value === '' || (Array.isArray(value) && value.length === 0);
    if (JSON.stringify(empty ? null : value) === JSON.stringify(before) || (value === false && before === null)) {
      return;
    }

    xfetch(`${projectPrefix}/items/${item.id}/custom-fields`, { method: 'PUT', body: { values: { [field.id]: value } } })
      .then(res => res.json())
      .then(result => {
        held = result.data;
      })
      .catch(() => {
        attempt += 1;
        notifications.danger($LL.customFieldValueError());
      });
  }

  const input = (event: Event) => event.target as HTMLInputElement;

  function saveTyped(field: CustomField, event: Event) {
    const box = input(event);
    // a half typed number has no value yet, which must not clear the saved one
    if (box.validity.badInput) {
      return;
    }
    if (field.type === 'number') {
      save(field, box.value === '' ? null : Number(box.value));
    } else {
      save(field, box.value.trim());
    }
  }

  function handleKey(event: KeyboardEvent) {
    const box = input(event);
    if (event.key === 'Enter') {
      event.preventDefault();
      box.blur();
    } else if (event.key === 'Escape' && box.value !== box.defaultValue) {
      // puts the saved value back instead of closing what is around the box
      event.preventDefault();
      event.stopPropagation();
      box.value = box.defaultValue;
    }
  }

  onMount(() => {
    xfetch(`${projectPrefix}/custom-fields`)
      .then(res => res.json())
      .then(result => {
        allFields = result.data;
        rememberCustomFields(allFields);
        if (allFields.some(field => field.type === 'person')) {
          xfetch(`${projectPrefix}/assignable-users`)
            .then(res => res.json())
            .then(found => {
              people = found.data ?? [];
              rememberPeople(people);
            })
            .catch(() => {
              notifications.danger($LL.customFieldsError());
            });
        }
      })
      .catch(() => {
        notifications.danger($LL.customFieldsError());
      });
  });

  const rowClass = 'grid grid-cols-[7.5rem_minmax(0,1fr)] items-start gap-2';
  const termClass = 'pt-1 text-sm font-semibold text-gray-500 dark:text-gray-400';
  const control =
    'w-full min-h-8 rounded border border-transparent bg-transparent px-2 py-1 text-gray-800 hover:border-gray-300 focus:border-indigo-500 focus:bg-white focus:outline-none focus:ring-1 focus:ring-indigo-500 dark:text-gray-200 dark:hover:border-gray-600 dark:focus:bg-gray-900';
  const optionClass = 'bg-white text-gray-800 dark:bg-gray-800 dark:text-gray-200';
</script>

{#if fields.length}
  {#key attempt}
    <dl class="space-y-2 rounded-lg border border-gray-200 p-3 dark:border-gray-700" data-testid="item-custom-fields">
      {#each fields as field (field.id)}
        {@const value = held[field.id]}
        <div class={rowClass}>
          <dt class={termClass}><label for="custom-{field.id}">{field.name}</label></dt>
          <dd>
            {#if readOnly}
              <div class="px-2 py-1" data-testid="custom-field-value">{customFieldDisplay(field, value, $LL)}</div>
            {:else if field.type === 'multiselect'}
              {@const chosen = Array.isArray(value) ? value : []}
              <div id="custom-{field.id}" class="flex flex-wrap gap-x-4 gap-y-1 px-2 py-1">
                {#each field.options as option (option)}
                  <label class="flex items-center gap-2">
                    <input
                      type="checkbox"
                      checked={chosen.includes(option)}
                      onchange={event =>
                        save(field, input(event).checked ? [...chosen, option] : chosen.filter(have => have !== option))}
                    />
                    {option}
                  </label>
                {/each}
              </div>
            {:else if field.type === 'person'}
              <select
                id="custom-{field.id}"
                class={control}
                value={value ?? ''}
                onchange={event => save(field, input(event).value)}
              >
                <option class={optionClass} value="">{$LL.workItemNone()}</option>
                {#each people as person (person.id)}
                  <option class={optionClass} value={person.id}>{person.name}</option>
                {/each}
              </select>
            {:else if field.type === 'select'}
              <select
                id="custom-{field.id}"
                class={control}
                value={value ?? ''}
                onchange={event => save(field, input(event).value)}
              >
                <option class={optionClass} value="">{$LL.workItemNone()}</option>
                <!-- a choice since taken away is still shown for the items that have it -->
                {#if value && !field.options.includes(String(value))}
                  <option class={optionClass} value={value}>{value}</option>
                {/if}
                {#each field.options as option (option)}
                  <option class={optionClass} value={option}>{option}</option>
                {/each}
              </select>
            {:else if field.type === 'checkbox'}
              <input
                id="custom-{field.id}"
                type="checkbox"
                class="m-2"
                checked={value === true}
                onchange={event => save(field, input(event).checked)}
              />
            {:else if field.type === 'date'}
              <input
                id="custom-{field.id}"
                type="date"
                class={control}
                value={value ?? ''}
                onchange={event => saveTyped(field, event)}
              />
            {:else}
              <input
                id="custom-{field.id}"
                type={field.type === 'number' ? 'number' : field.type === 'url' ? 'url' : 'text'}
                step={field.type === 'number' ? 'any' : undefined}
                maxlength={field.type === 'text' ? 1000 : field.type === 'url' ? 2048 : undefined}
                class={control}
                value={value ?? ''}
                onblur={event => saveTyped(field, event)}
                onkeydown={handleKey}
              />
            {/if}
          </dd>
        </div>
      {/each}
    </dl>
  {/key}
{/if}
