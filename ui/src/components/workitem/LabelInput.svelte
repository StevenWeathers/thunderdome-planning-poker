<script lang="ts">
  import { X } from '@lucide/svelte';
  import TextInput from '../forms/TextInput.svelte';
  import { labelColorClass, projectLabelColors } from './labelColors';
  import LL from '../../i18n/i18n-svelte';

  interface Props {
    labels: string[];
    /** labels already used in the project */
    suggestions?: string[];
    id: string;
    onChange: (labels: string[]) => void;
  }

  let { labels, suggestions = [], id, onChange }: Props = $props();

  const MAX_LABELS = 10;

  let text = $state('');

  const has = (list: string[], label: string) => list.some(other => other.toLowerCase() === label.toLowerCase());
  const unused = $derived(suggestions.filter(suggestion => !has(labels, suggestion)));

  function add() {
    const typed = text.trim().replace(/\s+/g, ' ');
    text = '';
    if (!typed || labels.length >= MAX_LABELS || has(labels, typed)) {
      return;
    }
    // written as the project already does
    onChange([...labels, suggestions.find(suggestion => suggestion.toLowerCase() === typed.toLowerCase()) ?? typed]);
  }

  function handleKey(event: KeyboardEvent) {
    // Enter must not save the form around this while a label is being typed
    if ((event.key === 'Enter' || event.key === ',') && (text.trim() !== '' || event.key === ',')) {
      event.preventDefault();
      add();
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

<TextInput
  bind:value={text}
  {id}
  list="{id}-suggestions"
  maxlength={50}
  placeholder={$LL.workItemLabelAdd()}
  disabled={labels.length >= MAX_LABELS}
  autocomplete="off"
  onkeydown={handleKey}
  onblur={add}
/>
<datalist id="{id}-suggestions">
  {#each unused as suggestion (suggestion)}
    <option value={suggestion}></option>
  {/each}
</datalist>
