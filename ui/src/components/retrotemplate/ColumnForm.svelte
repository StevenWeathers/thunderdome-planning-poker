<script lang="ts">
  import { createEventDispatcher } from 'svelte';
  import { type RetroTemplateColumn, type RetroTemplateFormat } from '../../types/retro';
  import { Angry, CircleHelp, Frown, Smile } from '@lucide/svelte';
  import LL from '../../i18n/i18n-svelte';

  interface Props {
    format: RetroTemplateFormat;
  }

  let { format = $bindable() }: Props = $props();

  const dispatch = createEventDispatcher();
  const MIN_COLUMNS = 2;
  const MAX_COLUMNS = 5;

  const colorOptions = $derived([
    { name: $LL.retroColorRed(), value: 'red' },
    { name: $LL.retroColorBlue(), value: 'blue' },
    { name: $LL.retroColorGreen(), value: 'green' },
    { name: $LL.retroColorYellow(), value: 'yellow' },
    { name: $LL.retroColorPurple(), value: 'purple' },
    { name: $LL.retroColorTeal(), value: 'teal' },
    { name: $LL.retroColorOrange(), value: 'orange' },
  ]);

  const iconOptions = $derived([
    { name: $LL.retroIconSmiley(), value: 'smiley', component: Smile },
    { name: $LL.retroIconFrown(), value: 'frown', component: Frown },
    { name: $LL.retroIconQuestion(), value: 'question', component: CircleHelp },
    { name: $LL.retroIconAngry(), value: 'angry', component: Angry },
  ]);

  let newColumn: RetroTemplateColumn = $state({
    name: '',
    label: '',
    color: '',
    icon: '',
  });

  let canAddColumn = $derived(format && format.columns.length < MAX_COLUMNS);
  let canRemoveColumn = $derived(format && format.columns.length > MIN_COLUMNS);

  function validateColumnName(name: string): string {
    return name
      .toLowerCase()
      .replace(/[^a-z]/g, '')
      .slice(0, 16);
  }

  function addColumn(event: Event) {
    event.preventDefault();
    if (newColumn.name && newColumn.label && canAddColumn) {
      newColumn.name = validateColumnName(newColumn.name);
      format.columns = [...format.columns, { ...newColumn }];
      dispatch('update', format);
      resetNewColumn();
    }
  }

  function updateColumn(index: number, field: keyof RetroTemplateColumn, value: string) {
    if (field === 'name') {
      value = validateColumnName(value);
    }
    (format.columns[index][field] as string) = value;
    format.columns = [...format.columns];
    dispatch('update', format);
  }

  function removeColumn(index: number) {
    if (canRemoveColumn) {
      format.columns = format.columns.filter((_, i) => i !== index);
      dispatch('update', format);
    }
  }

  function resetNewColumn() {
    newColumn = {
      name: '',
      label: '',
      color: '',
      icon: '',
    };
  }

  function getIconComponent(iconValue: string) {
    return iconOptions.find(option => option.value === iconValue)?.component || Smile;
  }
</script>

