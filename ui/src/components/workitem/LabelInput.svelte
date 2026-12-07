<script lang="ts">
  import { Plus, X } from '@lucide/svelte';
  import TextInput from '../forms/TextInput.svelte';
  import { labelColorClass, projectLabelColors, projectLabelNames } from './labelColors';
  import LL from '../../i18n/i18n-svelte';

  interface Props {
    labels: string[];
    /** labels already used in the project, offered along with its managed labels */
    suggestions?: string[];
    id: string;
    onChange: (labels: string[]) => void;
  }

  let { labels, suggestions = [], id, onChange }: Props = $props();

  const MAX_LABELS = 10;
  const MAX_SHOWN = 8;

  let text = $state('');
  let open = $state(false);
  let active = $state(-1);

  const has = (list: string[], label: string) => list.some(other => other.toLowerCase() === label.toLowerCase());
  const typed = $derived(text.trim().replace(/\s+/g, ' '));
  // managed labels first, then those only items use
  const known = $derived(
    [...$projectLabelNames, ...suggestions].filter(
      (name, index, all) => all.findIndex(other => other.toLowerCase() === name.toLowerCase()) === index,
    ),
  );
  const matches = $derived(
    known
      .filter(name => !has(labels, name) && name.toLowerCase().includes(typed.toLowerCase()))
      .slice(0, MAX_SHOWN),
  );
  const isNew = $derived(typed !== '' && !has(known, typed) && !has(labels, typed));
  // the rows shown: matches, then the option to create what was typed
  const rows = $derived<{ name: string; isNew: boolean }[]>([
    ...matches.map(name => ({ name, isNew: false })),
    ...(isNew ? [{ name: typed, isNew: true }] : []),
  ]);
  const listed = $derived(open && rows.length > 0 && labels.length < MAX_LABELS);

  function add(value = text) {
    const label = value.trim().replace(/\s+/g, ' ');
    text = '';
    active = -1;
    if (!label || labels.length >= MAX_LABELS || has(labels, label)) {
      return;
    }
    // written as the project already does
    onChange([...labels, known.find(name => name.toLowerCase() === label.toLowerCase()) ?? label]);
  }

  function handleKey(event: KeyboardEvent) {
    if (event.key === 'ArrowDown' || event.key === 'ArrowUp') {
      if (rows.length) {
        event.preventDefault();
        open = true;
        const step = event.key === 'ArrowDown' ? 1 : -1;
        active = (active + step + rows.length) % rows.length;
      }
    } else if (event.key === 'Escape' && listed) {
      // closes the list, not the dialog around it
      event.stopPropagation();
      open = false;
    } else if (event.key === 'Enter' && listed && active >= 0) {
      event.preventDefault();
      add(rows[active].name);
    } else if ((event.key === 'Enter' || event.key === ',') && (text.trim() !== '' || event.key === ',')) {
      // Enter must not save the form around this while a label is being typed
      event.preventDefault();
      add(text);
    }
  }
</script>

{#if labels.length}
  <ul class="mb-2 flex flex-wrap gap-2">
    {#each labels as label (label)}
      <li
        class="flex items-center gap-1 rounded-full py-0.5 pe-1 ps-3 text-sm {labelColorClass($projectLabelColors, label)}"
      >
        {label}
        <button
          type="button"
          class="rounded-full p-0.5 hover:bg-gray-300 dark:hover:bg-gray-500"
          aria-label={$LL.workItemLabelRemove({ label })}
          onclick={() => onChange(labels.filter(other => other !== label))}
        >
          <X class="h-3.5 w-3.5" aria-hidden="true" />
        </button>
      </li>
    {/each}
  </ul>
{/if}

<div class="relative">
  <TextInput
    bind:value={text}
    {id}
    role="combobox"
    aria-expanded={listed}
    aria-controls="{id}-suggestions"
    aria-autocomplete="list"
    maxlength={50}
    placeholder={$LL.workItemLabelAdd()}
    disabled={labels.length >= MAX_LABELS}
    autocomplete="off"
    onfocus={() => (open = true)}
    oninput={() => {
      open = true;
      active = -1;
    }}
    onkeydown={handleKey}
    onblur={() => {
      open = false;
      add();
    }}
  />
  {#if listed}
    <ul
      id="{id}-suggestions"
      role="listbox"
      class="absolute z-20 mt-1 max-h-56 w-full overflow-auto rounded-lg bg-white p-1 shadow-lg ring-1 ring-gray-200 dark:bg-gray-800 dark:ring-gray-600"
      data-testid="label-suggestions"
    >
      {#each rows as row, index (row.name)}
        <!-- mousedown, so the input keeps focus and doesn't add what was typed first -->
        <li
          role="option"
          aria-selected={index === active}
          class="flex cursor-pointer items-center gap-2 rounded px-3 py-1.5 {index === active
            ? 'bg-gray-100 dark:bg-gray-700'
            : 'hover:bg-gray-100 dark:hover:bg-gray-700'}"
          onmousedown={event => {
            event.preventDefault();
            add(row.name);
          }}
        >
          {#if row.isNew}
            <Plus class="h-4 w-4 text-gray-500 dark:text-gray-400" aria-hidden="true" />
            <span class="dark:text-white">{$LL.workItemLabelCreate({ label: row.name })}</span>
          {:else}
            <span class="rounded-full px-3 py-0.5 text-sm {labelColorClass($projectLabelColors, row.name)}">
              {row.name}
            </span>
          {/if}
        </li>
      {/each}
    </ul>
  {/if}
</div>
