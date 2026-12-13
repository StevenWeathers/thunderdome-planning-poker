<script lang="ts">
  import TextInput from '../forms/TextInput.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import LL from '../../i18n/i18n-svelte';
  import type { CustomField, CustomFieldValue } from '../../types/workitem';

  interface Props {
    fields: CustomField[];
    /** the values given so far by field ID, a field with none is left out */
    values: Record<string, CustomFieldValue>;
    /** who a person field offers, a field of people is left out without them */
    people?: { id: string; name: string }[];
    /** keeps ids of this form apart from those of others on the page */
    idPrefix?: string;
    onChange: (values: Record<string, CustomFieldValue>) => void;
  }

  let { fields, values, people, idPrefix = 'newCustom', onChange }: Props = $props();

  const shown = $derived(fields.filter(field => field.type !== 'person' || people));

  const labelClass = 'block text-gray-700 font-bold mb-2 dark:text-gray-400';

  function set(field: CustomField, value: CustomFieldValue | null) {
    const next = { ...values };
    if (value === null || value === '' || value === false || (Array.isArray(value) && value.length === 0)) {
      delete next[field.id];
    } else {
      next[field.id] = value;
    }
    onChange(next);
  }

  const target = (event: Event) => event.target as HTMLInputElement;

  function setTyped(field: CustomField, event: Event) {
    const box = target(event);
    // a half typed number has no value yet
    if (box.validity.badInput) {
      return;
    }
    if (field.type === 'number') {
      set(field, box.value === '' ? null : Number(box.value));
    } else {
      set(field, box.value.trim());
    }
  }
</script>

{#each shown as field (field.id)}
  {@const value = values[field.id]}
  <div data-testid="new-custom-field-{field.id}">
    {#if field.type === 'checkbox'}
      <label class="flex items-center gap-2 font-bold text-gray-700 dark:text-gray-400">
        <input
          id="{idPrefix}-{field.id}"
          type="checkbox"
          checked={value === true}
          onchange={event => set(field, target(event).checked)}
        />
        {field.name}
      </label>
    {:else}
      <label class={labelClass} for="{idPrefix}-{field.id}">{field.name}</label>
      {#if field.type === 'multiselect'}
        <div id="{idPrefix}-{field.id}" class="flex flex-wrap gap-x-4 gap-y-2 text-gray-800 dark:text-gray-200">
          {#each field.options as option (option)}
            {@const chosen = Array.isArray(value) ? value : []}
            <label class="flex items-center gap-2">
              <input
                type="checkbox"
                checked={chosen.includes(option)}
                onchange={event =>
                  set(field, target(event).checked ? [...chosen, option] : chosen.filter(have => have !== option))}
              />
              {option}
            </label>
          {/each}
        </div>
      {:else if field.type === 'person'}
        <SelectInput
          id="{idPrefix}-{field.id}"
          value={value ?? ''}
          onchange={(event: Event) => set(field, target(event).value)}
        >
          <option value="">{$LL.workItemNone()}</option>
          {#each people ?? [] as person (person.id)}
            <option value={person.id}>{person.name}</option>
          {/each}
        </SelectInput>
      {:else if field.type === 'select'}
        <SelectInput
          id="{idPrefix}-{field.id}"
          value={value ?? ''}
          onchange={(event: Event) => set(field, target(event).value)}
        >
          <option value="">{$LL.workItemNone()}</option>
          {#each field.options as option (option)}
            <option value={option}>{option}</option>
          {/each}
        </SelectInput>
      {:else}
        <TextInput
          id="{idPrefix}-{field.id}"
          type={field.type === 'url' ? 'url' : field.type}
          step={field.type === 'number' ? 'any' : undefined}
          maxlength={field.type === 'text' ? 1000 : field.type === 'url' ? 2048 : undefined}
          value={value ?? ''}
          onchange={(event: Event) => setTyped(field, event)}
        />
      {/if}
    {/if}
  </div>
{/each}