<div class="space-y-4">
  <h2 class="text-2xl font-bold dark:text-white">{$LL.retroColumnsManage()}</h2>

  <p class="text-sm text-gray-600 dark:text-gray-400">
    {$LL.retroColumnsHelp({ min: MIN_COLUMNS, max: MAX_COLUMNS })}
  </p>

  {#each format.columns as column, index}
    <div class="p-4 bg-gray-100 dark:bg-gray-800 rounded-lg shadow">
      <input
        bind:value={column.name}
        oninput={() => updateColumn(index, 'name', column.name)}
        placeholder={$LL.retroColumnName()}
        aria-label={$LL.retroColumnName()}
        maxlength="16"
        pattern="[a-z]+"
        class="w-full p-2 mb-2 border rounded bg-white dark:bg-gray-700 dark:text-white dark:border-gray-600"
      />
      <input
        bind:value={column.label}
        oninput={() => updateColumn(index, 'label', column.label)}
        placeholder={$LL.retroColumnLabel()}
        aria-label={$LL.retroColumnLabel()}
        class="w-full p-2 mb-2 border rounded bg-white dark:bg-gray-700 dark:text-white dark:border-gray-600"
      />
      <select
        bind:value={column.color}
        onchange={() => updateColumn(index, 'color', column.color)}
        class="w-full p-2 mb-2 border rounded bg-white dark:bg-gray-700 dark:text-white dark:border-gray-600"
      >
        <option value="">{$LL.retroColumnColor()}</option>
        {#each colorOptions as option}
          <option value={option.value}>{option.name}</option>
        {/each}
      </select>
      <div class="flex items-center mb-2">
        <select
          bind:value={column.icon}
          onchange={() => updateColumn(index, 'icon', column.icon)}
          class="flex-grow p-2 border rounded bg-white dark:bg-gray-700 dark:text-white dark:border-gray-600"
        >
          <option value="">{$LL.retroColumnIcon()}</option>
          {#each iconOptions as option}
            <option value={option.value}>{option.name}</option>
          {/each}
        </select>
        <div class="ms-2 p-2 bg-white dark:bg-gray-700 border rounded dark:border-gray-600">
          {#if column.icon}
            {@const SvelteComponent = getIconComponent(column.icon)}
            <SvelteComponent class="w-6 h-6 text-gray-700 dark:text-white" />
          {/if}
        </div>
      </div>
      <button
        onclick={() => removeColumn(index)}
        class="w-full p-2 bg-red-500 text-white rounded hover:bg-red-600 disabled:bg-red-300 disabled:cursor-not-allowed dark:bg-red-700 dark:hover:bg-red-800 dark:disabled:bg-red-900"
        disabled={!canRemoveColumn}
      >
        Remove Column
      </button>
    </div>
  {/each}

  {#if canAddColumn}
    <div class="p-4 bg-gray-100 dark:bg-gray-800 rounded-lg shadow">
      <h3 class="text-xl font-bold mb-2 dark:text-white">{$LL.retroColumnAddTitle()}</h3>
      <input
        bind:value={newColumn.name}
        placeholder={$LL.retroColumnName()}
        aria-label={$LL.retroColumnName()}
        maxlength="16"
        pattern="[a-z]+"
        class="w-full p-2 mb-2 border rounded bg-white dark:bg-gray-700 dark:text-white dark:border-gray-600"
      />
      <input
        bind:value={newColumn.label}
        placeholder={$LL.retroColumnLabel()}
        aria-label={$LL.retroColumnLabel()}
        class="w-full p-2 mb-2 border rounded bg-white dark:bg-gray-700 dark:text-white dark:border-gray-600"
      />
      <select
        bind:value={newColumn.color}
        class="w-full p-2 mb-2 border rounded bg-white dark:bg-gray-700 dark:text-white dark:border-gray-600"
      >
        <option value="">{$LL.retroColumnColor()}</option>
        {#each colorOptions as option}
          <option value={option.value}>{option.name}</option>
        {/each}
      </select>
      <div class="flex items-center mb-2">
        <select
          bind:value={newColumn.icon}
          class="flex-grow p-2 border rounded bg-white dark:bg-gray-700 dark:text-white dark:border-gray-600"
        >
          <option value="">{$LL.retroColumnIcon()}</option>
          {#each iconOptions as option}
            <option value={option.value}>{option.name}</option>
          {/each}
        </select>
        <div class="ms-2 p-2 bg-white dark:bg-gray-700 border rounded dark:border-gray-600">
          {#if newColumn.icon}
            {@const SvelteComponent_1 = getIconComponent(newColumn.icon)}
            <SvelteComponent_1 class="w-6 h-6 text-gray-700 dark:text-white" />
          {/if}
        </div>
      </div>
      <button
        onclick={addColumn}
        class="w-full p-2 bg-blue-500 text-white rounded hover:bg-blue-600 dark:bg-blue-700 dark:hover:bg-blue-800"
      >
        {$LL.retroColumnAdd()}
      </button>
    </div>
  {:else}
    <p class="text-sm text-red-600 dark:text-red-400">
      {$LL.retroColumnMax()}
    </p>
  {/if}
</div>
